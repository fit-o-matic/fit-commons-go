// Package jira provides a client for the Jira REST API.
package jira

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/fit-o-matic/fit-commons-go/httpc"
)

// Client is a Jira API client.
type Client struct {
	http    *httpc.Client
	baseURL string
	creds   httpc.CredentialsProvider
}

// Option configures a Client.
type Option func(*Client)

// New creates a new Jira client.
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

// Issue represents a Jira issue.
type Issue struct {
	ID     string      `json:"id"`
	Key    string      `json:"key"`
	Self   string      `json:"self"`
	Fields IssueFields `json:"fields"`
}

// IssueFields contains the fields of a Jira issue.
type IssueFields struct {
	Summary     string      `json:"summary"`
	Description string      `json:"description,omitempty"`
	Status      *Status     `json:"status,omitempty"`
	IssueType   *IssueType  `json:"issuetype,omitempty"`
	Priority    *Priority   `json:"priority,omitempty"`
	Assignee    *User       `json:"assignee,omitempty"`
	Reporter    *User       `json:"reporter,omitempty"`
	Project     *Project    `json:"project,omitempty"`
	Created     string      `json:"created,omitempty"`
	Updated     string      `json:"updated,omitempty"`
	Labels      []string    `json:"labels,omitempty"`
	Components  []Component `json:"components,omitempty"`
}

// Status represents a Jira issue status.
type Status struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Self string `json:"self"`
}

// IssueType represents a Jira issue type.
type IssueType struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Self string `json:"self"`
}

// Priority represents a Jira priority.
type Priority struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Self string `json:"self"`
}

// User represents a Jira user.
type User struct {
	AccountID    string `json:"accountId"`
	DisplayName  string `json:"displayName"`
	EmailAddress string `json:"emailAddress,omitempty"`
	Self         string `json:"self"`
	Active       bool   `json:"active"`
}

// Project represents a Jira project.
type Project struct {
	ID   string `json:"id"`
	Key  string `json:"key"`
	Name string `json:"name"`
	Self string `json:"self"`
}

// Component represents a Jira component.
type Component struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Self string `json:"self"`
}

// SearchResult represents the result of a JQL search.
type SearchResult struct {
	StartAt    int     `json:"startAt"`
	MaxResults int     `json:"maxResults"`
	Total      int     `json:"total"`
	Issues     []Issue `json:"issues"`
}

// SearchOptions configures a search request.
type SearchOptions struct {
	JQL        string
	StartAt    int
	MaxResults int
	Fields     []string
}

// GetIssue retrieves an issue by key or ID.
func (c *Client) GetIssue(ctx context.Context, keyOrID string) (*Issue, error) {
	path := fmt.Sprintf("/rest/api/2/issue/%s", keyOrID)

	var issue Issue
	if err := c.http.Get(ctx, path, &issue); err != nil {
		return nil, fmt.Errorf("get issue: %w", err)
	}
	return &issue, nil
}

// Search searches for issues using JQL.
func (c *Client) Search(ctx context.Context, opts SearchOptions) (*SearchResult, error) {
	params := url.Values{}
	if opts.JQL != "" {
		params.Set("jql", opts.JQL)
	}
	if opts.StartAt > 0 {
		params.Set("startAt", fmt.Sprintf("%d", opts.StartAt))
	}
	if opts.MaxResults > 0 {
		params.Set("maxResults", fmt.Sprintf("%d", opts.MaxResults))
	}
	if len(opts.Fields) > 0 {
		params.Set("fields", strings.Join(opts.Fields, ","))
	}

	path := "/rest/api/2/search"
	if len(params) > 0 {
		path += "?" + params.Encode()
	}

	var result SearchResult
	if err := c.http.Get(ctx, path, &result); err != nil {
		return nil, fmt.Errorf("search issues: %w", err)
	}
	return &result, nil
}

// GetProject retrieves a project by key or ID.
func (c *Client) GetProject(ctx context.Context, keyOrID string) (*Project, error) {
	path := fmt.Sprintf("/rest/api/2/project/%s", keyOrID)

	var project Project
	if err := c.http.Get(ctx, path, &project); err != nil {
		return nil, fmt.Errorf("get project: %w", err)
	}
	return &project, nil
}

// GetProjects retrieves all projects.
func (c *Client) GetProjects(ctx context.Context) ([]Project, error) {
	var projects []Project
	if err := c.http.Get(ctx, "/rest/api/2/project", &projects); err != nil {
		return nil, fmt.Errorf("get projects: %w", err)
	}
	return projects, nil
}

// GetCurrentUser retrieves the currently authenticated user.
func (c *Client) GetCurrentUser(ctx context.Context) (*User, error) {
	var user User
	if err := c.http.Get(ctx, "/rest/api/2/myself", &user); err != nil {
		return nil, fmt.Errorf("get current user: %w", err)
	}
	return &user, nil
}

// CreateIssueRequest represents a request to create an issue.
type CreateIssueRequest struct {
	Fields CreateIssueFields `json:"fields"`
}

// CreateIssueFields contains fields for creating an issue.
type CreateIssueFields struct {
	Project     ProjectRef   `json:"project"`
	Summary     string       `json:"summary"`
	Description string       `json:"description,omitempty"`
	IssueType   IssueTypeRef `json:"issuetype"`
}

// ProjectRef is a reference to a project.
type ProjectRef struct {
	Key string `json:"key,omitempty"`
	ID  string `json:"id,omitempty"`
}

// IssueTypeRef is a reference to an issue type.
type IssueTypeRef struct {
	Name string `json:"name,omitempty"`
	ID   string `json:"id,omitempty"`
}

// CreateIssueResponse is the response from creating an issue.
type CreateIssueResponse struct {
	ID   string `json:"id"`
	Key  string `json:"key"`
	Self string `json:"self"`
}

// CreateIssue creates a new issue.
func (c *Client) CreateIssue(ctx context.Context, req CreateIssueRequest) (*CreateIssueResponse, error) {
	var resp CreateIssueResponse
	if err := c.http.Post(ctx, "/rest/api/2/issue", req, &resp); err != nil {
		return nil, fmt.Errorf("create issue: %w", err)
	}
	return &resp, nil
}

// ChangelogHistory represents a changelog entry.
type ChangelogHistory struct {
	ID      string          `json:"id"`
	Author  User            `json:"author"`
	Created string          `json:"created"`
	Items   []ChangelogItem `json:"items"`
}

// ChangelogItem represents a single change.
type ChangelogItem struct {
	Field      string `json:"field"`
	FromString string `json:"fromString"`
	ToString   string `json:"toString"`
}

// IssueWithChangelog includes changelog data.
type IssueWithChangelog struct {
	Issue
	Changelog struct {
		Histories []ChangelogHistory `json:"histories"`
	} `json:"changelog"`
}

// GetIssueWithChangelog returns an issue with its changelog.
func (c *Client) GetIssueWithChangelog(ctx context.Context, issueKey string) (*IssueWithChangelog, error) {
	path := fmt.Sprintf("/rest/api/2/issue/%s?expand=changelog", issueKey)
	var issue IssueWithChangelog
	if err := c.http.Get(ctx, path, &issue); err != nil {
		return nil, fmt.Errorf("get issue with changelog: %w", err)
	}
	return &issue, nil
}

// GetMyRecentActivity returns issues the current user modified in the given duration.
func (c *Client) GetMyRecentActivity(ctx context.Context, hours int) (*SearchResult, error) {
	return c.Search(ctx, SearchOptions{
		JQL:        fmt.Sprintf("updatedDate >= -%dh AND (assignee = currentUser() OR reporter = currentUser()) ORDER BY updated DESC", hours),
		MaxResults: 100,
	})
}

// GetRecentActivity for a user returns issues the specified user modified in the given duration.
func (c *Client) GetUserActivities(ctx context.Context, username string, days int) (*SearchResult, error) {
	return c.Search(ctx, SearchOptions{
		JQL:        fmt.Sprintf("updatedDate >= -%dd AND (assignee = %s OR reporter = %s) ORDER BY updated DESC", days, username, username),
		MaxResults: 100,
	})
}
