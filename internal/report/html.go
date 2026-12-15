package report

import (
	"html/template"
	"io"
)

var htmlTemplate = template.Must(template.New("relatorio").Parse(`<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Relatório de conformidade DANFSe</title>
<style>
  :root { color-scheme: light; }
  * { box-sizing: border-box; }
  body { margin: 0; padding: 24px; font-family: Arial, Helvetica, sans-serif; color: #1f2937; background: #f3f4f6; }
  main { max-width: 1200px; margin: 0 auto; background: #fff; border-radius: 8px; padding: 24px; box-shadow: 0 1px 4px rgba(0,0,0,.12); }
  h1 { margin: 0 0 16px; font-size: 24px; }
  .meta { display: grid; grid-template-columns: max-content 1fr; gap: 4px 16px; margin-bottom: 24px; font-size: 14px; }
  .meta dt { font-weight: bold; color: #4b5563; }
  .meta dd { margin: 0; word-break: break-all; }
  .summary { display: flex; flex-wrap: wrap; gap: 16px; margin-bottom: 24px; }
  .summary div { flex: 1 1 140px; border-radius: 8px; padding: 16px; text-align: center; border: 1px solid #e5e7eb; }
  .summary .count { display: block; font-size: 40px; font-weight: bold; line-height: 1; }
  .summary .label { display: block; margin-top: 4px; font-size: 14px; font-weight: bold; letter-spacing: .05em; }
  .summary .pass { background: #ecfdf5; color: #047857; }
  .summary .fail { background: #fef2f2; color: #b91c1c; }
  .summary .skip { background: #f3f4f6; color: #4b5563; }
  table { width: 100%; border-collapse: collapse; font-size: 13px; }
  th, td { padding: 8px; border: 1px solid #e5e7eb; text-align: left; vertical-align: top; }
  th { background: #f9fafb; font-size: 12px; text-transform: uppercase; letter-spacing: .04em; color: #4b5563; }
  td.evidence { word-break: break-word; }
  .status { display: inline-block; padding: 2px 8px; border-radius: 999px; font-weight: bold; font-size: 12px; }
  .status-PASS { background: #d1fae5; color: #047857; }
  .status-FAIL { background: #fee2e2; color: #b91c1c; }
  .status-SKIP { background: #e5e7eb; color: #4b5563; }
  footer { margin-top: 24px; padding-top: 12px; border-top: 1px solid #e5e7eb; font-size: 12px; color: #6b7280; word-break: break-all; }
  footer p { margin: 4px 0; }
  code { font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; }
</style>
</head>
<body>
<main>
  <h1>Relatório de conformidade DANFSe</h1>
  <dl class="meta">
    <dt>Data</dt><dd>{{.GeneratedAt.Format "2006-01-02 15:04:05 UTC"}}</dd>
    <dt>NT aplicada</dt><dd>{{if .NT}}{{.NT}}{{else}}—{{end}}</dd>
    <dt>Origem do PDF</dt><dd>{{if .Generator}}{{.Generator}}{{else}}—{{end}}</dd>
    <dt>XML</dt><dd>{{if .XML}}{{.XML}}{{else}}—{{end}}</dd>
  </dl>
  <section class="summary" aria-label="Resumo">
    <div class="pass"><span class="count">{{.Summary.Pass}}</span><span class="label">PASS</span></div>
    <div class="fail"><span class="count">{{.Summary.Fail}}</span><span class="label">FAIL</span></div>
    <div class="skip"><span class="count">{{.Summary.Skip}}</span><span class="label">SKIP</span></div>
  </section>
  <table>
    <thead>
      <tr>
        <th>ID</th>
        <th>Seção NT</th>
        <th>Severidade</th>
        <th>Status</th>
        <th>Descrição</th>
        <th>Evidência</th>
      </tr>
    </thead>
    <tbody>
{{- range .Results}}
      <tr>
        <td>{{.ID}}</td>
        <td>{{.Section}}</td>
        <td>{{.Severity}}</td>
        <td><span class="status status-{{.Status}}">{{.Status}}</span></td>
        <td>{{.Description}}</td>
        <td class="evidence">{{if .Evidence}}{{.Evidence}}{{else}}—{{end}}</td>
      </tr>
{{- end}}
    </tbody>
  </table>
  <footer>
    <p>Binário: danfse-conformidade {{if .ToolVersion}}{{.ToolVersion}}{{else}}desconhecida{{end}}</p>
    <p>SHA-256 do PDF: <code>{{if .PDFSHA256}}{{.PDFSHA256}}{{else}}—{{end}}</code></p>
    <p>SHA-256 do XML: <code>{{if .XMLSHA256}}{{.XMLSHA256}}{{else}}—{{end}}</code></p>
  </footer>
</main>
</body>
</html>
`))

// WriteHTML renderiza o relatório em um único arquivo HTML autocontido, sem
// recursos externos, com CSS inline e todo o conteúdo escapado pelo template.
func (r *Report) WriteHTML(w io.Writer) error {
	r.Finalize()
	return htmlTemplate.Execute(w, r)
}
