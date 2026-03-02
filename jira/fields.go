package jira

import (
	"context"
	"fmt"
	"strings"
)

// Field represents a Jira field (standard or custom).
type Field struct {
	ID          string      `json:"id"`
	Key         string      `json:"key"`
	Name        string      `json:"name"`
	Custom      bool        `json:"custom"`
	Orderable   bool        `json:"orderable"`
	Navigable   bool        `json:"navigable"`
	Searchable  bool        `json:"searchable"`
	ClauseNames []string    `json:"clauseNames"`
	Schema      FieldSchema `json:"schema,omitempty"`
}

// FieldSchema describes the type of a field.
type FieldSchema struct {
	Type     string `json:"type"`
	Items    string `json:"items,omitempty"`
	System   string `json:"system,omitempty"`
	Custom   string `json:"custom,omitempty"`
	CustomID int    `json:"customId,omitempty"`
}

// Fields is a collection of Field with search capabilities.
type Fields []Field

// ByName finds a field by exact name match.
func (f Fields) ByName(name string) *Field {
	for i := range f {
		if f[i].Name == name {
			return &f[i]
		}
	}
	return nil
}

// ByNameContains finds fields where name contains the search string (case-insensitive).
func (f Fields) ByNameContains(search string) Fields {
	search = strings.ToLower(search)
	var result Fields
	for _, field := range f {
		if strings.Contains(strings.ToLower(field.Name), search) {
			result = append(result, field)
		}
	}
	return result
}

// ByID finds a field by ID (e.g., "customfield_10001").
func (f Fields) ByID(id string) *Field {
	for i := range f {
		if f[i].ID == id {
			return &f[i]
		}
	}
	return nil
}

// CustomOnly returns only custom fields.
func (f Fields) CustomOnly() Fields {
	var result Fields
	for _, field := range f {
		if field.Custom {
			result = append(result, field)
		}
	}
	return result
}

// GetFields retrieves all fields (standard and custom).
func (c *Client) GetFields(ctx context.Context) (Fields, error) {
	var fields Fields
	if err := c.http.Get(ctx, "/rest/api/2/field", &fields); err != nil {
		return nil, fmt.Errorf("get fields: %w", err)
	}
	return fields, nil
}

// GetCustomFields retrieves only custom fields.
func (c *Client) GetCustomFields(ctx context.Context) (Fields, error) {
	fields, err := c.GetFields(ctx)
	if err != nil {
		return nil, err
	}
	return fields.CustomOnly(), nil
}

// GetFieldByName retrieves a field by exact name match.
func (c *Client) GetFieldByName(ctx context.Context, name string) (*Field, error) {
	fields, err := c.GetFields(ctx)
	if err != nil {
		return nil, err
	}
	field := fields.ByName(name)
	if field == nil {
		return nil, fmt.Errorf("field with name %q not found", name)
	}
	return field, nil
}

// GetAllowedValues retrieves allowed values for a field (e.g., options for a select list).
func (c *Client) GetAllowedValues(ctx context.Context, field Field) ([]Option, error) {
	path := fmt.Sprintf("/rest/api/2/field/%s/option", field.ID)

	var result struct {
		Options []Option `json:"options"`
	}
	if err := c.http.Get(ctx, path, &result); err != nil {
		return nil, fmt.Errorf("get allowed values for field %s: %w", field.ID, err)
	}
	return result.Options, nil
}
