package rules

import (
	"fmt"
	"image"
	"image/color"

	"github.com/leo-gargitter/danfse-conformidade/internal/pdf"
	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
)

func decodeQRBitmap(img image.Image, hints map[gozxing.DecodeHintType]interface{}) (string, error) {
	bmp, err := gozxing.NewBinaryBitmapFromImage(img)
	if err != nil {
		return "", err
	}
	reader := qrcode.NewQRCodeReader()
	res, err := reader.Decode(bmp, hints)
	if err != nil {
		return "", err
	}
	return res.GetText(), nil
}

func scaleGrayImage(src image.Image, factor int) *image.Gray {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := image.NewGray(image.Rect(0, 0, w*factor, h*factor))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := color.GrayModel.Convert(src.At(b.Min.X+x, b.Min.Y+y)).(color.Gray)
			for dy := 0; dy < factor; dy++ {
				for dx := 0; dx < factor; dx++ {
					dst.SetGray(x*factor+dx, y*factor+dy, c)
				}
			}
		}
	}
	return dst
}

// decodeQRPayload extrai o conteúdo textual de um QR Code rasterizado.
func decodeQRPayload(im pdf.Image) (string, error) {
	img, err := im.ToImage()
	if err != nil {
		return "", fmt.Errorf("extraindo pixels da imagem: %w", err)
	}
	baseHints := map[gozxing.DecodeHintType]interface{}{
		gozxing.DecodeHintType_TRY_HARDER: true,
	}
	attempts := []struct {
		img   image.Image
		hints map[gozxing.DecodeHintType]interface{}
		label string
	}{
		{img, baseHints, "original"},
		{img, map[gozxing.DecodeHintType]interface{}{
			gozxing.DecodeHintType_TRY_HARDER:    true,
			gozxing.DecodeHintType_ALSO_INVERTED: true,
		}, "invertido"},
		{img, map[gozxing.DecodeHintType]interface{}{
			gozxing.DecodeHintType_PURE_BARCODE: true,
		}, "puro"},
	}
	bounds := img.Bounds()
	pixels := bounds.Dx() * bounds.Dy()
	for _, factor := range []int{2, 3} {
		if pixels*factor*factor > 16_000_000 {
			continue
		}
		attempts = append(attempts, struct {
			img   image.Image
			hints map[gozxing.DecodeHintType]interface{}
			label string
		}{scaleGrayImage(img, factor), baseHints, fmt.Sprintf("%dx", factor)})
	}
	var lastErr error
	for _, attempt := range attempts {
		text, err := decodeQRBitmap(attempt.img, attempt.hints)
		if err == nil && text != "" {
			return text, nil
		}
		if err != nil {
			lastErr = err
		}
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("nenhum QR Code reconhecido")
	}
	return "", lastErr
}
