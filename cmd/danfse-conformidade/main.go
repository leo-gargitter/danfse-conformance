package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"text/tabwriter"

	"github.com/leo-gargitter/danfse-conformidade/internal/generator"
	"github.com/leo-gargitter/danfse-conformidade/internal/pdf"
	"github.com/leo-gargitter/danfse-conformidade/internal/report"
	"github.com/leo-gargitter/danfse-conformidade/internal/rules"
	"github.com/leo-gargitter/danfse-conformidade/internal/runner"
)

var Version = "0.1.0"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "uso: danfse-conformidade <check|rules|version> [flags]")
		return 2
	}
	switch args[0] {
	case "check":
		return runCheck(args[1:], stdout, stderr)
	case "rules":
		return runRules(args[1:], stdout, stderr)
	case "version", "--version", "-version":
		fmt.Fprintf(stdout, "danfse-conformidade %s\n", Version)
		return 0
	default:
		fmt.Fprintf(stderr, "comando desconhecido: %s\n", args[0])
		return 2
	}
}

func runRules(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("rules", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "lista o catálogo em JSON")
	ntArg := fs.String("nt", string(rules.DefaultVersion), "versão da NT 008: 1.02 ou 1.03")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	ntVersion, err := rules.ParseVersion(*ntArg)
	if err != nil {
		fmt.Fprintln(stderr, "erro:", err)
		return 2
	}
	catalog := rules.CatalogFor(ntVersion)
	if *asJSON {
		results := make([]report.RuleResult, 0, len(catalog))
		for _, r := range catalog {
			results = append(results, report.RuleResult{
				ID: r.ID, Section: r.Section, Severity: r.Severity,
				Description: r.Description, Status: report.StatusSkip,
			})
		}
		rep := report.New("", "")
		rep.NT = string(ntVersion)
		rep.Results = results
		if err := rep.WriteJSON(stdout); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	}
	tw := tabwriter.NewWriter(stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tNT\tSEVERIDADE\tDESCRIÇÃO")
	for _, r := range catalog {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", r.ID, r.Section, r.Severity, r.Description)
	}
	if err := tw.Flush(); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

func runCheck(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	xmlPath := fs.String("xml", "", "caminho do XML da NFS-e")
	generatorTarget := fs.String("generator", "", "URL do gerador do DANFSe (http/https) ou caminho de executável local")
	pdfPath := fs.String("pdf", "", "caminho de um PDF DANFSe já gerado (dispensa --generator)")
	reportPath := fs.String("report", "", "caminho do relatório JSON de saída")
	htmlPath := fs.String("html", "", "caminho do relatório HTML autocontido de saída")
	asJSON := fs.Bool("json", false, "imprime o relatório em JSON na saída padrão")
	stc := fs.String("stc", "", "situação da NFS-e: 0 válida, 1 substituída ou 2 cancelada")
	canhoto := fs.String("canhoto", "", "inclui o canhoto no DANFSe: true ou false")
	ntArg := fs.String("nt", string(rules.DefaultVersion), "versão da NT 008: 1.02 ou 1.03")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	ntVersion, err := rules.ParseVersion(*ntArg)
	if err != nil {
		fmt.Fprintln(stderr, "erro:", err)
		return 2
	}
	if *xmlPath == "" {
		fmt.Fprintln(stderr, "erro: --xml é obrigatório")
		return 2
	}
	if *generatorTarget == "" && *pdfPath == "" {
		fmt.Fprintln(stderr, "erro: informe a origem do PDF: --generator URL (gera o DANFSe) ou --pdf arquivo (valida um PDF já gerado)")
		return 2
	}
	if *generatorTarget != "" && *pdfPath != "" {
		fmt.Fprintln(stderr, "erro: --generator e --pdf são mutuamente exclusivos (origem do PDF ambígua)")
		return 2
	}
	if *pdfPath != "" {
		f, err := os.Open(*pdfPath)
		if err != nil {
			fmt.Fprintf(stderr, "erro: PDF inacessível: %v\n", err)
			return 2
		}
		if err := f.Close(); err != nil {
			fmt.Fprintf(stderr, "erro: PDF inacessível: %v\n", err)
			return 2
		}
	}
	if *stc != "" && *stc != "0" && *stc != "1" && *stc != "2" {
		fmt.Fprintf(stderr, "erro: --stc inválido: %q (use 0, 1 ou 2)\n", *stc)
		return 2
	}
	opts := generator.Options{STC: *stc}
	if *canhoto != "" {
		b, err := strconv.ParseBool(*canhoto)
		if err != nil {
			fmt.Fprintf(stderr, "erro: --canhoto inválido: %q (use true ou false)\n", *canhoto)
			return 2
		}
		opts.Canhoto = &b
	}
	xmlData, err := os.ReadFile(*xmlPath)
	if err != nil {
		fmt.Fprintf(stderr, "erro: XML inacessível: %v\n", err)
		return 2
	}
	var gen generator.Generator
	if *pdfPath == "" {
		gen, err = generator.New(*generatorTarget)
		if err != nil {
			fmt.Fprintf(stderr, "erro: gerador inválido: %v\n", err)
			return 2
		}
	}

	res, err := runner.Run(context.Background(), runner.Config{
		XMLPath:   *xmlPath,
		PDFPath:   *pdfPath,
		Generator: gen,
		Options:   opts,
	})
	if err != nil {
		fmt.Fprintf(stderr, "erro: %v\n", err)
		return 2
	}

	source := *generatorTarget
	if *pdfPath != "" {
		source = "arquivo: " + *pdfPath
	}
	rep := report.New(*xmlPath, source)
	rep.NT = string(ntVersion)
	rep.ToolVersion = Version
	rep.PDFSHA256 = sha256Hex(res.PDF)
	rep.XMLSHA256 = sha256Hex(xmlData)
	doc, parseErr := pdf.Parse(res.PDF)
	for _, r := range rules.CatalogFor(ntVersion) {
		if parseErr != nil {
			rep.Add(report.RuleResult{
				ID:          r.ID,
				Section:     r.Section,
				Severity:    r.Severity,
				Description: r.Description,
				Status:      report.StatusFail,
				Evidence:    fmt.Sprintf("não foi possível interpretar o PDF: %v", parseErr),
			})
			continue
		}
		rep.Add(r.Evaluate(doc, xmlData))
	}
	rep.Finalize()

	if *reportPath != "" {
		f, err := os.Create(*reportPath)
		if err != nil {
			fmt.Fprintf(stderr, "erro: não foi possível criar relatório: %v\n", err)
			return 2
		}
		err = rep.WriteJSON(f)
		closeErr := f.Close()
		if err != nil {
			fmt.Fprintf(stderr, "erro: não foi possível escrever relatório: %v\n", err)
			return 1
		}
		if closeErr != nil {
			fmt.Fprintf(stderr, "erro: não foi possível fechar relatório: %v\n", closeErr)
			return 1
		}
	}

	if *htmlPath != "" {
		f, err := os.Create(*htmlPath)
		if err != nil {
			fmt.Fprintf(stderr, "erro: não foi possível criar relatório HTML: %v\n", err)
			return 2
		}
		err = rep.WriteHTML(f)
		closeErr := f.Close()
		if err != nil {
			fmt.Fprintf(stderr, "erro: não foi possível escrever relatório HTML: %v\n", err)
			return 2
		}
		if closeErr != nil {
			fmt.Fprintf(stderr, "erro: não foi possível fechar relatório HTML: %v\n", closeErr)
			return 2
		}
	}

	if *asJSON {
		if err := rep.WriteJSON(stdout); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
	} else {
		if err := rep.WriteText(stdout); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
	}
	return rep.ExitCode()
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
