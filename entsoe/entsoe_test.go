package entsoe

import (
	"testing"
)

const sampleHTML = `<!DOCTYPE html>
<html>
<head><title>EDI Library</title></head>
<body>
<div class="content">
  <h1>Electronic Data Interchange (EDI) Library</h1>
  <p>The EDI Library contains all the documents and definitions.</p>
  <a href="https://www.entsoe.eu/Documents/EDI/Library/EDI_Best_Practices_v2.2.pdf">EDI best practice document v2.2</a>

  <h2>European style market profile (ESMP) documents</h2>

  <h3>Common Information Model (CIM) and CIM based documents</h3>
  <p>IEC 62325 Framework for energy market communications</p>
  <ul>
    <li><a href="/Documents/EDI/Library/CIM/ESMP-v5.0.zip">CIM European Style Market Profile v5.0</a></li>
    <li><a href="/Documents/EDI/Library/CIM/IEC62325-301_Ed3.pdf">IEC 62325-301: CIM Extensions For Markets</a></li>
    <li><a href="/Documents/EDI/Library/CIM/IEC62325-351_v7.pdf">IEC 62325-351: CIM European Market Model Exchange Profile</a></li>
    <li><a href="/Documents/EDI/Library/CIM/IEC62325-451-2_v8.2.pdf">IEC 62325-451-2: Scheduling Business Process</a></li>
  </ul>

  <h3>EIC Data Exchange</h3>
  <ul>
    <li><a href="/Documents/EDI/Library/EIC/eic-data-exchange-v4.1.pdf">EIC Data Exchange Implementation Guide v4.1</a></li>
    <li><a href="/Documents/EDI/Library/EIC/eic-schema-v4.1.xsd">EIC XML Schema v4.1</a></li>
  </ul>

  <h3>Coding Schemes Mapping</h3>
  <ul>
    <li><a href="/Documents/EDI/Library/CodeList/EntsoeCodingSchemes_v93.xlsx">ENTSO-E Code List v93</a></li>
  </ul>

  <h3>Document UML And Schema Archive</h3>
  <ul>
    <li><a href="/Documents/EDI/Library/Schemas/iec62325-451-2_v8.2-schemas.zip">Scheduling Schemas v8.2</a></li>
    <li><a href="/Documents/EDI/Library/Schemas/iec62325-451-6_v3.0-schemas.zip">Transparency Schemas v3.0</a></li>
  </ul>

  <!-- Navigation links that should be ignored -->
  <a href="https://www.entsoe.eu/about/">About</a>
  <a href="mailto:cim@entsoe.eu">cim@entsoe.eu</a>
  <a href="#">Top</a>
  <a href="https://www.linkedin.com/company/entso-e">LinkedIn</a>
</div>
</body>
</html>`

func TestParseDocuments(t *testing.T) {
	docs, err := parseDocuments(sampleHTML, DefaultBaseURL)
	if err != nil {
		t.Fatalf("parseDocuments returned error: %v", err)
	}

	if len(docs) == 0 {
		t.Fatal("expected documents, got none")
	}

	// Verify we got the expected count (navigation links should be filtered out)
	expectedCount := 10
	if len(docs) != expectedCount {
		t.Errorf("expected %d documents, got %d", expectedCount, len(docs))
		for i, d := range docs {
			t.Logf("  [%d] %s", i, d)
		}
	}
}

func TestParseDocuments_Sections(t *testing.T) {
	docs, err := parseDocuments(sampleHTML, DefaultBaseURL)
	if err != nil {
		t.Fatal(err)
	}

	names := SectionNames(docs)
	if len(names) == 0 {
		t.Fatal("expected section names, got none")
	}

	// Should contain at least these sections
	expectedSections := map[string]bool{
		"Common Information Model (CIM) and CIM based documents": true,
		"EIC Data Exchange":               true,
		"Coding Schemes Mapping":          true,
		"Document UML And Schema Archive": true,
	}
	for _, name := range names {
		delete(expectedSections, name)
	}
	for missing := range expectedSections {
		t.Errorf("missing expected section: %q", missing)
	}
}

func TestParseDocuments_URLResolution(t *testing.T) {
	docs, err := parseDocuments(sampleHTML, DefaultBaseURL)
	if err != nil {
		t.Fatal(err)
	}

	for _, d := range docs {
		if !isAbsoluteURL(d.URL) {
			t.Errorf("expected absolute URL, got %q for %q", d.URL, d.Title)
		}
	}
}

func isAbsoluteURL(u string) bool {
	return len(u) > 8 && (u[:7] == "http://" || u[:8] == "https://")
}

func TestFilterByExtension(t *testing.T) {
	docs, err := parseDocuments(sampleHTML, DefaultBaseURL)
	if err != nil {
		t.Fatal(err)
	}

	pdfs := FilterByExtension(docs, ".pdf")
	if len(pdfs) == 0 {
		t.Error("expected PDF documents, got none")
	}
	for _, d := range pdfs {
		if d.FileExtension() != ".pdf" {
			t.Errorf("expected .pdf extension, got %q for %q", d.FileExtension(), d.Title)
		}
	}

	zips := FilterByExtension(docs, ".zip")
	if len(zips) == 0 {
		t.Error("expected ZIP documents, got none")
	}

	schemas := FilterByExtension(docs, ".xsd")
	if len(schemas) == 0 {
		t.Error("expected XSD documents, got none")
	}
}

func TestFilterBySection(t *testing.T) {
	docs, err := parseDocuments(sampleHTML, DefaultBaseURL)
	if err != nil {
		t.Fatal(err)
	}

	cimDocs := FilterBySection(docs, "Common Information Model (CIM) and CIM based documents")
	if len(cimDocs) == 0 {
		t.Error("expected CIM documents, got none")
	}
	for _, d := range cimDocs {
		if d.Section != "Common Information Model (CIM) and CIM based documents" {
			t.Errorf("unexpected section: %q", d.Section)
		}
	}
}

func TestSearch(t *testing.T) {
	docs, err := parseDocuments(sampleHTML, DefaultBaseURL)
	if err != nil {
		t.Fatal(err)
	}

	results := Search(docs, "scheduling")
	if len(results) == 0 {
		t.Error("expected search results for 'scheduling', got none")
	}

	results = Search(docs, "nonexistent-term-xyz")
	if len(results) != 0 {
		t.Errorf("expected no results for nonexistent term, got %d", len(results))
	}
}

func TestDocumentFileExtension(t *testing.T) {
	tests := []struct {
		url  string
		want string
	}{
		{"https://example.com/doc.pdf", ".pdf"},
		{"https://example.com/schema.xsd", ".xsd"},
		{"https://example.com/archive.zip", ".zip"},
		{"https://example.com/file.pdf?v=2", ".pdf"},
		{"https://example.com/noext", ""},
		{"https://example.com/path/", ""},
	}

	for _, tt := range tests {
		d := Document{URL: tt.url}
		got := d.FileExtension()
		if got != tt.want {
			t.Errorf("FileExtension(%q) = %q, want %q", tt.url, got, tt.want)
		}
	}
}

func TestIsDocumentLink(t *testing.T) {
	tests := []struct {
		href string
		want bool
	}{
		{"/Documents/EDI/Library/CIM/foo.pdf", true},
		{"https://www.entsoe.eu/Documents/EDI/Library/bar.zip", true},
		{"/Documents/EDI/Library/schema.xsd", true},
		{"/Documents/EDI/Library/codelist.xlsx", true},
		{"/Documents/CIM/something.docx", true},
		{"mailto:cim@entsoe.eu", false},
		{"#", false},
		{"", false},
		{"javascript:void(0)", false},
		{"https://www.linkedin.com/company/entso-e", false},
		{"https://www.entsoe.eu/about/", false},
	}

	for _, tt := range tests {
		got := isDocumentLink(tt.href)
		if got != tt.want {
			t.Errorf("isDocumentLink(%q) = %v, want %v", tt.href, got, tt.want)
		}
	}
}

func TestResolveURL(t *testing.T) {
	base := "https://www.entsoe.eu"
	tests := []struct {
		href string
		want string
	}{
		{"https://www.entsoe.eu/Documents/foo.pdf", "https://www.entsoe.eu/Documents/foo.pdf"},
		{"/Documents/EDI/Library/foo.pdf", "https://www.entsoe.eu/Documents/EDI/Library/foo.pdf"},
		{"//cdn.example.com/file.zip", "https://cdn.example.com/file.zip"},
		{"relative/path.pdf", "https://www.entsoe.eu/relative/path.pdf"},
	}

	for _, tt := range tests {
		got := resolveURL(tt.href, base)
		if got != tt.want {
			t.Errorf("resolveURL(%q, %q) = %q, want %q", tt.href, base, got, tt.want)
		}
	}
}

const iecHTML = `<!DOCTYPE html>
<html>
<head><title>EDI Library</title></head>
<body>
<div class="content">
  <h1>Electronic Data Interchange (EDI) Library</h1>
  <h2>European style market profile (ESMP) documents</h2>
  <h3>Common Information Model (CIM) and CIM based documents</h3>

  <details class="nc-details" id="Common_information_model__CIM__extensions_for_markets">
    <summary>IEC 62325-301: Common information model (CIM) extensions for markets</summary>
    <p>International Standard Ed1 since 2014.</p>
    <p><strong>Implementation Guide </strong><a href="https://webstore.iec.ch/preview/info_iec62325-301.pdf" target="_blank">Common information model (CIM) extensions for markets</a></p>
  </details>

  <details class="nc-details" id="Acknowledgement_business_process">
    <summary>IEC 62325-451-1: Acknowledgement business process and contextual model for CIM European market</summary>
    <p>International Standard Ed2 since 2017</p>
    <p><strong>Implementation Guide </strong><a href="https://webstore.iec.ch/preview/info_iec62325-451-1.pdf" target="_blank">Acknowledgement business process</a></p>
    <p><strong>XSD</strong> <a href="https://www.entsoe.eu/Documents/EDI/Library/CIM_xsd_package_v2025.7z" target="_blank">iec 62325-451-1</a></p>
    <p><strong>Schema</strong> <a href="https://eepublicdownloads.entsoe.eu/clean-documents/EDI/Library/cim_based/schema/Acknowledgement_document_uml_model_and_schema_v1.1.pdf" target="_blank">Acknowledgement</a></p>
    <p><strong>Archive</strong> <a href="https://www.entsoe.eu/Documents/EDI/Library/cim_based/archive/Acknowledgement V6 and older.zip" target="_blank">Acknowledgement document (EAD)</a></p>
  </details>

  <details class="nc-details" id="Scheduling_business_process">
    <summary>IEC 62325-451-2: Scheduling business process and contextual model for European market.</summary>
    <p>International Standard Ed1 since 2014.</p>
    <p><strong>Implementation Guide </strong><a href="https://webstore.iec.ch/preview/info_iec62325-451-2.pdf" target="_blank">Scheduling business process</a></p>
    <p><strong>XSD</strong> <a href="https://www.entsoe.eu/Documents/EDI/Library/CIM_xsd_package_v2025.7z" target="_blank">iec 62325-451-2</a></p>
    <p><strong>Schema</strong> <a href="/Documents/EDI/Library/cim_based/schema/Schedule_document_uml_model_and_schema_v1.1.pdf" target="_blank">Schedule</a> <a href="/Documents/EDI/Library/cim_based/schema/Confirmation_document_UML_model_and_schema_v1.2.pdf" target="_blank">Confirmation</a> <a href="/Documents/EDI/Library/cim_based/schema/Anomaly_document_UML_model_and_schema_v1.1.pdf" target="_blank">Anomaly</a></p>
    <p><strong>Archive</strong> <a href="https://www.entsoe.eu/Documents/EDI/Library/cim_based/archive/ESS_V4R1_and_older.zip" target="_blank">ENTSO-E Scheduling System (ESS)</a></p>
  </details>

  <details class="nc-details" id="Transparency_Platform_publications">
    <summary>IEC 62325-451-6: Transparency Platform publications</summary>
    <p>International Standard Ed1 since 2015</p>
    <p><strong>Implementation Guide</strong> <a href="https://webstore.iec.ch/preview/info_iec62325-451-6.pdf" target="_blank">Publication of information on market</a></p>
    <p><strong>Implementation Guide</strong> <a href="https://www.entsoe.eu/Documents/MC/MoP_v3r3_Final_Clean.zip" target="_blank">Manual of Procedures (MoP) v3.3</a></p>
    <p><strong>XSD</strong> <a href="https://www.entsoe.eu/Documents/EDI/Library/CIM_xsd_package_v2025.7z" target="_blank">iec 62325-451-6</a></p>
    <p><strong>Schema</strong> <a href="/Documents/EDI/Library/cim_based/schema/Balancing_document_UML_model_v2.5.pdf" target="_blank">Balancing</a> <a href="/Documents/EDI/Library/cim_based/schema/Transmission_network_v1.1.pdf" target="_blank">Transmission Network</a></p>
    <p><strong>Archive</strong> <a href="/Documents/EDI/Library/cim_based/01_Balancing_Publication_IG_V1.0.pdf" target="_blank">Balancing Publication</a></p>
  </details>

  <!-- Non-IEC entry should be ignored -->
  <details class="nc-details" id="EIC_data_exchange">
    <summary>EIC data exchange</summary>
    <p><strong>Implementation Guide </strong><a href="/Documents/EDI/Library/cim_based/EIC_Data_Exchange_IG_v1.2.pdf" target="_blank">ENTSO-E EIC data exchange</a></p>
  </details>
</div>
</body>
</html>`

func TestParseIECStandards(t *testing.T) {
	standards, err := parseIECStandards(iecHTML, DefaultBaseURL)
	if err != nil {
		t.Fatalf("parseIECStandards returned error: %v", err)
	}

	// Should find 4 IEC standards (non-IEC "EIC data exchange" is skipped)
	if len(standards) != 4 {
		t.Errorf("expected 4 IEC standards, got %d", len(standards))
		for _, s := range standards {
			t.Logf("  %s", s)
		}
	}

	expected := map[string]bool{
		"IEC 62325-301":   true,
		"IEC 62325-451-1": true,
		"IEC 62325-451-2": true,
		"IEC 62325-451-6": true,
	}

	found := make(map[string]bool)
	for _, s := range standards {
		found[s.Number] = true
		t.Logf("  %s", s)
	}

	for num := range expected {
		if !found[num] {
			t.Errorf("missing expected IEC standard: %s", num)
		}
	}
}

func TestParseIECStandards_Links(t *testing.T) {
	standards, err := parseIECStandards(iecHTML, DefaultBaseURL)
	if err != nil {
		t.Fatal(err)
	}

	// Find IEC 62325-451-2 which has all 4 link types
	var scheduling *IECStandard
	for i, s := range standards {
		if s.Number == "IEC 62325-451-2" {
			scheduling = &standards[i]
			break
		}
	}
	if scheduling == nil {
		t.Fatal("IEC 62325-451-2 not found")
	}

	if len(scheduling.ImplementationGuides) != 1 {
		t.Errorf("expected 1 implementation guide, got %d", len(scheduling.ImplementationGuides))
	}
	if len(scheduling.XSD) != 1 {
		t.Errorf("expected 1 XSD link, got %d", len(scheduling.XSD))
	}
	if len(scheduling.Schemas) != 3 {
		t.Errorf("expected 3 schema links, got %d", len(scheduling.Schemas))
	}
	if len(scheduling.Archives) != 1 {
		t.Errorf("expected 1 archive link, got %d", len(scheduling.Archives))
	}

	// Verify URL resolution for relative links
	for _, s := range scheduling.Schemas {
		if !isAbsoluteURL(s.URL) {
			t.Errorf("schema URL not absolute: %q", s.URL)
		}
	}
}

func TestParseIECStandards_MultipleImplementationGuides(t *testing.T) {
	standards, err := parseIECStandards(iecHTML, DefaultBaseURL)
	if err != nil {
		t.Fatal(err)
	}

	// IEC 62325-451-6 has two Implementation Guide entries
	var transparency *IECStandard
	for i, s := range standards {
		if s.Number == "IEC 62325-451-6" {
			transparency = &standards[i]
			break
		}
	}
	if transparency == nil {
		t.Fatal("IEC 62325-451-6 not found")
	}

	if len(transparency.ImplementationGuides) != 2 {
		t.Errorf("expected 2 implementation guides, got %d", len(transparency.ImplementationGuides))
	}
}

func TestParseIECStandards_HasLinks(t *testing.T) {
	standards, err := parseIECStandards(iecHTML, DefaultBaseURL)
	if err != nil {
		t.Fatal(err)
	}

	for _, s := range standards {
		if !s.HasLinks() {
			t.Errorf("IEC standard %s has no links", s.Number)
		}
	}
}

func TestParseIECStandards_NamesNotEmpty(t *testing.T) {
	standards, err := parseIECStandards(iecHTML, DefaultBaseURL)
	if err != nil {
		t.Fatal(err)
	}

	for _, s := range standards {
		if s.Name == "" {
			t.Errorf("IEC standard %s has empty name", s.Number)
		}
	}
}

func TestParseIECStandards_NoDuplicates(t *testing.T) {
	standards, err := parseIECStandards(iecHTML, DefaultBaseURL)
	if err != nil {
		t.Fatal(err)
	}

	seen := make(map[string]int)
	for _, s := range standards {
		seen[s.Number]++
		if seen[s.Number] > 1 {
			t.Errorf("duplicate IEC standard: %s (count: %d)", s.Number, seen[s.Number])
		}
	}
}
