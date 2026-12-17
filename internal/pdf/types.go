// Package pdf lê documentos PDF e extrai a estrutura necessária para
// verificação do DANFSe: páginas, MediaBox, textos, linhas, retângulos e
// imagens.
package pdf

import (
	"fmt"
	"os"
)

// Color representa uma cor RGB normalizada no intervalo [0, 1].
type Color struct {
	R float64
	G float64
	B float64
}

// Gray cria uma cor em escala de cinza.
func Gray(v float64) Color {
	return Color{R: v, G: v, B: v}
}

// MediaBox define os limites da página no sistema de coordenadas do PDF.
type MediaBox struct {
	X0, Y0, X1, Y1 float64
}

func (b MediaBox) Width() float64  { return b.X1 - b.X0 }
func (b MediaBox) Height() float64 { return b.Y1 - b.Y0 }

// TextRun é um trecho de texto desenhado em uma página.
type TextRun struct {
	Text        string
	Font        string
	NotEmbedded bool // declarada Arial/MSSansSerif sem FontFile (só renomeada)
	Size        float64
	Color       Color
	X           float64
	Y           float64
}

// Line é um segmento de linha traçado em uma página.
type Line struct {
	X1, Y1, X2, Y2 float64
	Width          float64
	Color          Color
}

// Rect é um retângulo preenchido em uma página.
type Rect struct {
	X, Y          float64
	Width, Height float64
	Color         Color
}

// Image é uma imagem posicionada em uma página.
type Image struct {
	Name             string
	X, Y             float64
	Width            float64
	Height           float64
	PixelWidth       int
	PixelHeight      int
	Filter           string
	ColorSpace       string
	BaseColorSpace   string
	Palette          []byte
	BitsPerComponent int
	ImageMask        bool
	Decode           []float64
	Data             []byte
	Decoded          []byte
}

// Page contém os elementos extraídos de uma página do PDF.
type Page struct {
	Number   int
	MediaBox MediaBox
	Rotate   int
	TextRuns []TextRun
	Lines    []Line
	Rects    []Rect
	Images   []Image
}

func (p Page) Width() float64  { return p.MediaBox.Width() }
func (p Page) Height() float64 { return p.MediaBox.Height() }

// Document é um PDF interpretado.
type Document struct {
	Pages []Page
}

// Open lê e interpreta o PDF no caminho informado.
func Open(path string) (*Document, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("lendo PDF: %w", err)
	}
	return Parse(data)
}

// Parse interpreta os bytes de um PDF.
func Parse(data []byte) (*Document, error) {
	doc, err := parseDocument(data)
	if err != nil {
		return nil, err
	}
	return doc, nil
}
