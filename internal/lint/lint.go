package lint

import (
	"fmt"
	"io"
	"sort"
)

// Severity classifies a lint finding.
type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
)

// Finding is a single diagnostic emitted by a linter.
type Finding struct {
	File     string   `json:"file,omitempty"`
	Line     int      `json:"line,omitempty"`
	Col      int      `json:"col,omitempty"`
	Rule     string   `json:"rule"`
	Severity Severity `json:"severity"`
	Message  string   `json:"message"`
}

// Summary tallies checked inputs and findings for a linter run.
type Summary struct {
	Checked  int `json:"checked"`
	Errors   int `json:"errors"`
	Warnings int `json:"warnings"`
}

// Report is the uniform output of a single linter.
type Report struct {
	Lint     string    `json:"lint"`
	Findings []Finding `json:"findings"`
	Summary  Summary   `json:"summary"`
}

// Finalize sorts findings deterministically and computes summary counts.
func (r *Report) Finalize(checked int) {
	SortFindings(r.Findings)
	if r.Findings == nil {
		r.Findings = []Finding{}
	}
	r.Summary = Summary{Checked: checked}
	for _, f := range r.Findings {
		switch f.Severity {
		case SeverityError:
			r.Summary.Errors++
		case SeverityWarning:
			r.Summary.Warnings++
		}
	}
}

// HasErrors reports whether the report contains any error-level findings.
func (r Report) HasErrors() bool {
	return r.Summary.Errors > 0
}

// SortFindings orders findings stably by (file, line, col, rule, message).
func SortFindings(findings []Finding) {
	sort.Slice(findings, func(i, j int) bool {
		a, b := findings[i], findings[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		if a.Col != b.Col {
			return a.Col < b.Col
		}
		if a.Rule != b.Rule {
			return a.Rule < b.Rule
		}
		return a.Message < b.Message
	})
}

// PrintText writes human-readable diagnostics to w.
func PrintText(w io.Writer, r Report) {
	for _, f := range r.Findings {
		loc := f.File
		if f.Line > 0 {
			if f.Col > 0 {
				loc = fmt.Sprintf("%s:%d:%d", f.File, f.Line, f.Col)
			} else {
				loc = fmt.Sprintf("%s:%d", f.File, f.Line)
			}
		}
		if loc != "" {
			fmt.Fprintf(w, "%s: [%s] %s: %s\n", loc, f.Severity, f.Rule, f.Message)
		} else {
			fmt.Fprintf(w, "[%s] %s: %s\n", f.Severity, f.Rule, f.Message)
		}
	}
}
