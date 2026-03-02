package main

import (
	"context"
	"fmt"
	"log"

	"github.com/fit-o-matic/fit-commons-go/entsoe"
)

func main() {
	client := entsoe.New()

	docs, err := client.FetchDocuments(context.Background())
	if err != nil {
		log.Fatalf("Failed to fetch EDI library: %v", err)
	}

	fmt.Printf("Found %d documents in the ENTSO-E EDI Library\n\n", len(docs))
	/*
		// Print documents grouped by section
		for _, section := range entsoe.SectionNames(docs) {
			sectionDocs := entsoe.FilterBySection(docs, section)
			fmt.Printf("=== %s (%d documents) ===\n", section, len(sectionDocs))
			for _, d := range sectionDocs {
				fmt.Printf("  - %s\n    %s\n", d.Title, d.URL)
			}
			fmt.Println()
		}

		// Show summary by file type
		pdfs := entsoe.FilterByExtension(docs, ".pdf")
		zips := entsoe.FilterByExtension(docs, ".zip")
		xsds := entsoe.FilterByExtension(docs, ".xsd")
		xlsx := entsoe.FilterByExtension(docs, ".xlsx", ".xls")

		fmt.Println("--- Summary ---")
		fmt.Printf("  PDFs:    %d\n", len(pdfs))
		fmt.Printf("  ZIPs:    %d\n", len(zips))
		fmt.Printf("  XSDs:    %d\n", len(xsds))
		fmt.Printf("  Sheets:  %d\n", len(xlsx))
	*/

	// Print all section names
	sections, err := client.FetchSectionNames(context.Background())
	if err != nil {
		log.Fatalf("Failed to fetch section names: %v", err)
	}
	fmt.Println("--- Sections ---")
	for _, section := range sections {
		fmt.Printf("  - %s\n", section)
	}

	// List all IEC standards
	standards, err := client.FetchIECStandards(context.Background())
	if err != nil {
		log.Fatalf("Failed to fetch IEC standards: %v", err)
	}
	fmt.Printf("\n--- IEC Standards (%d) ---\n", len(standards))
	for _, s := range standards {
		fmt.Printf("\n  %s: %s\n", s.Number, s.Name)
		for _, l := range s.ImplementationGuides {
			fmt.Printf("    [Implementation Guide] %s\n      %s\n", l.Title, l.URL)
		}
		for _, l := range s.XSD {
			fmt.Printf("    [XSD] %s\n      %s\n", l.Title, l.URL)
		}
		for _, l := range s.Schemas {
			fmt.Printf("    [Schema] %s\n      %s\n", l.Title, l.URL)
		}
		for _, l := range s.Archives {
			fmt.Printf("    [Archive] %s\n      %s\n", l.Title, l.URL)
		}
	}
}
