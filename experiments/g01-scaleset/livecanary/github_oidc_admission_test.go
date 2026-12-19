package livecanary

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/1XP-AI/gh-runnerd/experiments/g02-auth/handoff"
)

func TestGitHubOIDCPolicyFromApprovalBindsPublicCanary(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	approval := publicCanaryOIDCApproval(now)

	policy, err := githubOIDCPolicyFromApproval(approval, now)
	if err != nil {
		t.Fatalf("derive OIDC policy from approved public canary: %v", err)
	}
	if !policy.matchesApproval(approval, now) {
		t.Fatal("derived OIDC policy does not match its source approval")
	}
	wantSubject := "repo:" + approval.Organization + "@12345/" + approval.Repository + "@" + strconv.FormatInt(approval.RepositoryID, 10) + ":environment:g01-public-canary-approval"
	if policy.Subject != wantSubject || policy.RunAttempt != "1" || policy.RunnerEnvironment != "self-hosted" || policy.EventName != "workflow_dispatch" {
		t.Fatalf("derived OIDC identity policy is not exact: subject=%q attempt=%q runner=%q event=%q", policy.Subject, policy.RunAttempt, policy.RunnerEnvironment, policy.EventName)
	}
}

func TestGitHubOIDCPolicyFromApprovalRejectsNonPublicOrIncompleteApproval(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	base := publicCanaryOIDCApproval(now)

	for name, mutate := range map[string]func(*Approval){
		"legacy group policy":        func(a *Approval) { a.GroupPolicy.Version = 2 },
		"private repository":         func(a *Approval) { a.GroupPolicy.RepositoryVisibility = "private" },
		"missing immutable owner id": func(a *Approval) { a.GroupPolicy.OrganizationID = 0 },
		"wrong protected branch":     func(a *Approval) { a.GroupPolicy.EnvironmentBranchRef = "refs/heads/release" },
		"missing workflow actor":     func(a *Approval) { a.WorkflowActorID = 0 },
		"missing run id":             func(a *Approval) { a.WorkflowRunID = 0 },
		"expired approval":           func(a *Approval) { a.ExpiresAt = now },
	} {
		t.Run(name, func(t *testing.T) {
			approval := base
			mutate(&approval)
			if _, err := githubOIDCPolicyFromApproval(approval, now); err == nil {
				t.Fatal("derived policy from invalid public canary approval")
			}
		})
	}
}

func TestAdmitGitHubActionsOIDCWithSyntheticSourcesConsumesBeforeReturn(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	approval := publicCanaryOIDCApproval(now)
	policy, err := githubOIDCPolicyFromApproval(approval, now)
	if err != nil {
		t.Fatal("derive OIDC admission policy:", err)
	}
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal("generate synthetic GitHub OIDC key:", err)
	}
	token := signGitHubOIDCToken(t, key, `{"alg":"RS256","typ":"JWT","kid":"fixture-key"}`, testGitHubOIDCClaims(policy, now))
	journal, err := openTestJournal(t, privateDir(t), approval)
	if err != nil {
		t.Fatal("open G01 journal:", err)
	}
	defer journal.Close()

	keyFetches, tokenRequests := 0, 0
	fetchKeys := func(context.Context) (map[string]*rsa.PublicKey, error) {
		keyFetches++
		return map[string]*rsa.PublicKey{"fixture-key": &key.PublicKey}, nil
	}
	requestToken := func(context.Context) (string, error) {
		tokenRequests++
		if keyFetches != tokenRequests {
			t.Fatal("requested workflow token before refreshing trusted issuer keys")
		}
		return token, nil
	}
	clock := func() time.Time { return now }
	if err := admitGitHubActionsOIDCWithSources(context.Background(), journal, approval, fetchKeys, requestToken, clock); err != nil {
		t.Fatalf("admit synthetic public canary identity: %v", err)
	}
	if keyFetches != 1 || tokenRequests != 1 {
		t.Fatalf("admission sources called unexpectedly: key fetches=%d token requests=%d", keyFetches, tokenRequests)
	}
	events := journal.Events()
	if len(events) != 1 || events[0].GitHubOIDC == nil || events[0].ControllerHandoff != nil {
		t.Fatalf("admission did not durably consume the verified identity: %+v", events)
	}
	if err := admitGitHubActionsOIDCWithSources(context.Background(), journal, approval, fetchKeys, requestToken, clock); err == nil {
		t.Fatal("accepted a previously consumed workflow token")
	}
	if len(journal.Events()) != 1 {
		t.Fatal("replayed token changed the admission journal")
	}
}

func TestAdmitCurrentGitHubActionsOIDCRejectsMissingCapabilityBeforeNetwork(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	approval := publicCanaryOIDCApproval(now)
	journal, err := openTestJournal(t, privateDir(t), approval)
	if err != nil {
		t.Fatal("open G01 journal:", err)
	}
	defer journal.Close()
	t.Setenv(githubActionsOIDCRequestURLVariable, "")
	t.Setenv(githubActionsOIDCRequestTokenVariable, "")
	if err := admitCurrentGitHubActionsOIDC(context.Background(), journal, approval); err == nil {
		t.Fatal("admitted workflow without a job-scoped OIDC request capability")
	}
	if events := journal.Events(); len(events) != 0 {
		t.Fatalf("missing capability changed the durable admission journal: %+v", events)
	}
}

func publicCanaryOIDCApproval(now time.Time) Approval {
	approval := controllerHandoffApprovalAt(now)
	approval.WorkflowActorID = 927149
	approval.WorkflowRunID = 70001
	approval.WorkflowSHA = strings.Repeat("b", 40)
	approval.WorkflowPath = ".github/workflows/canary-public-caller.yml"
	approval.GroupPolicy = handoff.GroupPolicy{
		Version:                      3,
		OrganizationID:               12345,
		Workflow:                     approval.Organization + "/" + approval.Repository + "/.github/workflows/canary-public-runner.yml@" + strings.Repeat("c", 40),
		RepositoryVisibility:         "public",
		EnvironmentName:              "g01-public-canary-approval",
		EnvironmentReviewerID:        45678,
		EnvironmentPreventSelfReview: true,
		EnvironmentProtectedBranches: true,
		EnvironmentBranchRef:         "refs/heads/main",
	}
	return approval
}
