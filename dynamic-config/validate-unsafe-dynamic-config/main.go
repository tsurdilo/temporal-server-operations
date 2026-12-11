// Command validate-unsafe-dynamic-config checks a Temporal dynamic config file for the values that
// the baseline playbook says never to set (playbooks/production-baseline-dynamic-config.md,
// section 5). It complements `temporal-server validate-dynamic-config`; it does not replace it.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

const (
	exitClean    = 0
	exitFindings = 1
	exitError    = 2
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("validate-unsafe-dynamic-config", flag.ContinueOnError)
	fs.SetOutput(stderr)
	release := fs.String("release", "", "server release the file is for, such as 1.30 or 1.30.2 (required)")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: validate-unsafe-dynamic-config --release <1.NN[.P]> <dynamic-config.yaml>...")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return exitError
	}
	if *release == "" || fs.NArg() == 0 {
		fs.Usage()
		return exitError
	}

	rs, err := LoadRules(embeddedRules)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return exitError
	}
	rel, err := ParseRelease(*release)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return exitError
	}
	if msg := supportMessage(rel, rs); msg != "" {
		fmt.Fprintln(stderr, msg)
		return exitError
	}

	// Every file is checked even when an earlier one fails, so one bad file does not hide the
	// findings of the others. The exit code is the worst of all files.
	code := exitClean
	for _, path := range fs.Args() {
		if c := checkFile(path, rel, rs, stdout, stderr); c > code {
			code = c
		}
	}
	return code
}

func checkFile(path string, rel Release, rs *RuleSet, stdout, stderr io.Writer) int {
	contents, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return exitError
	}
	findings, err := Check(contents, rel, rs)
	if err != nil {
		var le *LoadError
		if errors.As(err, &le) {
			fmt.Fprintf(stderr, "%s: the server cannot load this file: %v\n"+
				"Run `temporal-server validate-dynamic-config` of your server release on it first.\n", path, err)
		} else {
			fmt.Fprintf(stderr, "%s: error: %v\n", path, err)
		}
		return exitError
	}
	if entryCount(contents) == 0 {
		fmt.Fprintf(stdout, "%s: note: the file sets no dynamic configs (empty, or comments only). "+
			"Check that this is the right file.\n", path)
	}
	return report(stdout, path, rel, findings)
}

// supportMessage is empty when the release is covered by the baseline files.
func supportMessage(rel Release, rs *RuleSet) string {
	from, _ := ParseRelease(rs.Supported.From)
	to, _ := ParseRelease(rs.Supported.To)
	rangeText := fmt.Sprintf("this tool covers %s to %s, the releases that have a baseline file", from, to)
	if rel.minorLess(from) {
		return fmt.Sprintf("%s is not supported: %s.", rel, rangeText)
	}
	if to.minorLess(rel) {
		return fmt.Sprintf("%s is not supported yet: %s. Support will come with the baseline file for v%d.%d.",
			rel, rangeText, rel.Major, rel.Minor)
	}
	return ""
}

func report(w io.Writer, path string, rel Release, findings []Finding) int {
	var nFind, nWarn int
	for _, f := range findings {
		if f.Warning {
			nWarn++
		} else {
			nFind++
		}
	}
	fmt.Fprintf(w, "%s (server %s): %d finding(s), %d warning(s)\n", path, rel, nFind, nWarn)
	for _, f := range findings {
		label := "FINDING"
		if f.Warning {
			label = "WARNING"
		}
		fmt.Fprintf(w, "\n%s  %s  [%s]  = %s\n", label, f.Key, f.Constraint, f.Value)
		if f.Detail != "" {
			fmt.Fprintf(w, "    %s\n", f.Detail)
		}
		if f.Rule.OnlyIf != "" {
			fmt.Fprintf(w, "    A problem only if %s.\n", f.Rule.OnlyIf)
		}
		fmt.Fprintf(w, "    %s\n", f.Rule.Problem)
		fmt.Fprintf(w, "    See playbooks/%s\n", f.Rule.Why)
	}
	if nFind > 0 {
		return exitFindings
	}
	return exitClean
}
