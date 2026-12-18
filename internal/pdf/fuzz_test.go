package pdf

import (
	"os"
	"path/filepath"
	"testing"
)

func FuzzParse(f *testing.F) {
	f.Add([]byte("%PDF-1.7\n"))
	f.Add([]byte("%PDF-1.7\n1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n"))

	fixturesDir := filepath.Join("..", "..", "fixtures")
	entries, err := os.ReadDir(fixturesDir)
	if err != nil {
		f.Fatalf("lendo fixtures: %v", err)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(fixturesDir, entry.Name()))
		if err != nil {
			f.Fatalf("lendo fixture %s: %v", entry.Name(), err)
		}
		f.Add(data)
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		doc, err := Parse(data)
		if err != nil {
			return
		}
		if doc == nil {
			t.Fatal("Parse retornou documento nulo sem erro")
		}
		for _, page := range doc.Pages {
			_ = page.Width()
			_ = page.Height()
			for _, run := range page.TextRuns {
				_ = run.Text
				_ = run.Font
				_ = run.Color
				_ = run.X + run.Y
			}
			for _, rect := range page.Rects {
				_ = rect.X + rect.Y + rect.Width + rect.Height
			}
			for _, line := range page.Lines {
				_ = line.X1 + line.Y1 + line.X2 + line.Y2
			}
			for _, img := range page.Images {
				_ = img.Name
				_ = img.X + img.Y + img.Width + img.Height
				_ = len(img.Data) + len(img.Decoded)
			}
		}
	})
}
