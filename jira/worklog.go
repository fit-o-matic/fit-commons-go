package jira

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// Worklog represents a time log entry on an issue.
type Worklog struct {
	ID               string `json:"id"`
	Self             string `json:"self"`
	Author           *User  `json:"author,omitempty"`
	UpdateAuthor     *User  `json:"updateAuthor,omitempty"`
	Comment          string `json:"comment,omitempty"`
	Created          string `json:"created"`
	Updated          string `json:"updated"`
	Started          string `json:"started"`
	TimeSpent        string `json:"timeSpent"`
	TimeSpentSeconds int    `json:"timeSpentSeconds"`
	IssueID          string `json:"issueId,omitempty"`
	IssueKey         string `json:"-"` // Set by GetUserWorklogs
}

// Worklogs is a collection of Worklog with helper methods.
type Worklogs []Worklog

// TotalSeconds returns the total time spent in seconds.
func (w Worklogs) TotalSeconds() int {
	total := 0
	for _, wl := range w {
		total += wl.TimeSpentSeconds
	}
	return total
}

// TotalHours returns the total time spent in hours.
func (w Worklogs) TotalHours() float64 {
	return float64(w.TotalSeconds()) / 3600
}

// WorklogResult represents the result of fetching worklogs for an issue.
type WorklogResult struct {
	StartAt    int       `json:"startAt"`
	MaxResults int       `json:"maxResults"`
	Total      int       `json:"total"`
	Worklogs   []Worklog `json:"worklogs"`
}

// WorklogFilter defines filters for retrieving worklogs.
type WorklogFilter struct {
	// Project filters by project key (e.g., "PROJ")
	Project string
	// User filters by username, display name, or email
	User string
	// Issue filters by specific issue key (e.g., "PROJ-123")
	Issue string
	// Time filters worklogs by their started date
	Time TimeRange
}

// GetIssueWorklogs retrieves all worklogs for an issue.
func (c *Client) GetIssueWorklogs(ctx context.Context, issueKeyOrID string) (Worklogs, error) {
	path := fmt.Sprintf("/rest/api/2/issue/%s/worklog", issueKeyOrID)

	var result WorklogResult
	if err := c.http.Get(ctx, path, &result); err != nil {
		return nil, fmt.Errorf("get worklogs: %w", err)
	}
	return result.Worklogs, nil
}

// GetWorklogs retrieves worklogs matching the filter criteria.
func (c *Client) GetWorklogs(ctx context.Context, filter WorklogFilter) (Worklogs, error) {
	// If filtering by specific issue, just get that issue's worklogs
	if filter.Issue != "" {
		worklogs, err := c.GetIssueWorklogs(ctx, filter.Issue)
		if err != nil {
			return nil, err
		}
		return c.filterWorklogs(worklogs, filter), nil
	}

	// Build JQL to find issues with worklogs
	var jqlParts []string

	if filter.Project != "" {
		jqlParts = append(jqlParts, fmt.Sprintf("project = %s", filter.Project))
	}

	if timeJQL := filter.Time.JQL("worklogDate"); timeJQL != "" {
		jqlParts = append(jqlParts, timeJQL)
	}

	if filter.User != "" {
		jqlParts = append(jqlParts, fmt.Sprintf("worklogAuthor = '%s'", filter.User))
	}

	jql := strings.Join(jqlParts, " AND ")
	if jql == "" {
		jql = "worklogDate >= -30d" // Default to last 30 days
	}

	var allWorklogs Worklogs
	startAt := 0
	maxResults := 100

	for {
		result, err := c.Search(ctx, SearchOptions{
			JQL:        jql,
			StartAt:    startAt,
			MaxResults: maxResults,
			Fields:     []string{"key"},
		})
		if err != nil {
			return nil, fmt.Errorf("search issues with worklogs: %w", err)
		}

		for _, issue := range result.Issues {
			worklogs, err := c.GetIssueWorklogs(ctx, issue.Key)
			if err != nil {
				return nil, fmt.Errorf("get worklogs for %s: %w", issue.Key, err)
			}
			for _, wl := range worklogs {
				wl.IssueKey = issue.Key
				allWorklogs = append(allWorklogs, wl)
			}
		}

		if startAt+len(result.Issues) >= result.Total {
			break
		}
		startAt += maxResults
	}

	return c.filterWorklogs(allWorklogs, filter), nil
}

// filterWorklogs applies post-fetch filtering to worklogs.
func (c *Client) filterWorklogs(worklogs Worklogs, filter WorklogFilter) Worklogs {
	var result Worklogs

	for _, wl := range worklogs {
		// Filter by user
		if filter.User != "" && wl.Author != nil {
			if wl.Author.DisplayName != filter.User &&
				wl.Author.EmailAddress != filter.User &&
				wl.Author.AccountID != filter.User {
				continue
			}
		}

		// Filter by time range
		if filter.Time.Op != "" {
			started, err := time.Parse("2006-01-02T15:04:05.000-0700", wl.Started)
			if err != nil {
				continue
			}

			if !filter.Time.Matches(started) {
				continue
			}
		}

		result = append(result, wl)
	}

	return result
}

// GetUserWorklogs retrieves all worklogs for a user within the last N days.
// Deprecated: Use GetWorklogs with WorklogFilter instead.
func (c *Client) GetUserWorklogs(ctx context.Context, username string, days int) (Worklogs, error) {
	return c.GetWorklogs(ctx, WorklogFilter{
		User: username,
		Time: LastNDays(days),
	})
}
