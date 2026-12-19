package handoff

import (
	"encoding/json"
	"slices"
	"strings"
)

// GroupPolicy is independently reviewed configuration, never provider provenance.
// A nonempty v2 policy requires PublicPolicy v3 to bind the invoked reusable
// callee; the legacy v1 receipt schema remains caller-only.
type GroupPolicy struct {
	Version                          int     `json:"version"`
	OrganizationID                   int64   `json:"organization_id"`
	Workflow                         string  `json:"workflow"`
	RepositoryVisibility             string  `json:"repository_visibility,omitempty"`
	EnvironmentName                  string  `json:"environment_name,omitempty"`
	EnvironmentReviewerID            int64   `json:"environment_reviewer_id,omitempty"`
	EnvironmentAdditionalReviewerIDs []int64 `json:"environment_additional_reviewer_ids,omitempty"`
	EnvironmentPreventSelfReview     bool    `json:"environment_prevent_self_review,omitempty"`
	EnvironmentProtectedBranches     bool    `json:"environment_protected_branches,omitempty"`
	EnvironmentBranchRef             string  `json:"environment_branch_ref,omitempty"`
}

func (p *GroupPolicy) UnmarshalJSON(data []byte) error {
	type plain GroupPolicy
	var header struct {
		Version int `json:"version"`
	}
	if json.Unmarshal(data, &header) != nil {
		return ErrInvalid
	}
	var decoded plain
	if header.Version == 3 {
		// Seed every v3-only field so decodeExactObject requires its literal
		// presence. Missing fields must not inherit permissive zero values.
		decoded = plain{
			RepositoryVisibility:         "public",
			EnvironmentName:              "g01-public-canary-approval",
			EnvironmentReviewerID:        1,
			EnvironmentPreventSelfReview: true,
			EnvironmentProtectedBranches: true,
			EnvironmentBranchRef:         "refs/heads/main",
		}
		var fields map[string]json.RawMessage
		if json.Unmarshal(data, &fields) != nil {
			return ErrInvalid
		}
		if _, hasAdditionalReviewers := fields["environment_additional_reviewer_ids"]; hasAdditionalReviewers {
			// Preserve exact-field decoding while allowing the v3 policy to pin
			// the complete reviewer set. Older single-reviewer v3 records remain
			// valid and keep their original canonical representation.
			decoded.EnvironmentAdditionalReviewerIDs = []int64{1}
		}
	} else if header.Version != 2 {
		return ErrInvalid
	}
	if decodeExactObject(data, &decoded, 1024) != nil || decoded.OrganizationID < 1 {
		return ErrInvalid
	}
	*p = GroupPolicy(decoded)
	return nil
}

func (p GroupPolicy) IsZero() bool {
	return p.Version == 0 && p.OrganizationID == 0 && p.Workflow == "" && p.RepositoryVisibility == "" &&
		p.EnvironmentName == "" && p.EnvironmentReviewerID == 0 && len(p.EnvironmentAdditionalReviewerIDs) == 0 &&
		!p.EnvironmentPreventSelfReview && !p.EnvironmentProtectedBranches && p.EnvironmentBranchRef == ""
}

func (p GroupPolicy) Equal(other GroupPolicy) bool {
	return p.Version == other.Version && p.OrganizationID == other.OrganizationID && p.Workflow == other.Workflow &&
		p.RepositoryVisibility == other.RepositoryVisibility && p.EnvironmentName == other.EnvironmentName &&
		p.EnvironmentReviewerID == other.EnvironmentReviewerID &&
		slices.Equal(p.EnvironmentAdditionalReviewerIDs, other.EnvironmentAdditionalReviewerIDs) &&
		p.EnvironmentPreventSelfReview == other.EnvironmentPreventSelfReview &&
		p.EnvironmentProtectedBranches == other.EnvironmentProtectedBranches && p.EnvironmentBranchRef == other.EnvironmentBranchRef
}

func (p GroupPolicy) validEnvironmentReviewerIDs() bool {
	if p.EnvironmentReviewerID < 1 || len(p.EnvironmentAdditionalReviewerIDs) > 5 {
		return false
	}
	previous := int64(0)
	for _, reviewerID := range p.EnvironmentAdditionalReviewerIDs {
		if reviewerID < 1 || reviewerID == p.EnvironmentReviewerID || reviewerID <= previous {
			return false
		}
		previous = reviewerID
	}
	return true
}

// RequiredEnvironmentReviewerIDs returns the exact user IDs pinned by v3.
// The result is sorted to make comparisons independent of GitHub's list order.
func (p GroupPolicy) RequiredEnvironmentReviewerIDs() []int64 {
	if p.Version != 3 || !p.validEnvironmentReviewerIDs() {
		return nil
	}
	ids := make([]int64, 1, 1+len(p.EnvironmentAdditionalReviewerIDs))
	ids[0] = p.EnvironmentReviewerID
	ids = append(ids, p.EnvironmentAdditionalReviewerIDs...)
	slices.Sort(ids)
	return ids
}

func (p GroupPolicy) AllowsEnvironmentReviewer(reviewerID int64) bool {
	if p.Version != 3 || !p.validEnvironmentReviewerIDs() || reviewerID < 1 {
		return false
	}
	return reviewerID == p.EnvironmentReviewerID || slices.Contains(p.EnvironmentAdditionalReviewerIDs, reviewerID)
}

func (p GroupPolicy) Valid(repository, callerPath string) bool {
	if p.IsZero() {
		return true
	}
	if (p.Version != 2 && p.Version != 3) || p.OrganizationID < 1 || !repositoryFullName.MatchString(repository) {
		return false
	}
	if p.Version == 2 && len(p.EnvironmentAdditionalReviewerIDs) != 0 {
		return false
	}
	if p.Version == 3 && (p.RepositoryVisibility != "public" || !component.MatchString(p.EnvironmentName) || p.EnvironmentName == "." || p.EnvironmentName == ".." || !p.validEnvironmentReviewerIDs() || !p.EnvironmentPreventSelfReview || !p.EnvironmentProtectedBranches || p.EnvironmentBranchRef != "refs/heads/main") {
		return false
	}
	parts := strings.Split(p.Workflow, "@")
	if len(parts) != 2 || !sha40Hex.MatchString(parts[1]) || !strings.HasPrefix(parts[0], repository+"/") {
		return false
	}
	path := strings.TrimPrefix(parts[0], repository+"/")
	return workflowPath.MatchString(path) && path != callerPath
}

// Decode these previously unknown response fields only for the selected v2
// contract; legacy callers retain their original unknown-field behavior.
func (p GroupPolicy) MatchesObserved(restriction, selected json.RawMessage) bool {
	if p.IsZero() {
		return true
	}
	var restricted bool
	var workflows []string
	return (p.Version == 2 || p.Version == 3) && json.Unmarshal(restriction, &restricted) == nil && restricted && json.Unmarshal(selected, &workflows) == nil && len(workflows) == 1 && workflows[0] == p.Workflow
}

// AllowsPublicRepositories is true only for the separately versioned public
// canary profile. Legacy policy versions continue to require a private target.
func (p GroupPolicy) AllowsPublicRepositories() bool {
	return p.Version == 3 && p.RepositoryVisibility == "public"
}

// GrantDigest commits the policy to the whole caller request (including raw
// approval digest), target and management scope. Role/mode are selected by the
// independently compiled PublicPolicy and exact PhaseGrant.
func (p GroupPolicy) GrantDigest(r Request, repositoryID, groupID int64, managementScope string) string {
	if p.IsZero() {
		return ""
	}
	if !p.Valid(r.Repository, r.WorkflowPath) || !r.Valid() || repositoryID < 1 || groupID < 1 || (managementScope != "" && managementScope != "organization-only") {
		return ""
	}
	data, _ := json.Marshal(struct {
		Policy          GroupPolicy `json:"policy"`
		Request         Request     `json:"request"`
		RepositoryID    int64       `json:"repository_id"`
		GroupID         int64       `json:"runner_group_id"`
		ManagementScope string      `json:"management_scope"`
	}{p, r, repositoryID, groupID, managementScope})
	domain := "gh-runnerd/exact-group-policy/v2\x00"
	if p.Version == 3 {
		domain = "gh-runnerd/exact-group-policy/v3\x00"
	}
	return Digest(append([]byte(domain), data...))
}
