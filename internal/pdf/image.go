package pdf

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"math"
	"strings"
)

func (s *store) imageColorSpace(v value) (name, base string, palette []byte) {
	v = s.deref(v)
	if v.kind == kindName {
		return normalizeColorSpaceName(v.name), "", nil
	}
	if v.kind == kindArray && len(v.arr) > 0 {
		first := normalizeColorSpaceName(s.name(v.arr[0]))
		if first == "Indexed" {
			if len(v.arr) > 1 {
				base = normalizeColorSpaceName(s.name(v.arr[1]))
			}
			if len(v.arr) > 3 {
				lv := s.deref(v.arr[3])
				switch lv.kind {
				case kindString:
					palette = lv.str
				case kindStream:
					if d, err := s.decodeStream(lv); err == nil {
						palette = d
					}
				}
			}
			return "Indexed", base, palette
		}
		if first == "ICCBased" || first == "CalGray" || first == "CalRGB" {
			return first, "", nil
		}
		return first, "", nil
	}
	return "", "", nil
}

func normalizeColorSpaceName(n string) string {
	switch strings.ToLower(strings.TrimSpace(n)) {
	case "g", "devicegray", "calgray":
		return "DeviceGray"
	case "rgb", "devicergb", "calrgb":
		return "DeviceRGB"
	case "cmyk", "devicecmyk":
		return "DeviceCMYK"
	case "i", "indexed":
		return "Indexed"
	case "cs", "icc_based", "iccbased":
		return "ICCBased"
	default:
		return n
	}
}

func (im Image) hasFilter(name string) bool {
	for _, f := range strings.Split(im.Filter, "/") {
		if strings.EqualFold(strings.TrimSpace(f), name) {
			return true
		}
	}
	return false
}

// ToImage converte os pixels de uma imagem embutida no PDF em image.Image.
func (im Image) ToImage() (image.Image, error) {
	if im.hasFilter("DCTDecode") || im.hasFilter("DCT") {
		src := im.Data
		if len(src) == 0 {
			src = im.Decoded
		}
		img, err := jpeg.Decode(bytes.NewReader(src))
		if err != nil {
			return nil, fmt.Errorf("imagem JPEG inválida: %w", err)
		}
		return img, nil
	}

	w, h := im.PixelWidth, im.PixelHeight
	if w <= 0 || h <= 0 {
		return nil, fmt.Errorf("dimensões de pixel inválidas: %dx%d", w, h)
	}
	pix := im.Decoded
	if len(pix) == 0 && im.Filter == "" {
		pix = im.Data
	}
	if len(pix) == 0 {
		return nil, fmt.Errorf("imagem sem pixels decodificados")
	}

	bits := im.BitsPerComponent
	if bits <= 0 {
		bits = 8
	}
	if bits != 1 && bits != 2 && bits != 4 && bits != 8 && bits != 16 {
		return nil, fmt.Errorf("bits por componente não suportado: %d", bits)
	}

	cs := normalizeColorSpaceName(im.ColorSpace)
	if cs == "" {
		cs = "DeviceGray"
	}
	comps := 1
	switch cs {
	case "DeviceGray":
		comps = 1
	case "DeviceRGB", "ICCBased", "CalRGB":
		comps = 3
	case "DeviceCMYK":
		comps = 4
	case "Indexed":
		comps = 1
	default:
		return nil, fmt.Errorf("espaço de cor não suportado: %s", im.ColorSpace)
	}

	baseComps := 1
	if cs == "Indexed" {
		switch normalizeColorSpaceName(im.BaseColorSpace) {
		case "DeviceRGB", "ICCBased", "CalRGB":
			baseComps = 3
		case "DeviceCMYK":
			baseComps = 4
		case "", "DeviceGray":
			baseComps = 1
		default:
			return nil, fmt.Errorf("espaço de cor base indexado não suportado: %s", im.BaseColorSpace)
		}
	}

	rowBytes := (w*bits*comps + 7) / 8
	if rowBytes <= 0 || len(pix) < rowBytes*h {
		return nil, fmt.Errorf("pixels insuficientes: %d bytes, esperado %d (%dx%d, %d bpc, %d componente(s))",
			len(pix), rowBytes*h, w, h, bits, comps)
	}

	maxSample := float64((int(1) << bits) - 1)
	scale := func(sample int, comp int) float64 {
		dmin, dmax := 0.0, 1.0
		if len(im.Decode) >= 2*(comp+1) {
			dmin, dmax = im.Decode[2*comp], im.Decode[2*comp+1]
		}
		v := float64(sample) / maxSample
		if dmax != dmin {
			v = dmin + v*(dmax-dmin)
		}
		if v < 0 {
			v = 0
		}
		if v > 1 {
			v = 1
		}
		return v
	}

	out := image.NewGray(image.Rect(0, 0, w, h))
	row := func(y int) []byte {
		start := y * rowBytes
		return pix[start : start+rowBytes]
	}
	for y := 0; y < h; y++ {
		r := row(y)
		for x := 0; x < w; x++ {
			var lum float64
			if cs == "Indexed" {
				idx := readSampleBits(r, x*bits, bits)
				off := idx * baseComps
				if off+baseComps > len(im.Palette) {
					return nil, fmt.Errorf("índice %d fora da paleta", idx)
				}
				switch baseComps {
				case 1:
					lum = float64(im.Palette[off]) / 255
				case 3:
					lum = (0.299*float64(im.Palette[off]) + 0.587*float64(im.Palette[off+1]) + 0.114*float64(im.Palette[off+2])) / 255
				case 4:
					c, m, yy, k := float64(im.Palette[off])/255, float64(im.Palette[off+1])/255, float64(im.Palette[off+2])/255, float64(im.Palette[off+3])/255
					rr, gg, bb := (1-c)*(1-k), (1-m)*(1-k), (1-yy)*(1-k)
					lum = 0.299*rr + 0.587*gg + 0.114*bb
				}
			} else {
				vals := make([]float64, comps)
				for c := 0; c < comps; c++ {
					bitOffset := (x*comps + c) * bits
					sample := readSampleBits(r, bitOffset, bits)
					vals[c] = scale(sample, c)
				}
				switch comps {
				case 1:
					lum = vals[0]
				case 3:
					lum = 0.299*vals[0] + 0.587*vals[1] + 0.114*vals[2]
				case 4:
					c, m, yy, k := vals[0], vals[1], vals[2], vals[3]
					rr, gg, bb := (1-c)*(1-k), (1-m)*(1-k), (1-yy)*(1-k)
					lum = 0.299*rr + 0.587*gg + 0.114*bb
				}
			}
			g := uint8(math.Round(lum * 255))
			out.Pix[y*out.Stride+x] = g
		}
	}
	return out, nil
}

func readSampleBits(row []byte, bitOffset, bits int) int {
	val := 0
	for n := 0; n < bits; n++ {
		pos := bitOffset + n
		if pos/8 >= len(row) {
			return val << (bits - n)
		}
		b := row[pos/8]
		shift := uint(7 - pos%8)
		val = (val << 1) | int((b>>shift)&1)
	}
	return val
}
