package livecanary

import (
	"crypto/rsa"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"reflect"
	"strconv"
	"strings"
	"time"
)

const githubOIDCConsumedEventKind = "github-oidc-identity-consumed"

// githubOIDCConsumption is the durable, non-secret replay record. It stores
// hashes rather than the token or its jti value.
type githubOIDCConsumption struct {
	TokenIDSHA256  string `json:"token_id_sha256"`
	IdentitySHA256 string `json:"identity_sha256"`
	RunID          string `json:"run_id"`
	RunAttempt     string `json:"run_attempt"`
	WorkflowSHA    string `json:"workflow_sha"`
	JobWorkflowSHA string `json:"job_workflow_sha"`
}

// verifyAndConsumeGitHubActionsOIDCIdentity couples verification with a
// durable one-use record in G01's account-pinned journal. Callers receive an
// identity only after its jti hash is synced. This is offline admission state;
// it does not establish issuer-key custody or authorize a provider effect.
func verifyAndConsumeGitHubActionsOIDCIdentity(journal *FileJournal, token string, trustedKeys map[string]*rsa.PublicKey, policy githubOIDCPolicy, now func() time.Time) (githubOIDCIdentity, error) {
	if journal == nil || now == nil || !policy.matchesApproval(journal.approval, now()) {
		return githubOIDCIdentity{}, ErrApproval
	}
	identity, err := verifyGitHubActionsOIDCIdentity(token, trustedKeys, policy, now())
	if err != nil || !identity.matches(policy, now()) {
		return githubOIDCIdentity{}, ErrApproval
	}
	consumption, err := newGitHubOIDCConsumption(identity)
	if err != nil {
		return githubOIDCIdentity{}, ErrApproval
	}
	commitTime := now()
	if !identity.matches(policy, commitTime) || !policy.matchesApproval(journal.approval, commitTime) {
		return githubOIDCIdentity{}, ErrApproval
	}
	release, err := journal.authorizeAt(journal.approval, commitTime)
	if err != nil {
		return githubOIDCIdentity{}, ErrJournal
	}
	defer release()
	err = journal.withEventsLocked(func(events []Event, appendLocked func(Event) error) error {
		if !journal.authorityHeldAt(journal.approval, now()) || githubOIDCTokenIDUsed(events, consumption.TokenIDSHA256) {
			return ErrApproval
		}
		if appendLocked(Event{Kind: githubOIDCConsumedEventKind, GitHubOIDC: &consumption}) != nil {
			return ErrJournal
		}
		if !journal.authorityHeldAt(journal.approval, now()) {
			return ErrJournal
		}
		return nil
	})
	if err != nil {
		return githubOIDCIdentity{}, err
	}
	return identity, nil
}

func newGitHubOIDCConsumption(identity githubOIDCIdentity) (githubOIDCConsumption, error) {
	if !validOIDCString(identity.TokenID, 256) || !validOIDCPositiveDecimal(identity.RunID) || !validOIDCPositiveDecimal(identity.RunAttempt) || !sha.MatchString(identity.WorkflowSHA) || !sha.MatchString(identity.JobWorkflowSHA) {
		return githubOIDCConsumption{}, ErrApproval
	}
	identityBytes, err := json.Marshal(identity)
	if err != nil {
		return githubOIDCConsumption{}, ErrApproval
	}
	tokenID := sha256.Sum256([]byte("gh-runnerd/g01/oidc-jti/v1\x00" + identity.TokenID))
	identityDigest := sha256.Sum256(append([]byte("gh-runnerd/g01/oidc-identity/v1\x00"), identityBytes...))
	return githubOIDCConsumption{
		TokenIDSHA256:  hex.EncodeToString(tokenID[:]),
		IdentitySHA256: hex.EncodeToString(identityDigest[:]),
		RunID:          identity.RunID,
		RunAttempt:     identity.RunAttempt,
		WorkflowSHA:    identity.WorkflowSHA,
		JobWorkflowSHA: identity.JobWorkflowSHA,
	}, nil
}

func validGitHubOIDCConsumptionEvent(event Event) bool {
	consumption := event.GitHubOIDC
	if consumption == nil || event.Kind != githubOIDCConsumedEventKind {
		return false
	}
	other := event
	other.GitHubOIDC = nil
	if !reflect.DeepEqual(other, Event{Sequence: event.Sequence, Kind: githubOIDCConsumedEventKind}) {
		return false
	}
	return validHandoffSHA256(consumption.TokenIDSHA256) && validHandoffSHA256(consumption.IdentitySHA256) &&
		validOIDCPositiveDecimal(consumption.RunID) && validOIDCPositiveDecimal(consumption.RunAttempt) &&
		sha.MatchString(consumption.WorkflowSHA) && sha.MatchString(consumption.JobWorkflowSHA)
}

func githubOIDCTokenIDUsed(events []Event, digest string) bool {
	for _, event := range events {
		if event.GitHubOIDC != nil && event.GitHubOIDC.TokenIDSHA256 == digest {
			return true
		}
	}
	return false
}

func validateGitHubOIDCReplay(events []Event) error {
	seen := make(map[string]struct{})
	for _, event := range events {
		if event.GitHubOIDC == nil {
			continue
		}
		if !validGitHubOIDCConsumptionEvent(event) {
			return ErrJournal
		}
		if _, exists := seen[event.GitHubOIDC.TokenIDSHA256]; exists {
			return ErrJournal
		}
		seen[event.GitHubOIDC.TokenIDSHA256] = struct{}{}
	}
	return nil
}

func (policy githubOIDCPolicy) matchesApproval(approval Approval, now time.Time) bool {
	if !policy.valid() || approval.Validate(now) != nil || approval.GroupPolicy.Version != 3 {
		return false
	}
	callerWorkflow := approval.Organization + "/" + approval.Repository + "/" + approval.WorkflowPath + "@" + approval.WorkflowRef
	calleeParts := strings.Split(approval.GroupPolicy.Workflow, "@")
	return len(calleeParts) == 2 &&
		policy.RepositoryOwner == approval.Organization &&
		policy.RepositoryOwnerID == strconv.FormatInt(approval.GroupPolicy.OrganizationID, 10) &&
		policy.Repository == approval.Organization+"/"+approval.Repository &&
		policy.RepositoryID == strconv.FormatInt(approval.RepositoryID, 10) &&
		policy.RepositoryVisibility == approval.GroupPolicy.RepositoryVisibility &&
		policy.Ref == approval.WorkflowRef && policy.Ref == approval.GroupPolicy.EnvironmentBranchRef &&
		policy.SHA == approval.WorkflowSHA && policy.WorkflowSHA == approval.WorkflowSHA &&
		policy.WorkflowRef == callerWorkflow &&
		policy.JobWorkflowRef == approval.GroupPolicy.Workflow && policy.JobWorkflowSHA == calleeParts[1] &&
		policy.ActorID == strconv.FormatInt(approval.WorkflowActorID, 10) &&
		policy.RunID == strconv.FormatInt(approval.WorkflowRunID, 10) &&
		policy.Environment == approval.GroupPolicy.EnvironmentName
}
