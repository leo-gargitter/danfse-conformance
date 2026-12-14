package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"text/tabwriter"

	"github.com/leo-gargitter/danfse-conformance/internal/generator"
	"github.com/leo-gargitter/danfse-conformance/internal/report"
	"github.com/leo-gargitter/danfse-conformance/internal/rules"
	"github.com/leo-gargitter/danfse-conformance/internal/runner"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "uso: danfse-conformance <check|rules> [flags]")
		return 2
	}
	switch args[0] {
	case "check":
		return runCheck(args[1:], stdout, stderr)
	case "rules":
		return runRules(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "comando desconhecido: %s\n", args[0])
		return 2
	}
}

func runRules(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("rules", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "lista o catálogo em JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	catalog := rules.Catalog()
	if *asJSON {
		results := make([]report.RuleResult, 0, len(catalog))
		for _, r := range catalog {
			results = append(results, report.RuleResult{
				ID: r.ID, Section: r.Section, Severity: r.Severity,
				Description: r.Description, Status: report.StatusSkip,
			})
		}
		rep := report.New("", "")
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
	generatorURL := fs.String("generator", "", "URL do gerador do DANFSe")
	generatorCmd := fs.String("generator-cmd", "", "comando local do gerador em modo subprocesso")
	reportPath := fs.String("report", "", "caminho do relatório JSON de saída")
	pdfPath := fs.String("pdf", "", "caminho para salvar o PDF gerado")
	stc := fs.String("stc", "0", "situação da nota: 0 válida, 1 substituída ou 2 cancelada")
	canhoto := fs.Bool("canhoto", true, "inclui o canhoto no DANFSe")
	asJSON := fs.Bool("json", false, "imprime o relatório em JSON na saída padrão")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *xmlPath == "" {
		fmt.Fprintln(stderr, "erro: --xml é obrigatório")
		return 2
	}
	if *generatorURL == "" && *generatorCmd == "" {
		fmt.Fprintln(stderr, "erro: --generator ou --generator-cmd é obrigatório")
		return 2
	}
	if *generatorURL != "" && *generatorCmd != "" {
		fmt.Fprintln(stderr, "erro: use apenas um entre --generator e --generator-cmd")
		return 2
	}
	if _, err := os.Stat(*xmlPath); err != nil {
		fmt.Fprintf(stderr, "erro: XML inacessível: %v\n", err)
		return 2
	}
	if *generatorURL != "" {
		if _, err := url.ParseRequestURI(*generatorURL); err != nil {
			fmt.Fprintf(stderr, "erro: URL do gerador inválida: %v\n", err)
			return 2
		}
	}

	var gen generator.Generator
	generatorLabel := *generatorURL
	if *generatorCmd != "" {
		gen = &generator.Subprocess{Path: *generatorCmd}
		generatorLabel = "cmd:" + *generatorCmd
	} else {
		client, err := generator.NewHTTPClient(*generatorURL)
		if err != nil {
			fmt.Fprintf(stderr, "erro: %v\n", err)
			return 2
		}
		gen = client
	}

	_, err := runner.Run(context.Background(), runner.Config{
		XMLPath:    *xmlPath,
		OutputPath: *pdfPath,
		Generator:  gen,
		Options: generator.Options{
			STC:     *stc,
			Canhoto: generator.Bool(*canhoto),
		},
	})
	if err != nil {
		fmt.Fprintf(stderr, "erro: %v\n", err)
		return 1
	}

	rep := report.New(*xmlPath, generatorLabel)
	for _, r := range rules.Catalog() {
		rep.Add(report.RuleResult{
			ID:          r.ID,
			Section:     r.Section,
			Severity:    r.Severity,
			Description: r.Description,
			Status:      report.StatusSkip,
			Evidence:    "checagem ainda não implementada",
		})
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
