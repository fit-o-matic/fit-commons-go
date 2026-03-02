// Package bitbucket provides a client for the Bitbucket Server / Data Center REST API (1.0).
package bitbucket

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/fit-o-matic/fit-commons-go/httpc"
)

// Client is a Bitbucket Server API client.
type Client struct {
	http    *httpc.Client
	baseURL string
	creds   httpc.CredentialsProvider
}

// Option configures a Client.
type Option func(*Client)

// New creates a new Bitbucket Server client.
// The baseURL is your Bitbucket Server instance (e.g. "https://bitbucket.example.com").
func New(baseURL string, opts ...Option) *Client {
	c := &Client{
		baseURL: strings.TrimSuffix(baseURL, "/"),
	}

	for _, opt := range opts {
		opt(c)
	}

	httpOpts := []httpc.Option{
		httpc.WithBaseURL(c.baseURL),
		httpc.WithHeader("Accept", "application/json"),
		httpc.WithHeader("Content-Type", "application/json"),
	}
	if c.creds != nil {
		httpOpts = append(httpOpts, httpc.WithCredentials(c.creds))
	}

	if c.http == nil {
		c.http = httpc.New(httpOpts...)
	}

	return c
}

// WithCredentials sets the credentials provider for authentication.
func WithCredentials(p httpc.CredentialsProvider) Option {
	return func(c *Client) {
		c.creds = p
	}
}

// WithHTTPClient sets a custom httpc.Client.
func WithHTTPClient(hc *httpc.Client) Option {
	return func(c *Client) {
		c.http = hc
	}
}

// HTTP returns the underlying httpc.Client for custom API calls.
func (c *Client) HTTP() *httpc.Client {
	return c.http
}

// --- Paginated response ---

// Page is a paginated response from the Bitbucket Server API.
type Page[T any] struct {
	Size          int  `json:"size"`
	Limit         int  `json:"limit"`
	Start         int  `json:"start"`
	IsLastPage    bool `json:"isLastPage"`
	NextPageStart int  `json:"nextPageStart,omitempty"`
	Values        []T  `json:"values"`
}

// --- Project ---

// Project represents a Bitbucket Server project.
type Project struct {
	ID          int    `json:"id"`
	Key         string `json:"key"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Public      bool   `json:"public"`
	Type        string `json:"type,omitempty"`
	Links       Links  `json:"links,omitempty"`
}

// ListProjects lists all projects visible to the authenticated user.
func (c *Client) ListProjects(ctx context.Context, opts *ListOptions) (*Page[Project], error) {
	path := "/rest/api/1.0/projects"
	path = appendListOptions(path, opts)

	var page Page[Project]
	if err := c.http.Get(ctx, path, &page); err != nil {
		return nil, fmt.Errorf("list projects: %w", err)
	}
	return &page, nil
}

// GetProject retrieves a single project by key.
func (c *Client) GetProject(ctx context.Context, projectKey string) (*Project, error) {
	path := fmt.Sprintf("/rest/api/1.0/projects/%s", projectKey)

	var project Project
	if err := c.http.Get(ctx, path, &project); err != nil {
		return nil, fmt.Errorf("get project: %w", err)
	}
	return &project, nil
}

// --- Repository ---

// Repository represents a Bitbucket Server repository.
type Repository struct {
	ID            int     `json:"id"`
	Slug          string  `json:"slug"`
	Name          string  `json:"name"`
	Description   string  `json:"description,omitempty"`
	State         string  `json:"state,omitempty"`
	StatusMessage string  `json:"statusMessage,omitempty"`
	Forkable      bool    `json:"forkable"`
	Public        bool    `json:"public"`
	Project       Project `json:"project"`
	ScmID         string  `json:"scmId,omitempty"`
	Links         Links   `json:"links,omitempty"`
}

// GetRepository retrieves a repository by project key and repo slug.
func (c *Client) GetRepository(ctx context.Context, projectKey, repoSlug string) (*Repository, error) {
	path := fmt.Sprintf("/rest/api/1.0/projects/%s/repos/%s", projectKey, repoSlug)

	var repo Repository
	if err := c.http.Get(ctx, path, &repo); err != nil {
		return nil, fmt.Errorf("get repository: %w", err)
	}
	return &repo, nil
}

// ListRepositories lists repositories in a project.
func (c *Client) ListRepositories(ctx context.Context, projectKey string, opts *ListOptions) (*Page[Repository], error) {
	path := fmt.Sprintf("/rest/api/1.0/projects/%s/repos", projectKey)
	path = appendListOptions(path, opts)

	var page Page[Repository]
	if err := c.http.Get(ctx, path, &page); err != nil {
		return nil, fmt.Errorf("list repositories: %w", err)
	}
	return &page, nil
}

// ListAllRepositories lists all repositories visible to the authenticated user.
func (c *Client) ListAllRepositories(ctx context.Context, opts *ListOptions) (*Page[Repository], error) {
	path := "/rest/api/1.0/repos"
	path = appendListOptions(path, opts)

	var page Page[Repository]
	if err := c.http.Get(ctx, path, &page); err != nil {
		return nil, fmt.Errorf("list all repositories: %w", err)
	}
	return &page, nil
}

// --- Pull Request ---

// PullRequest represents a Bitbucket Server pull request.
type PullRequest struct {
	ID          int             `json:"id"`
	Version     int             `json:"version"`
	Title       string          `json:"title"`
	Description string          `json:"description,omitempty"`
	State       string          `json:"state"` // OPEN, MERGED, DECLINED
	Open        bool            `json:"open"`
	Closed      bool            `json:"closed"`
	Author      *PRParticipant  `json:"author,omitempty"`
	Reviewers   []PRParticipant `json:"reviewers,omitempty"`
	FromRef     PRRef           `json:"fromRef"`
	ToRef       PRRef           `json:"toRef"`
	CreatedDate int64           `json:"createdDate,omitempty"`
	UpdatedDate int64           `json:"updatedDate,omitempty"`
	ClosedDate  int64           `json:"closedDate,omitempty"`
	Links       Links           `json:"links,omitempty"`
}

// PRParticipant represents a pull request participant (author/reviewer).
type PRParticipant struct {
	User     User   `json:"user"`
	Role     string `json:"role,omitempty"` // AUTHOR, REVIEWER
	Approved bool   `json:"approved"`
	Status   string `json:"status,omitempty"` // UNAPPROVED, NEEDS_WORK, APPROVED
}

// PRRef represents a pull request source or destination ref.
type PRRef struct {
	ID           string     `json:"id"`        // e.g. "refs/heads/feature-branch"
	DisplayID    string     `json:"displayId"` // e.g. "feature-branch"
	LatestCommit string     `json:"latestCommit,omitempty"`
	Repository   Repository `json:"repository,omitempty"`
}

// CreatePullRequestInput is the input for creating a pull request.
type CreatePullRequestInput struct {
	Title       string      `json:"title"`
	Description string      `json:"description,omitempty"`
	FromRef     PRRefInput  `json:"fromRef"`
	ToRef       PRRefInput  `json:"toRef"`
	Reviewers   []UserInput `json:"reviewers,omitempty"`
}

// PRRefInput is the ref input for creating a pull request.
type PRRefInput struct {
	ID         string        `json:"id"`
	Repository RepositoryRef `json:"repository,omitempty"`
}

// RepositoryRef references a repository by slug and project key.
type RepositoryRef struct {
	Slug    string     `json:"slug"`
	Project ProjectRef `json:"project,omitempty"`
}

// ProjectRef references a project by key.
type ProjectRef struct {
	Key string `json:"key"`
}

// UserInput references a user for API inputs.
type UserInput struct {
	User UserRef `json:"user"`
}

// UserRef references a user by name.
type UserRef struct {
	Name string `json:"name"`
}

// GetPullRequest retrieves a single pull request.
func (c *Client) GetPullRequest(ctx context.Context, projectKey, repoSlug string, prID int) (*PullRequest, error) {
	path := fmt.Sprintf("/rest/api/1.0/projects/%s/repos/%s/pull-requests/%d", projectKey, repoSlug, prID)

	var pr PullRequest
	if err := c.http.Get(ctx, path, &pr); err != nil {
		return nil, fmt.Errorf("get pull request: %w", err)
	}
	return &pr, nil
}

// ListPullRequests lists pull requests for a repository.
func (c *Client) ListPullRequests(ctx context.Context, projectKey, repoSlug string, opts *ListPullRequestsOptions) (*Page[PullRequest], error) {
	path := fmt.Sprintf("/rest/api/1.0/projects/%s/repos/%s/pull-requests", projectKey, repoSlug)
	if opts != nil {
		params := url.Values{}
		if opts.State != "" {
			params.Set("state", opts.State)
		}
		if opts.Direction != "" {
			params.Set("direction", opts.Direction)
		}
		if opts.At != "" {
			params.Set("at", opts.At)
		}
		if opts.Start > 0 {
			params.Set("start", fmt.Sprintf("%d", opts.Start))
		}
		if opts.Limit > 0 {
			params.Set("limit", fmt.Sprintf("%d", opts.Limit))
		}
		if len(params) > 0 {
			path += "?" + params.Encode()
		}
	}

	var page Page[PullRequest]
	if err := c.http.Get(ctx, path, &page); err != nil {
		return nil, fmt.Errorf("list pull requests: %w", err)
	}
	return &page, nil
}

// CreatePullRequest creates a new pull request.
func (c *Client) CreatePullRequest(ctx context.Context, projectKey, repoSlug string, input CreatePullRequestInput) (*PullRequest, error) {
	path := fmt.Sprintf("/rest/api/1.0/projects/%s/repos/%s/pull-requests", projectKey, repoSlug)

	var pr PullRequest
	if err := c.http.Post(ctx, path, input, &pr); err != nil {
		return nil, fmt.Errorf("create pull request: %w", err)
	}
	return &pr, nil
}

// MergePullRequest merges a pull request by ID.
// The version parameter should match the current PR version to avoid conflicts.
func (c *Client) MergePullRequest(ctx context.Context, projectKey, repoSlug string, prID, version int) (*PullRequest, error) {
	path := fmt.Sprintf("/rest/api/1.0/projects/%s/repos/%s/pull-requests/%d/merge?version=%d", projectKey, repoSlug, prID, version)

	var pr PullRequest
	if err := c.http.Post(ctx, path, nil, &pr); err != nil {
		return nil, fmt.Errorf("merge pull request: %w", err)
	}
	return &pr, nil
}

// DeclinePullRequest declines a pull request by ID.
// The version parameter should match the current PR version to avoid conflicts.
func (c *Client) DeclinePullRequest(ctx context.Context, projectKey, repoSlug string, prID, version int) (*PullRequest, error) {
	path := fmt.Sprintf("/rest/api/1.0/projects/%s/repos/%s/pull-requests/%d/decline?version=%d", projectKey, repoSlug, prID, version)

	var pr PullRequest
	if err := c.http.Post(ctx, path, nil, &pr); err != nil {
		return nil, fmt.Errorf("decline pull request: %w", err)
	}
	return &pr, nil
}

// ApprovePullRequest approves a pull request.
func (c *Client) ApprovePullRequest(ctx context.Context, projectKey, repoSlug string, prID int) error {
	path := fmt.Sprintf("/rest/api/1.0/projects/%s/repos/%s/pull-requests/%d/approve", projectKey, repoSlug, prID)

	if err := c.http.Post(ctx, path, nil, nil); err != nil {
		return fmt.Errorf("approve pull request: %w", err)
	}
	return nil
}

// GetPullRequestDiff retrieves the diff of a pull request.
func (c *Client) GetPullRequestDiff(ctx context.Context, projectKey, repoSlug string, prID int) (*PRDiff, error) {
	path := fmt.Sprintf("/rest/api/1.0/projects/%s/repos/%s/pull-requests/%d/diff", projectKey, repoSlug, prID)

	var diff PRDiff
	if err := c.http.Get(ctx, path, &diff); err != nil {
		return nil, fmt.Errorf("get pull request diff: %w", err)
	}
	return &diff, nil
}

// PRDiff represents the diff output of a pull request.
type PRDiff struct {
	Diffs []FileDiff `json:"diffs"`
}

// FileDiff represents a diff for a single file.
type FileDiff struct {
	Source      *FilePath  `json:"source,omitempty"`
	Destination *FilePath  `json:"destination,omitempty"`
	Hunks       []DiffHunk `json:"hunks,omitempty"`
}

// FilePath represents a file path in a diff.
type FilePath struct {
	Components []string `json:"components"`
	Name       string   `json:"name"`
	ToString   string   `json:"toString"`
}

// DiffHunk represents a hunk in a diff.
type DiffHunk struct {
	SourceLine      int           `json:"sourceLine"`
	SourceSpan      int           `json:"sourceSpan"`
	DestinationLine int           `json:"destinationLine"`
	DestinationSpan int           `json:"destinationSpan"`
	Segments        []DiffSegment `json:"segments"`
}

// DiffSegment represents a segment within a diff hunk.
type DiffSegment struct {
	Type  string     `json:"type"` // ADDED, REMOVED, CONTEXT
	Lines []DiffLine `json:"lines"`
}

// DiffLine represents a single line in a diff.
type DiffLine struct {
	Source      int    `json:"source"`
	Destination int    `json:"destination"`
	Line        string `json:"line"`
}

// --- Branch ---

// Branch represents a Bitbucket Server branch.
type Branch struct {
	ID              string `json:"id"`        // e.g. "refs/heads/main"
	DisplayID       string `json:"displayId"` // e.g. "main"
	Type            string `json:"type,omitempty"`
	LatestCommit    string `json:"latestCommit,omitempty"`
	LatestChangeset string `json:"latestChangeset,omitempty"`
	IsDefault       bool   `json:"isDefault"`
}

// ListBranches lists branches for a repository.
func (c *Client) ListBranches(ctx context.Context, projectKey, repoSlug string, opts *ListOptions) (*Page[Branch], error) {
	path := fmt.Sprintf("/rest/api/1.0/projects/%s/repos/%s/branches", projectKey, repoSlug)
	path = appendListOptions(path, opts)

	var page Page[Branch]
	if err := c.http.Get(ctx, path, &page); err != nil {
		return nil, fmt.Errorf("list branches: %w", err)
	}
	return &page, nil
}

// GetDefaultBranch retrieves the default branch for a repository.
func (c *Client) GetDefaultBranch(ctx context.Context, projectKey, repoSlug string) (*Branch, error) {
	path := fmt.Sprintf("/rest/api/1.0/projects/%s/repos/%s/default-branch", projectKey, repoSlug)

	var branch Branch
	if err := c.http.Get(ctx, path, &branch); err != nil {
		return nil, fmt.Errorf("get default branch: %w", err)
	}
	return &branch, nil
}

// --- Tag ---

// Tag represents a Git tag.
type Tag struct {
	ID           string `json:"id"`        // e.g. "refs/tags/v1.0.0"
	DisplayID    string `json:"displayId"` // e.g. "v1.0.0"
	Type         string `json:"type,omitempty"`
	LatestCommit string `json:"latestCommit,omitempty"`
	Hash         string `json:"hash,omitempty"`
}

// ListTags lists tags for a repository.
func (c *Client) ListTags(ctx context.Context, projectKey, repoSlug string, opts *ListOptions) (*Page[Tag], error) {
	path := fmt.Sprintf("/rest/api/1.0/projects/%s/repos/%s/tags", projectKey, repoSlug)
	path = appendListOptions(path, opts)

	var page Page[Tag]
	if err := c.http.Get(ctx, path, &page); err != nil {
		return nil, fmt.Errorf("list tags: %w", err)
	}
	return &page, nil
}

// --- Commit ---

// Commit represents a Bitbucket Server commit.
type Commit struct {
	ID                 string `json:"id"`
	DisplayID          string `json:"displayId,omitempty"`
	Message            string `json:"message,omitempty"`
	Author             Author `json:"author,omitempty"`
	Committer          Author `json:"committer,omitempty"`
	AuthorTimestamp    int64  `json:"authorTimestamp,omitempty"`
	CommitterTimestamp int64  `json:"committerTimestamp,omitempty"`
}

// Author represents a commit author.
type Author struct {
	Name         string `json:"name,omitempty"`
	EmailAddress string `json:"emailAddress,omitempty"`
}

// GetCommit retrieves a single commit by ID.
func (c *Client) GetCommit(ctx context.Context, projectKey, repoSlug, commitID string) (*Commit, error) {
	path := fmt.Sprintf("/rest/api/1.0/projects/%s/repos/%s/commits/%s", projectKey, repoSlug, commitID)

	var commit Commit
	if err := c.http.Get(ctx, path, &commit); err != nil {
		return nil, fmt.Errorf("get commit: %w", err)
	}
	return &commit, nil
}

// ListCommits lists commits for a repository.
func (c *Client) ListCommits(ctx context.Context, projectKey, repoSlug string, opts *ListCommitsOptions) (*Page[Commit], error) {
	path := fmt.Sprintf("/rest/api/1.0/projects/%s/repos/%s/commits", projectKey, repoSlug)
	if opts != nil {
		params := url.Values{}
		if opts.Until != "" {
			params.Set("until", opts.Until)
		}
		if opts.Since != "" {
			params.Set("since", opts.Since)
		}
		if opts.Path != "" {
			params.Set("path", opts.Path)
		}
		if opts.Start > 0 {
			params.Set("start", fmt.Sprintf("%d", opts.Start))
		}
		if opts.Limit > 0 {
			params.Set("limit", fmt.Sprintf("%d", opts.Limit))
		}
		if len(params) > 0 {
			path += "?" + params.Encode()
		}
	}

	var page Page[Commit]
	if err := c.http.Get(ctx, path, &page); err != nil {
		return nil, fmt.Errorf("list commits: %w", err)
	}
	return &page, nil
}

// --- User ---

// User represents a Bitbucket Server user.
type User struct {
	ID           int    `json:"id,omitempty"`
	Name         string `json:"name"`
	EmailAddress string `json:"emailAddress,omitempty"`
	DisplayName  string `json:"displayName"`
	Active       bool   `json:"active"`
	Slug         string `json:"slug,omitempty"`
	Type         string `json:"type,omitempty"`
	Links        Links  `json:"links,omitempty"`
}

// GetUser retrieves a user by username/slug.
func (c *Client) GetUser(ctx context.Context, userSlug string) (*User, error) {
	path := fmt.Sprintf("/rest/api/1.0/users/%s", userSlug)

	var user User
	if err := c.http.Get(ctx, path, &user); err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	return &user, nil
}

// ListUsers lists users visible to the authenticated user.
func (c *Client) ListUsers(ctx context.Context, opts *ListUsersOptions) (*Page[User], error) {
	path := "/rest/api/1.0/users"
	if opts != nil {
		params := url.Values{}
		if opts.Filter != "" {
			params.Set("filter", opts.Filter)
		}
		if opts.Start > 0 {
			params.Set("start", fmt.Sprintf("%d", opts.Start))
		}
		if opts.Limit > 0 {
			params.Set("limit", fmt.Sprintf("%d", opts.Limit))
		}
		if len(params) > 0 {
			path += "?" + params.Encode()
		}
	}

	var page Page[User]
	if err := c.http.Get(ctx, path, &page); err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	return &page, nil
}

// --- Shared types ---

// Links is a map of link relations to link objects.
type Links map[string]any

// ListOptions are common pagination options.
type ListOptions struct {
	Start int
	Limit int
}

// ListPullRequestsOptions configures a pull request list request.
type ListPullRequestsOptions struct {
	State     string // OPEN, MERGED, DECLINED, ALL
	Direction string // INCOMING, OUTGOING
	At        string // branch ref to filter by
	Start     int
	Limit     int
}

// ListCommitsOptions configures a commit list request.
type ListCommitsOptions struct {
	Until string // commit hash or ref to list up to
	Since string // commit hash or ref to list from (exclusive)
	Path  string // file path filter
	Start int
	Limit int
}

// ListUsersOptions configures a user list request.
type ListUsersOptions struct {
	Filter string // filter by username, display name, or email
	Start  int
	Limit  int
}

func appendListOptions(path string, opts *ListOptions) string {
	if opts == nil {
		return path
	}
	params := url.Values{}
	if opts.Start > 0 {
		params.Set("start", fmt.Sprintf("%d", opts.Start))
	}
	if opts.Limit > 0 {
		params.Set("limit", fmt.Sprintf("%d", opts.Limit))
	}
	if len(params) > 0 {
		path += "?" + params.Encode()
	}
	return path
}
