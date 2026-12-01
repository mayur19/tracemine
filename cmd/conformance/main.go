// Command conformance runs the rediscovery and optimal-alignment suites and
// prints pass/total per suite. Failing cases are expected while the engine
// is under construction; use -strict to turn failures into a non-zero exit.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"tracemine/internal/suite"
)

func main() {
	dir := flag.String("dir", "testdata/conformance", "fixture directory")
	which := flag.String("suite", "all", "all, alignment or rediscovery")
	asJSON := flag.Bool("json", false, "print a JSON report")
	verbose := flag.Bool("v", false, "print every case")
	strict := flag.Bool("strict", false, "exit 1 if any case fails")
	flag.Parse()

	var reports []suite.Report
	if *which == "all" || *which == "alignment" {
		f, err := suite.LoadAlignment(*dir)
		if err != nil {
			fatal(err)
		}
		reports = append(reports, suite.RunAlignment(f))
	}
	if *which == "all" || *which == "rediscovery" {
		f, err := suite.LoadRediscovery(*dir)
		if err != nil {
			fatal(err)
		}
		reports = append(reports, suite.RunRediscovery(f))
	}
	if len(reports) == 0 {
		fatal(fmt.Errorf("unknown suite %q", *which))
	}
	failed := false
	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(reports); err != nil {
			fatal(err)
		}
	}
	for _, r := range reports {
		failed = failed || r.Passed < r.Total
		if *asJSON {
			continue
		}
		if *verbose {
			for _, res := range r.Results {
				mark := "FAIL"
				if res.Pass {
					mark = "pass"
				}
				fmt.Printf("  %s %-8s %s\n", mark, res.ID, res.Detail)
			}
		}
		fmt.Printf("%-12s %3d / %3d passed\n", r.Suite, r.Passed, r.Total)
	}
	if *strict && failed {
		os.Exit(1)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "conformance:", err)
	os.Exit(2)
}
