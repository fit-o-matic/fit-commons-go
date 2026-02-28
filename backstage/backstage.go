// Package backstage provides a client for the Backstage Developer Portal API.
package backstage

import (
	"context"
	"fmt"
	"net/url"

	"github.com/fit-o-matic/fit-commons-go/httpc"
)

// Client is a Backstage API client.
type Client struct {
	http    *httpc.Client
	baseURL string
	creds   httpc.CredentialsProvider
}

// Option configures a Client.
type Option func(*Client)

// New creates a new Backstage client.
func New(baseURL string, opts ...Option) *Client {
	c := &Client{
		baseURL: baseURL,
	}

	for _, opt := range opts {
		opt(c)
	}

	httpOpts := []httpc.Option{
		httpc.WithBaseURL(baseURL),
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

// Entity represents a Backstage catalog entity.
type Entity struct {
	APIVersion string         `json:"apiVersion"`
	Kind       string         `json:"kind"`
	Metadata   EntityMetadata `json:"metadata"`
	Spec       map[string]any `json:"spec,omitempty"`
}

// EntityMetadata contains entity metadata fields.
type EntityMetadata struct {
	Name        string            `json:"name"`
	Namespace   string            `json:"namespace,omitempty"`
	Title       string            `json:"title,omitempty"`
	Description string            `json:"description,omitempty"`
	Labels      map[string]string `json:"labels,omitempty"`
	Annotations map[string]string `json:"annotations,omitempty"`
	Tags        []string          `json:"tags,omitempty"`
	UID         string            `json:"uid,omitempty"`
}

// EntityRef is a reference to an entity in the format [kind:]namespace/name.
type EntityRef struct {
	Kind      string
	Namespace string
	Name      string
}

// String returns the string representation of the entity reference.
func (r EntityRef) String() string {
	if r.Kind != "" && r.Namespace != "" {
		return fmt.Sprintf("%s:%s/%s", r.Kind, r.Namespace, r.Name)
	}
	if r.Kind != "" {
		return fmt.Sprintf("%s:%s", r.Kind, r.Name)
	}
	if r.Namespace != "" {
		return fmt.Sprintf("%s/%s", r.Namespace, r.Name)
	}
	return r.Name
}

// CatalogFilter represents filters for catalog queries.
type CatalogFilter struct {
	Kind      string
	Namespace string
	Filters   map[string]string
}

// GetEntities retrieves entities from the catalog with optional filters.
func (c *Client) GetEntities(ctx context.Context, filter *CatalogFilter) ([]Entity, error) {
	path := "/api/catalog/entities"

	if filter != nil {
		params := url.Values{}
		if filter.Kind != "" {
			params.Add("filter", "kind="+filter.Kind)
		}
		if filter.Namespace != "" {
			params.Add("filter", "metadata.namespace="+filter.Namespace)
		}
		for k, v := range filter.Filters {
			params.Add("filter", k+"="+v)
		}
		if len(params) > 0 {
			path += "?" + params.Encode()
		}
	}

	var entities []Entity
	if err := c.http.Get(ctx, path, &entities); err != nil {
		return nil, fmt.Errorf("get entities: %w", err)
	}
	return entities, nil
}

// GetEntity retrieves a single entity by kind, namespace, and name.
func (c *Client) GetEntity(ctx context.Context, kind, namespace, name string) (*Entity, error) {
	path := fmt.Sprintf("/api/catalog/entities/by-name/%s/%s/%s", kind, namespace, name)

	var entity Entity
	if err := c.http.Get(ctx, path, &entity); err != nil {
		return nil, fmt.Errorf("get entity: %w", err)
	}
	return &entity, nil
}

// GetEntityByRef retrieves a single entity by reference.
func (c *Client) GetEntityByRef(ctx context.Context, ref EntityRef) (*Entity, error) {
	namespace := ref.Namespace
	if namespace == "" {
		namespace = "default"
	}
	kind := ref.Kind
	if kind == "" {
		kind = "Component"
	}
	return c.GetEntity(ctx, kind, namespace, ref.Name)
}

// GetTemplates retrieves all template entities.
func (c *Client) GetTemplates(ctx context.Context) ([]Entity, error) {
	return c.GetEntities(ctx, &CatalogFilter{Kind: "template"})
}

// GetComponents retrieves all component entities.
func (c *Client) GetComponents(ctx context.Context) ([]Entity, error) {
	return c.GetEntities(ctx, &CatalogFilter{Kind: "component"})
}

// GetAPIs retrieves all API entities.
func (c *Client) GetAPIs(ctx context.Context) ([]Entity, error) {
	return c.GetEntities(ctx, &CatalogFilter{Kind: "api"})
}

// GetGroups retrieves all group entities.
func (c *Client) GetGroups(ctx context.Context) ([]Entity, error) {
	return c.GetEntities(ctx, &CatalogFilter{Kind: "group"})
}

// GetUsers retrieves all user entities.
func (c *Client) GetUsers(ctx context.Context) ([]Entity, error) {
	return c.GetEntities(ctx, &CatalogFilter{Kind: "user"})
}
