package livecanary

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/1XP-AI/gh-runnerd/experiments/g02-auth/handoff"
)

func TestVerifyAndConsumeGitHubActionsOIDCIdentityRejectsJTIReplayAfterRestart(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal("generate synthetic OIDC signing key:", err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	clock := func() time.Time { return now }
	policy := testGitHubOIDCPolicy()
	approval := githubOIDCReplayApproval(policy, now)
	directory := privateDir(t)
	journal, err := openTestJournal(t, directory, approval)
	if err != nil {
		t.Fatal("open private G01 journal:", err)
	}

	keys := map[string]*rsa.PublicKey{"fixture-key": &key.PublicKey}
	firstClaims := testGitHubOIDCClaims(policy, now)
	firstToken := signGitHubOIDCToken(t, key, `{"alg":"RS256","typ":"JWT","kid":"fixture-key"}`, firstClaims)
	identity, err := verifyAndConsumeGitHubActionsOIDCIdentity(journal, firstToken, keys, policy, clock)
	if err != nil || identity.TokenID != "fixture-jti" {
		t.Fatalf("consume verified identity: identity=%+v err=%v", identity, err)
	}
	firstEvents := journal.Events()
	if len(firstEvents) != 1 || firstEvents[0].GitHubOIDC == nil {
		t.Fatalf("consumed identity event missing: %+v", firstEvents)
	}
	originalTokenIDHash := firstEvents[0].GitHubOIDC.TokenIDSHA256
	firstEvents[0].GitHubOIDC.TokenIDSHA256 = strings.Repeat("0", 64)
	if got := journal.Events()[0].GitHubOIDC.TokenIDSHA256; got != originalTokenIDHash {
		t.Fatal("mutating an Events snapshot changed the journal's replay record")
	}
	if _, err := verifyAndConsumeGitHubActionsOIDCIdentity(journal, firstToken, keys, policy, clock); err == nil {
		t.Fatal("accepted the same token after a returned Events snapshot was mutated")
	}

	stored, err := os.ReadFile(filepath.Join(directory, "journal.jsonl"))
	if err != nil || bytes.Contains(stored, []byte(firstToken)) || bytes.Contains(stored, []byte("fixture-jti")) {
		t.Fatalf("journal exposed OIDC token material: err=%v", err)
	}

	// A separately signed, otherwise valid token with the same jti is still a
	// replay. The token digest differs because its issuance times are different.
	secondClaims := cloneGitHubOIDCClaims(t, firstClaims)
	secondClaims["iat"] = now.Add(-time.Second).Unix()
	secondClaims["nbf"] = now.Add(-time.Second).Unix()
	secondClaims["exp"] = now.Add(3 * time.Minute).Unix()
	secondToken := signGitHubOIDCToken(t, key, `{"alg":"RS256","typ":"JWT","kid":"fixture-key"}`, secondClaims)
	if secondToken == firstToken {
		t.Fatal("fixture did not create a distinct token")
	}
	if _, err := verifyAndConsumeGitHubActionsOIDCIdentity(journal, secondToken, keys, policy, clock); err == nil {
		t.Fatal("accepted a second valid token with the consumed jti")
	}
	if got := len(journal.Events()); got != 1 {
		t.Fatalf("duplicate jti changed the journal: events=%d want=1", got)
	}
	duplicateRecord := journal.Events()[0]
	if err := journal.Append(duplicateRecord); err == nil {
		t.Fatal("generic journal append accepted an already consumed token ID")
	}
	if got := len(journal.Events()); got != 1 {
		t.Fatalf("duplicate append changed the journal: events=%d want=1", got)
	}
	if err := journal.Close(); err != nil {
		t.Fatal("close G01 journal:", err)
	}

	reopened, err := openTestJournal(t, directory, approval)
	if err != nil {
		t.Fatal("reopen G01 journal:", err)
	}
	defer reopened.Close()
	if _, err := verifyAndConsumeGitHubActionsOIDCIdentity(reopened, firstToken, keys, policy, clock); err == nil {
		t.Fatal("accepted the same OIDC token after journal restart")
	}
	if got := len(reopened.Events()); got != 1 {
		t.Fatalf("restart replay changed the journal: events=%d want=1", got)
	}
}

func TestVerifyAndConsumeGitHubActionsOIDCIdentityRejectsPolicyApprovalMismatch(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal("generate synthetic OIDC signing key:", err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	policy := testGitHubOIDCPolicy()
	approval := githubOIDCReplayApproval(policy, now)
	journal, err := openTestJournal(t, privateDir(t), approval)
	if err != nil {
		t.Fatal("open private G01 journal:", err)
	}
	defer journal.Close()

	claims := testGitHubOIDCClaims(policy, now)
	token := signGitHubOIDCToken(t, key, `{"alg":"RS256","typ":"JWT","kid":"fixture-key"}`, claims)
	wrongPolicy := policy
	wrongPolicy.RunID = "70002"
	if _, err := verifyAndConsumeGitHubActionsOIDCIdentity(journal, token, map[string]*rsa.PublicKey{"fixture-key": &key.PublicKey}, wrongPolicy, func() time.Time { return now }); err == nil {
		t.Fatal("accepted token policy that did not match the approved workflow run")
	}
	if got := len(journal.Events()); got != 0 {
		t.Fatalf("policy mismatch changed the journal: events=%d want=0", got)
	}
}

func TestFileJournalAppendClonesGitHubOIDCConsumption(t *testing.T) {
	now := time.Now().UTC()
	approval := githubOIDCReplayApproval(testGitHubOIDCPolicy(), now)
	journal, err := openTestJournal(t, privateDir(t), approval)
	if err != nil {
		t.Fatal("open private G01 journal:", err)
	}
	defer journal.Close()

	consumption := githubOIDCConsumption{
		TokenIDSHA256:  strings.Repeat("a", 64),
		IdentitySHA256: strings.Repeat("b", 64),
		RunID:          "70001",
		RunAttempt:     "1",
		WorkflowSHA:    strings.Repeat("c", 40),
		JobWorkflowSHA: strings.Repeat("d", 40),
	}
	if err := journal.Append(Event{Kind: githubOIDCConsumedEventKind, GitHubOIDC: &consumption}); err != nil {
		t.Fatal("append synthetic OIDC replay record:", err)
	}
	consumption.TokenIDSHA256 = strings.Repeat("0", 64)
	if got := journal.Events()[0].GitHubOIDC.TokenIDSHA256; got != strings.Repeat("a", 64) {
		t.Fatal("mutating the appended record changed the journal's replay state")
	}
}

func TestVerifyAndConsumeGitHubActionsOIDCIdentityAllowsOneConcurrentJTIUse(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal("generate synthetic OIDC signing key:", err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	policy := testGitHubOIDCPolicy()
	approval := githubOIDCReplayApproval(policy, now)
	journal, err := openTestJournal(t, privateDir(t), approval)
	if err != nil {
		t.Fatal("open private G01 journal:", err)
	}
	defer journal.Close()

	token := signGitHubOIDCToken(t, key, `{"alg":"RS256","typ":"JWT","kid":"fixture-key"}`, testGitHubOIDCClaims(policy, now))
	keys := map[string]*rsa.PublicKey{"fixture-key": &key.PublicKey}
	clock := func() time.Time { return now }
	start := make(chan struct{})
	results := make(chan error, 2)
	var workers sync.WaitGroup
	for range 2 {
		workers.Add(1)
		go func() {
			defer workers.Done()
			<-start
			_, err := verifyAndConsumeGitHubActionsOIDCIdentity(journal, token, keys, policy, clock)
			results <- err
		}()
	}
	close(start)
	workers.Wait()
	close(results)
	accepted := 0
	for err := range results {
		if err == nil {
			accepted++
		}
	}
	if accepted != 1 || len(journal.Events()) != 1 {
		t.Fatalf("concurrent token use was not one-shot: accepted=%d events=%d", accepted, len(journal.Events()))
	}
}

func TestJournalReplayRejectsDuplicateGitHubOIDCTokenIDs(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal("generate synthetic OIDC signing key:", err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	policy := testGitHubOIDCPolicy()
	approval := githubOIDCReplayApproval(policy, now)
	directory := privateDir(t)
	journal, err := openTestJournal(t, directory, approval)
	if err != nil {
		t.Fatal("open private G01 journal:", err)
	}
	claims := testGitHubOIDCClaims(policy, now)
	token := signGitHubOIDCToken(t, key, `{"alg":"RS256","typ":"JWT","kid":"fixture-key"}`, claims)
	if _, err := verifyAndConsumeGitHubActionsOIDCIdentity(journal, token, map[string]*rsa.PublicKey{"fixture-key": &key.PublicKey}, policy, func() time.Time { return now }); err != nil {
		t.Fatal("consume first identity:", err)
	}
	event := journal.Events()[0]
	if err := journal.Close(); err != nil {
		t.Fatal("close G01 journal:", err)
	}
	event.Sequence++
	duplicate, err := json.Marshal(event)
	if err != nil {
		t.Fatal("encode duplicate replay event:", err)
	}
	duplicate = append(duplicate, '\n')
	file, err := os.OpenFile(filepath.Join(directory, "journal.jsonl"), os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal("open journal fixture:", err)
	}
	if n, err := file.Write(duplicate); err != nil || n != len(duplicate) {
		file.Close()
		t.Fatal("append duplicate replay fixture:", err)
	}
	if err := file.Sync(); err != nil {
		file.Close()
		t.Fatal("sync duplicate replay fixture:", err)
	}
	if err := file.Close(); err != nil {
		t.Fatal("close duplicate replay fixture:", err)
	}
	if reopened, err := openTestJournal(t, directory, approval); err == nil {
		reopened.Close()
		t.Fatal("replayed journal accepted a duplicate OIDC token ID")
	}
}

func githubOIDCReplayApproval(policy githubOIDCPolicy, now time.Time) Approval {
	parts := strings.Split(policy.Repository, "/")
	workflowParts := strings.SplitN(policy.WorkflowRef, "@", 2)
	ownerID, _ := strconv.ParseInt(policy.RepositoryOwnerID, 10, 64)
	repositoryID, _ := strconv.ParseInt(policy.RepositoryID, 10, 64)
	runID, _ := strconv.ParseInt(policy.RunID, 10, 64)
	actorID, _ := strconv.ParseInt(policy.ActorID, 10, 64)
	return Approval{
		GroupPolicy: handoff.GroupPolicy{
			Version: 3, OrganizationID: ownerID, Workflow: policy.JobWorkflowRef,
			RepositoryVisibility: "public", EnvironmentName: policy.Environment,
			EnvironmentReviewerID: 1, EnvironmentPreventSelfReview: true,
			EnvironmentProtectedBranches: true, EnvironmentBranchRef: policy.Ref,
		},
		AppID: 11, InstallationID: 12, Organization: policy.RepositoryOwner,
		Repository: parts[1], RepositoryID: repositoryID, RunnerGroupID: 3,
		OwnerNonce: "0123456789abcdef0123456789abcdef", HarnessSHA: strings.Repeat("1", 40),
		WorkflowSHA: policy.WorkflowSHA, WorkflowRef: policy.Ref,
		WorkflowPath:  strings.TrimPrefix(workflowParts[0], policy.Repository+"/"),
		WorkflowRunID: runID, WorkflowActorID: actorID, Controller: "disposable-controller",
		ExpiresAt: now.Add(time.Hour), ActionsHosts: []string{"fixture.actions.githubusercontent.com"},
		Phases: []string{"create", "inspect", "cleanup"},
	}
}
