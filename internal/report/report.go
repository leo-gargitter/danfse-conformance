// Package report define o esquema do relatório JSON e sua renderização em texto e HTML.
package report

import (
	"encoding/json"
	"fmt"
	"io"
	"time"
)

const SchemaVersion = "1"

type Status string

const (
	StatusPass Status = "PASS"
	StatusFail Status = "FAIL"
	StatusSkip Status = "SKIP"
)

type Severity string

const (
	SeverityError Severity = "erro"
	SeverityWarn  Severity = "aviso"
)

type RuleResult struct {
	ID          string   `json:"id"`
	Section     string   `json:"section"`
	Severity    Severity `json:"severity"`
	Description string   `json:"description"`
	Status      Status   `json:"status"`
	Evidence    string   `json:"evidence,omitempty"`
}

type Summary struct {
	Pass int `json:"pass"`
	Fail int `json:"fail"`
	Skip int `json:"skip"`
}

type Report struct {
	SchemaVersion string       `json:"schema_version"`
	GeneratedAt   time.Time    `json:"generated_at"`
	XML           string       `json:"xml,omitempty"`
	Generator     string       `json:"generator,omitempty"`
	NT            string       `json:"nt,omitempty"`
	ToolVersion   string       `json:"tool_version,omitempty"`
	PDFSHA256     string       `json:"pdf_sha256,omitempty"`
	XMLSHA256     string       `json:"xml_sha256,omitempty"`
	Summary       Summary      `json:"summary"`
	Results       []RuleResult `json:"results"`
}

func New(xmlPath, generator string) *Report {
	return &Report{
		SchemaVersion: SchemaVersion,
		GeneratedAt:   time.Now().UTC(),
		XML:           xmlPath,
		Generator:     generator,
		Results:       []RuleResult{},
	}
}

func (r *Report) Add(result RuleResult) {
	r.Results = append(r.Results, result)
}

func (r *Report) Finalize() {
	var s Summary
	for _, res := range r.Results {
		switch res.Status {
		case StatusPass:
			s.Pass++
		case StatusFail:
			s.Fail++
		case StatusSkip:
			s.Skip++
		}
	}
	r.Summary = s
}

func (r *Report) ExitCode() int {
	if r.Summary.Fail > 0 {
		return 1
	}
	return 0
}

func (r *Report) WriteJSON(w io.Writer) error {
	r.Finalize()
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(r)
}

func (r *Report) WriteText(w io.Writer) error {
	r.Finalize()
	if r.NT != "" {
		if _, err := fmt.Fprintf(w, "NT aplicada: %s\n", r.NT); err != nil {
			return err
		}
	}
	for _, res := range r.Results {
		if _, err := fmt.Fprintf(w, "%s %s [%s] (%s) %s\n", res.Status, res.ID, res.Section, res.Severity, res.Description); err != nil {
			return err
		}
		if res.Evidence != "" {
			if _, err := fmt.Fprintf(w, "  evidência: %s\n", res.Evidence); err != nil {
				return err
			}
		}
	}
	_, err := fmt.Fprintf(w, "resumo: %d PASS, %d FAIL, %d SKIP\n", r.Summary.Pass, r.Summary.Fail, r.Summary.Skip)
	return err
}
