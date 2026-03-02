// Package entsoe provides a client to scrape and read content from the ENTSO-E
// Electronic Data Interchange (EDI) Library.
//
// The EDI Library (https://www.entsoe.eu/publications/electronic-data-interchange-edi-library/)
// contains all documents and definitions approved by ENTSO-E for the harmonisation
// and implementation of standardised electronic data interchanges in the European
// energy sector, including CIM-based ESMP documents, implementation guides,
// schemas, and code lists.
package entsoe

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	// DefaultLibraryURL is the URL of the ENTSO-E EDI Library page.
	DefaultLibraryURL = "https://www.entsoe.eu/publications/electronic-data-interchange-edi-library/"

	// DefaultBaseURL is the root of the ENTSO-E website used to resolve relative links.
	DefaultBaseURL = "https://www.entsoe.eu"
)

// Client fetches and parses the ENTSO-E EDI Library page.
type Client struct {
	httpClient *http.Client
	libraryURL string
	baseURL    string
}

// Option configures a Client.
type Option func(*Client)

// New creates a new ENTSO-E EDI Library client.
func New(opts ...Option) *Client {
	c := &Client{
		httpClient: &http.Client{Timeout: 60 * time.Second},
		libraryURL: DefaultLibraryURL,
		baseURL:    DefaultBaseURL,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// WithHTTPClient sets a custom http.Client (useful for testing or proxies).
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		c.httpClient = hc
	}
}

// WithLibraryURL overrides the EDI Library page URL.
func WithLibraryURL(url string) Option {
	return func(c *Client) {
		c.libraryURL = url
	}
}

// WithBaseURL overrides the base URL used to resolve relative document links.
func WithBaseURL(url string) Option {
	return func(c *Client) {
		c.baseURL = strings.TrimSuffix(url, "/")
	}
}

// Document represents a downloadable document from the EDI Library.
type Document struct {
	// Title is the display text of the document link.
	Title string

	// URL is the absolute download URL.
	URL string

	// Section is the section/category the document belongs to (e.g. "CIM European Style Market Profile").
	Section string
}

// String returns a human-readable representation of the document.
func (d Document) String() string {
	return fmt.Sprintf("[%s] %s → %s", d.Section, d.Title, d.URL)
}

// FileExtension returns the file extension of the document URL (e.g. ".pdf", ".zip", ".xsd").
func (d Document) FileExtension() string {
	u := strings.TrimRight(d.URL, "/")
	// Only consider the last path segment (the filename).
	if slash := strings.LastIndex(u, "/"); slash != -1 {
		u = u[slash+1:]
	}
	// Strip query parameters
	if q := strings.IndexByte(u, '?'); q != -1 {
		u = u[:q]
	}
	if idx := strings.LastIndex(u, "."); idx != -1 {
		return strings.ToLower(u[idx:])
	}
	return ""
}

// FetchDocuments scrapes the EDI Library page and returns all document links
// organized by their section on the page.
func (c *Client) FetchDocuments(ctx context.Context) ([]Document, error) {
	body, err := c.FetchPage(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch EDI library page: %w", err)
	}
	docs, err := parseDocuments(body, c.baseURL)
	if err != nil {
		return nil, fmt.Errorf("parse EDI library page: %w", err)
	}
	return docs, nil
}

// FetchSections scrapes the EDI Library page and returns documents grouped by section.
func (c *Client) FetchSections(ctx context.Context) (map[string][]Document, error) {
	docs, err := c.FetchDocuments(ctx)
	if err != nil {
		return nil, err
	}
	sections := make(map[string][]Document)
	for _, d := range docs {
		sections[d.Section] = append(sections[d.Section], d)
	}
	return sections, nil
}

// SectionNames returns the unique section names from the given documents, preserving
// the order of first appearance.
func SectionNames(docs []Document) []string {
	seen := make(map[string]bool)
	var names []string
	for _, d := range docs {
		if !seen[d.Section] {
			seen[d.Section] = true
			names = append(names, d.Section)
		}
	}
	return names
}

// FetchSectionNames scrapes the EDI Library page and returns all section names
// in alphabetical order, without fetching the documents themselves.
func (c *Client) FetchSectionNames(ctx context.Context) ([]string, error) {
	docs, err := c.FetchDocuments(ctx)
	if err != nil {
		return nil, err
	}
	names := SectionNames(docs)
	sort.Strings(names)
	return names, nil
}

// FilterBySection returns only documents belonging to the given section.
func FilterBySection(docs []Document, section string) []Document {
	var out []Document
	for _, d := range docs {
		if d.Section == section {
			out = append(out, d)
		}
	}
	return out
}

// FilterByExtension returns only documents whose URL ends with one of the given
// extensions (e.g. ".pdf", ".zip", ".xsd"). Matching is case-insensitive.
func FilterByExtension(docs []Document, exts ...string) []Document {
	lower := make(map[string]bool, len(exts))
	for _, e := range exts {
		lower[strings.ToLower(e)] = true
	}
	var out []Document
	for _, d := range docs {
		if lower[d.FileExtension()] {
			out = append(out, d)
		}
	}
	return out
}

// Search returns documents whose title contains the given query (case-insensitive).
func Search(docs []Document, query string) []Document {
	q := strings.ToLower(query)
	var out []Document
	for _, d := range docs {
		if strings.Contains(strings.ToLower(d.Title), q) {
			out = append(out, d)
		}
	}
	return out
}

// Download fetches the content of a document and writes it to w.
// It returns the number of bytes written.
func (c *Client) Download(ctx context.Context, doc Document, w io.Writer) (int64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, doc.URL, nil)
	if err != nil {
		return 0, fmt.Errorf("create download request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("download %q: %w", doc.URL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return 0, fmt.Errorf("download %q: HTTP %d", doc.URL, resp.StatusCode)
	}

	n, err := io.Copy(w, resp.Body)
	if err != nil {
		return n, fmt.Errorf("read download body: %w", err)
	}
	return n, nil
}

// IECLink represents a named download link associated with an IEC standard.
type IECLink struct {
	// Title is the display text of the link.
	Title string

	// URL is the absolute download URL.
	URL string
}

// String returns a human-readable representation of the link.
func (l IECLink) String() string {
	return fmt.Sprintf("%s → %s", l.Title, l.URL)
}

// IECStandard represents an IEC standard referenced on the ENTSO-E EDI Library page.
// Each standard may have associated links for implementation guides, XSD schemas,
// UML/schema documents, and archived older versions.
type IECStandard struct {
	// Number is the IEC standard number (e.g. "IEC 62325-451-2").
	Number string

	// Name is the descriptive title (e.g. "Scheduling business process and contextual model for European market.").
	Name string

	// ImplementationGuides are links to the implementation guide PDFs.
	ImplementationGuides []IECLink

	// XSD are links to the XML Schema Definition packages.
	XSD []IECLink

	// Schemas are links to the UML model and schema PDFs.
	Schemas []IECLink

	// Archives are links to archived older document versions.
	Archives []IECLink
}

// String returns a human-readable representation of the IEC standard.
func (s IECStandard) String() string {
	return fmt.Sprintf("%s: %s", s.Number, s.Name)
}

// HasLinks returns true if the standard has any associated download links.
func (s IECStandard) HasLinks() bool {
	return len(s.ImplementationGuides) > 0 || len(s.XSD) > 0 || len(s.Schemas) > 0 || len(s.Archives) > 0
}

// iecPattern matches IEC standard references like "IEC 62325-451-2: Some Title".
var iecPattern = regexp.MustCompile(`(?i)(IEC\s+\d[\d\-]+\d)\s*[:\-\x{2013}\x{2014}]?\s*(.+)`)

// FetchIECStandards scrapes the EDI Library page and returns all IEC standards
// with their associated links (Implementation Guide, XSD, Schema, Archive),
// sorted by number.
func (c *Client) FetchIECStandards(ctx context.Context) ([]IECStandard, error) {
	body, err := c.FetchPage(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch EDI library page: %w", err)
	}
	standards, err := parseIECStandards(body, c.baseURL)
	if err != nil {
		return nil, fmt.Errorf("parse IEC standards: %w", err)
	}
	sort.Slice(standards, func(i, j int) bool {
		return standards[i].Number < standards[j].Number
	})
	return standards, nil
}

// FetchPage fetches the raw HTML of the EDI Library page.
func (c *Client) FetchPage(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.libraryURL, nil)
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("User-Agent", "fit-commons-go/entsoe")
	req.Header.Set("Accept", "text/html")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("fetch %s: %w", c.libraryURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("fetch %s: HTTP %d", c.libraryURL, resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response body: %w", err)
	}
	return string(data), nil
}
