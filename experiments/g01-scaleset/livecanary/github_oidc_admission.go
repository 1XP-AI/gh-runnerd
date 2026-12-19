package livecanary

import (
	"context"
	"crypto/rsa"
	"strconv"
	"strings"
	"time"
)

// githubOIDCPolicyFromApproval derives token claims only from the exact
// approved public v3 group profile. Token claims never select their own policy.
func githubOIDCPolicyFromApproval(approval Approval, now time.Time) (githubOIDCPolicy, error) {
	if approval.Validate(now) != nil || !approval.GroupPolicy.AllowsPublicRepositories() || approval.GroupPolicy.Version != 3 || approval.WorkflowRunID <= 0 || approval.WorkflowActorID <= 0 {
		return githubOIDCPolicy{}, ErrApproval
	}
	calleeParts := strings.Split(approval.GroupPolicy.Workflow, "@")
	if len(calleeParts) != 2 || calleeParts[1] == "" {
		return githubOIDCPolicy{}, ErrApproval
	}
	repository := approval.Organization + "/" + approval.Repository
	callerWorkflow := repository + "/" + approval.WorkflowPath + "@" + approval.WorkflowRef
	subject := "repo:" + approval.Organization + "@" + strconv.FormatInt(approval.GroupPolicy.OrganizationID, 10) + "/" + approval.Repository + "@" + strconv.FormatInt(approval.RepositoryID, 10) + ":environment:" + approval.GroupPolicy.EnvironmentName
	policy := githubOIDCPolicy{
		Audience:             githubOIDCAdmissionAudience,
		Subject:              subject,
		RepositoryOwner:      approval.Organization,
		RepositoryOwnerID:    strconv.FormatInt(approval.GroupPolicy.OrganizationID, 10),
		Repository:           repository,
		RepositoryID:         strconv.FormatInt(approval.RepositoryID, 10),
		RepositoryVisibility: approval.GroupPolicy.RepositoryVisibility,
		EventName:            "workflow_dispatch",
		Ref:                  approval.WorkflowRef,
		SHA:                  approval.WorkflowSHA,
		WorkflowRef:          callerWorkflow,
		WorkflowSHA:          approval.WorkflowSHA,
		JobWorkflowRef:       approval.GroupPolicy.Workflow,
		JobWorkflowSHA:       calleeParts[1],
		ActorID:              strconv.FormatInt(approval.WorkflowActorID, 10),
		RunID:                strconv.FormatInt(approval.WorkflowRunID, 10),
		RunAttempt:           "1",
		Environment:          approval.GroupPolicy.EnvironmentName,
		RunnerEnvironment:    "self-hosted",
		MaxTokenAge:          2 * time.Minute,
		MaxTokenLifetime:     maxGitHubOIDCLifetime,
	}
	if !policy.valid() || !policy.matchesApproval(approval, now) {
		return githubOIDCPolicy{}, ErrApproval
	}
	return policy, nil
}

// admitCurrentGitHubActionsOIDC consumes the job-scoped OIDC capability after
// the signed broker handoff is verified and before the child reads credentials.
func admitCurrentGitHubActionsOIDC(ctx context.Context, journal *FileJournal, approval Approval) error {
	capability, err := readGitHubActionsOIDCRequestCapability()
	if err != nil {
		return ErrApproval
	}
	return admitGitHubActionsOIDCWithSources(ctx, journal, approval, fetchGitHubActionsOIDCVerificationKeys, capability.request, time.Now)
}

// admitGitHubActionsOIDCWithSources is the admission pipeline. Runtime callers
// use the fixed GitHub sources above; tests inject synthetic sources.
func admitGitHubActionsOIDCWithSources(ctx context.Context, journal *FileJournal, approval Approval, fetchKeys func(context.Context) (map[string]*rsa.PublicKey, error), requestToken func(context.Context) (string, error), now func() time.Time) error {
	if ctx == nil || ctx.Err() != nil || journal == nil || fetchKeys == nil || requestToken == nil || now == nil {
		return ErrApproval
	}
	policy, err := githubOIDCPolicyFromApproval(approval, now())
	if err != nil {
		return ErrApproval
	}
	keys, err := fetchKeys(ctx)
	if err != nil || ctx.Err() != nil {
		return ErrApproval
	}
	token, err := requestToken(ctx)
	if err != nil || ctx.Err() != nil {
		return ErrApproval
	}
	_, err = verifyAndConsumeGitHubActionsOIDCIdentity(journal, token, keys, policy, now)
	if err != nil {
		return ErrApproval
	}
	return nil
}
