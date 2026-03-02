# entsoe

A Go client to scrape and read content from the [ENTSO-E Electronic Data Interchange (EDI) Library](https://www.entsoe.eu/publications/electronic-data-interchange-edi-library/).

The EDI Library contains all documents and definitions approved by ENTSO-E for the harmonisation and implementation of standardised electronic data interchanges in the European energy sector, including CIM-based ESMP documents, implementation guides, XML schemas, and code lists.

## Installation

```bash
go get github.com/fit-o-matic/fit-commons-go/entsoe
```

## Usage

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"

    "github.com/fit-o-matic/fit-commons-go/entsoe"
)

func main() {
    client := entsoe.New()

    // Fetch all documents from the EDI Library
    docs, err := client.FetchDocuments(context.Background())
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Found %d documents\n\n", len(docs))

    // List sections
    for _, name := range entsoe.SectionNames(docs) {
        sectionDocs := entsoe.FilterBySection(docs, name)
        fmt.Printf("[%s] %d documents\n", name, len(sectionDocs))
    }

    // Filter by file type
    pdfs := entsoe.FilterByExtension(docs, ".pdf")
    fmt.Printf("\n%d PDF documents\n", len(pdfs))

    schemas := entsoe.FilterByExtension(docs, ".xsd", ".zip")
    fmt.Printf("%d schema archives\n", len(schemas))

    // Search by keyword
    results := entsoe.Search(docs, "scheduling")
    for _, d := range results {
        fmt.Println(d)
    }

    // Download a document
    if len(pdfs) > 0 {
        f, _ := os.Create("document.pdf")
        defer f.Close()
        n, err := client.Download(context.Background(), pdfs[0], f)
        if err != nil {
            log.Fatal(err)
        }
        fmt.Printf("Downloaded %d bytes\n", n)
    }
}
```

## API

### Client Methods

| Method | Description |
|--------|-------------|
| `FetchDocuments(ctx)` | Scrape the EDI Library page and return all document links |
| `FetchSections(ctx)` | Fetch documents grouped by section name |
| `FetchSectionNames(ctx)` | Fetch section names in alphabetical order |
| `FetchIECStandards(ctx)` | Fetch all IEC standards with their associated links, sorted by number |
| `FetchPage(ctx)` | Fetch the raw HTML of the EDI Library page |
| `Download(ctx, doc, w)` | Download a document and write its content to a writer |

### Filter Functions

| Function | Description |
|----------|-------------|
| `SectionNames(docs)` | Get unique section names in order of first appearance |
| `FilterBySection(docs, section)` | Filter documents by section name |
| `FilterByExtension(docs, exts...)` | Filter documents by file extension (e.g. `.pdf`, `.zip`) |
| `Search(docs, query)` | Search documents by title (case-insensitive) |

### Client Options

| Option | Description |
|--------|-------------|
| `WithHTTPClient(hc)` | Use a custom `http.Client` |
| `WithLibraryURL(url)` | Override the EDI Library page URL |
| `WithBaseURL(url)` | Override the base URL for resolving relative links |

### IECStandard

Each `IECStandard` returned by `FetchIECStandards` contains:

| Field | Type | Description |
|-------|------|-------------|
| `Number` | `string` | IEC standard number (e.g. `"IEC 62325-451-2"`) |
| `Name` | `string` | Descriptive title |
| `ImplementationGuides` | `[]IECLink` | Implementation guide PDFs |
| `XSD` | `[]IECLink` | XML Schema Definition packages |
| `Schemas` | `[]IECLink` | UML model and schema PDFs |
| `Archives` | `[]IECLink` | Archived older document versions |

Each `IECLink` has `Title` and `URL` fields.
