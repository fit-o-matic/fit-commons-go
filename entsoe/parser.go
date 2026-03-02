package entsoe

import (
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

// parseDocuments extracts document links from the EDI Library HTML.
// It walks the DOM looking for <a> elements whose href points to a downloadable
// resource (PDF, ZIP, XSD, DOCX, XLSX) or a subpage of the EDI library.
// The section is determined by the nearest preceding heading element.
func parseDocuments(htmlContent, baseURL string) ([]Document, error) {
	doc, err := html.Parse(strings.NewReader(htmlContent))
	if err != nil {
		return nil, err
	}

	// Find the main content area — typically a <div> with class containing
	// "content" or "entry-content" or similar. We'll walk the full tree and
	// track heading context.
	var docs []Document
	currentSection := "General"

	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "h1", "h2", "h3", "h4", "h5", "h6":
				text := extractText(n)
				text = strings.TrimSpace(text)
				if text != "" {
					currentSection = text
				}
			case "a":
				href := getAttr(n, "href")
				title := strings.TrimSpace(extractText(n))
				if href != "" && title != "" && isDocumentLink(href) {
					url := resolveURL(href, baseURL)
					docs = append(docs, Document{
						Title:   title,
						URL:     url,
						Section: currentSection,
					})
				}
			}
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(doc)

	return docs, nil
}

// isDocumentLink returns true if the href points to a downloadable document
// or a relevant ENTSO-E subpage (not a navigation or external link).
func isDocumentLink(href string) bool {
	lower := strings.ToLower(href)

	// Skip anchors, mailto, javascript, and empty
	if href == "" || href == "#" || strings.HasPrefix(lower, "mailto:") || strings.HasPrefix(lower, "javascript:") {
		return false
	}

	// Accept direct document downloads
	for _, ext := range []string{".pdf", ".zip", ".xsd", ".docx", ".xlsx", ".doc", ".xls", ".xml", ".wsdl"} {
		if strings.HasSuffix(lower, ext) {
			return true
		}
		// Handle query params after extension
		if strings.Contains(lower, ext+"?") {
			return true
		}
	}

	// Accept ENTSO-E Documents paths (typical download location)
	if strings.Contains(lower, "/documents/edi/") || strings.Contains(lower, "/documents/cim/") {
		return true
	}

	return false
}

// resolveURL turns a relative URL into an absolute one using the base URL.
func resolveURL(href, baseURL string) string {
	if strings.HasPrefix(href, "http://") || strings.HasPrefix(href, "https://") {
		return href
	}
	if strings.HasPrefix(href, "//") {
		return "https:" + href
	}
	if strings.HasPrefix(href, "/") {
		return baseURL + href
	}
	return baseURL + "/" + href
}

// extractText recursively collects all text content from a node.
func extractText(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	var sb strings.Builder
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		sb.WriteString(extractText(child))
	}
	return sb.String()
}

// getAttr returns the value of the named attribute, or "" if not found.
func getAttr(n *html.Node, name string) string {
	for _, a := range n.Attr {
		if a.Key == name {
			return a.Val
		}
	}
	return ""
}

// iecRe matches text like "IEC 62325-451-2: Some Title" or "IEC 62325-301 CIM Extensions".
var iecRe = regexp.MustCompile(`(?i)(IEC\s+\d[\d\-]+\d)\s*[:;\-\x{2013}\x{2014}]?\s*(.*)`)

// parseIECStandards extracts all IEC standards from the HTML.
// The ENTSO-E EDI Library page uses <details> elements for each entry.
// Each <details> has a <summary> with the title, and <p> elements with
// <strong> labels (Implementation Guide, XSD, Schema, Archive) followed
// by <a> links.
func parseIECStandards(htmlContent, baseURL string) ([]IECStandard, error) {
	doc, err := html.Parse(strings.NewReader(htmlContent))
	if err != nil {
		return nil, err
	}

	var standards []IECStandard
	seen := make(map[string]bool)

	var walk func(*html.Node)
	walk = func(n *html.Node) {
		// Look for <details> elements (each wraps one IEC standard / entry).
		if n.Type == html.ElementNode && n.Data == "details" {
			if std, ok := parseDetailsElement(n, baseURL); ok {
				// Deduplicate by number.
				if !seen[std.Number] {
					seen[std.Number] = true
					standards = append(standards, std)
				}
			}
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(doc)

	return standards, nil
}

// parseDetailsElement parses a single <details> element into an IECStandard.
// Returns the standard and true if the summary matches an IEC pattern.
func parseDetailsElement(details *html.Node, baseURL string) (IECStandard, bool) {
	var std IECStandard

	for child := details.FirstChild; child != nil; child = child.NextSibling {
		if child.Type != html.ElementNode {
			continue
		}

		switch child.Data {
		case "summary":
			title := strings.TrimSpace(extractText(child))
			matches := iecRe.FindStringSubmatch(title)
			if matches == nil {
				return std, false
			}
			std.Number = normalizeIECNumber(matches[1])
			std.Name = strings.TrimSpace(matches[2])

		case "p":
			label, links := parseLabeledLinks(child, baseURL)
			if len(links) == 0 {
				continue
			}
			switch classifyLabel(label) {
			case "implementation_guide":
				std.ImplementationGuides = append(std.ImplementationGuides, links...)
			case "xsd":
				std.XSD = append(std.XSD, links...)
			case "schema":
				std.Schemas = append(std.Schemas, links...)
			case "archive":
				std.Archives = append(std.Archives, links...)
			}
		}
	}

	return std, std.Number != ""
}

// parseLabeledLinks extracts the label text from a <strong> element
// and all <a> links from a <p> element.
// E.g. <p><strong>Implementation Guide </strong><a href="...">text</a></p>
func parseLabeledLinks(p *html.Node, baseURL string) (string, []IECLink) {
	var label string
	var links []IECLink

	for child := p.FirstChild; child != nil; child = child.NextSibling {
		if child.Type == html.ElementNode {
			switch child.Data {
			case "strong", "b":
				label = strings.TrimSpace(extractText(child))
			case "a":
				href := getAttr(child, "href")
				title := strings.TrimSpace(extractText(child))
				if href != "" && title != "" {
					links = append(links, IECLink{
						Title: title,
						URL:   resolveURL(href, baseURL),
					})
				}
			}
		}
	}

	return label, links
}

// classifyLabel maps a bold label text to one of the standard link categories.
func classifyLabel(label string) string {
	lower := strings.ToLower(strings.TrimSpace(label))
	switch {
	case strings.Contains(lower, "implementation guide"):
		return "implementation_guide"
	case lower == "xsd" || strings.Contains(lower, "xsd"):
		return "xsd"
	case lower == "schema" || strings.Contains(lower, "schema"):
		return "schema"
	case lower == "archive" || strings.Contains(lower, "archive"):
		return "archive"
	default:
		return ""
	}
}

// normalizeIECNumber normalizes an IEC number by collapsing whitespace
// and ensuring consistent formatting (e.g. "IEC 62325-451-2").
func normalizeIECNumber(raw string) string {
	parts := strings.Fields(raw)
	return strings.Join(parts, " ")
}
