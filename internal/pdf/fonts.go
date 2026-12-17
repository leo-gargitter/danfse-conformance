package pdf

import (
	"encoding/binary"
	"strconv"
	"strings"
	"unicode/utf16"
)

type fontInfo struct {
	baseFont     string
	notEmbedded  bool
	type0        bool
	codeLen      int
	toUnicode    map[uint32]string
	widths       map[uint32]float64
	defaultWidth float64
}

func (s *store) buildFont(fontDict value) *fontInfo {
	d := s.dictOf(fontDict)
	fi := &fontInfo{
		widths:       map[uint32]float64{},
		defaultWidth: 0.5,
	}
	if d == nil {
		return fi
	}
	fi.baseFont = s.name(d["BaseFont"])
	if fi.baseFont == "" {
		fi.baseFont = s.name(d["Name"])
	}
	fi.notEmbedded = !s.fontEmbedded(d)
	fi.type0 = s.name(d["Subtype"]) == "Type0"
	fi.codeLen = 1
	if fi.type0 {
		enc := s.name(d["Encoding"])
		if strings.Contains(enc, "Identity") {
			fi.codeLen = 2
		} else if enc == "" {
			fi.codeLen = 2
		} else {
			fi.codeLen = 2
		}
	}
	if tu, ok := d["ToUnicode"]; ok {
		st := s.deref(tu)
		if st.kind == kindStream {
			if data, err := s.decodeStream(st); err == nil {
				fi.toUnicode = parseToUnicodeCMap(data)
			}
		}
	}
	if fi.type0 {
		if df, ok := d["DescendantFonts"]; ok {
			arr := s.array(df)
			if len(arr) > 0 {
				desc := s.dictOf(arr[0])
				if desc != nil {
					if dw, ok := desc["DW"]; ok {
						fi.defaultWidth = s.number(dw) / 1000
					}
					s.parseCIDWidths(fi, desc["W"])
				}
			}
		}
	} else {
		firstChar := 0
		if fc, ok := d["FirstChar"]; ok {
			firstChar = int(s.number(fc))
		}
		if widths, ok := d["Widths"]; ok {
			for i, w := range s.array(widths) {
				if w.kind == kindNumber {
					fi.widths[uint32(firstChar+i)] = w.num / 1000
				}
			}
		}
		if desc := s.dictOf(d["FontDescriptor"]); desc != nil {
			if mw, ok := desc["MissingWidth"]; ok {
				fi.defaultWidth = s.number(mw) / 1000
			}
		}
	}
	if fi.defaultWidth <= 0 {
		fi.defaultWidth = 0.5
	}
	return fi
}

// fontEmbedded informa se o dicionário da fonte traz um programa de fonte
// embutido (FontFile/FontFile2/FontFile3) — direto ou via DescendantFonts.
func (s *store) fontEmbedded(dd map[string]value) bool {
	if dd == nil {
		return false
	}
	hasFile := func(desc value) bool {
		dm := s.dictOf(desc)
		if dm == nil {
			return false
		}
		for _, k := range []string{"FontFile", "FontFile2", "FontFile3"} {
			if _, ok := dm[k]; ok {
				return true
			}
		}
		return false
	}
	if hasFile(dd["FontDescriptor"]) {
		return true
	}
	if df, ok := dd["DescendantFonts"]; ok {
		arr := s.array(df)
		if len(arr) > 0 {
			if cd := s.dictOf(arr[0]); cd != nil {
				return hasFile(cd["FontDescriptor"])
			}
		}
	}
	return false
}

func (s *store) parseCIDWidths(fi *fontInfo, v value) {
	arr := s.array(v)
	for i := 0; i < len(arr); {
		first := int(s.number(arr[i]))
		i++
		if i >= len(arr) {
			break
		}
		next := s.deref(arr[i])
		if next.kind == kindArray {
			for j, w := range next.arr {
				if w.kind == kindNumber {
					fi.widths[uint32(first+j)] = w.num / 1000
				}
			}
			i++
			continue
		}
		if i+1 >= len(arr) {
			break
		}
		last := int(s.number(arr[i]))
		w := s.number(arr[i+1])
		for c := first; c <= last && c-first < 100000; c++ {
			fi.widths[uint32(c)] = w / 1000
		}
		i += 2
	}
}

func (fi *fontInfo) decode(data []byte) ([]decodedGlyph, string) {
	var glyphs []decodedGlyph
	var b strings.Builder
	if fi.codeLen == 2 {
		for i := 0; i+1 < len(data); i += 2 {
			code := uint32(binary.BigEndian.Uint16(data[i : i+2]))
			glyphs = append(glyphs, decodedGlyph{code: code})
			if s, ok := fi.toUnicode[code]; ok {
				b.WriteString(s)
			} else {
				b.WriteRune(rune(code))
			}
		}
		return glyphs, b.String()
	}
	for _, raw := range data {
		code := uint32(raw)
		glyphs = append(glyphs, decodedGlyph{code: code})
		if s, ok := fi.toUnicode[code]; ok {
			b.WriteString(s)
			continue
		}
		b.WriteRune(winAnsiRune(raw))
	}
	return glyphs, b.String()
}

type decodedGlyph struct {
	code uint32
}

func (fi *fontInfo) width(code uint32) float64 {
	if w, ok := fi.widths[code]; ok {
		return w
	}
	if fi.type0 {
		return fi.defaultWidth
	}
	return fi.defaultWidth
}

func winAnsiRune(b byte) rune {
	if b < 0x80 || b >= 0xA0 {
		return rune(b)
	}
	table := map[byte]rune{
		0x80: '\u20AC', 0x82: '\u201A', 0x83: '\u0192', 0x84: '\u201E',
		0x85: '\u2026', 0x86: '\u2020', 0x87: '\u2021', 0x88: '\u02C6',
		0x89: '\u2030', 0x8A: '\u0160', 0x8B: '\u2039', 0x8C: '\u0152',
		0x8E: '\u017D', 0x91: '\u2018', 0x92: '\u2019', 0x93: '\u201C',
		0x94: '\u201D', 0x95: '\u2022', 0x96: '\u2013', 0x97: '\u2014',
		0x98: '\u02DC', 0x99: '\u2122', 0x9A: '\u0161', 0x9B: '\u203A',
		0x9C: '\u0153', 0x9E: '\u017E', 0x9F: '\u0178',
	}
	if r, ok := table[b]; ok {
		return r
	}
	return rune(b)
}

type cmapToken struct {
	kind byte // 'h' hex, 'w' word, 'n' number, '[' or ']'
	hex  []byte
	word string
	num  float64
}

func tokenizeCMap(data []byte) []cmapToken {
	var toks []cmapToken
	i := 0
	for i < len(data) {
		c := data[i]
		if isWhitespace(c) {
			i++
			continue
		}
		if c == '%' {
			for i < len(data) && data[i] != '\n' && data[i] != '\r' {
				i++
			}
			continue
		}
		switch {
		case c == '<' && i+1 < len(data) && data[i+1] != '<':
			i++
			var digits []byte
			for i < len(data) && data[i] != '>' {
				if !isWhitespace(data[i]) {
					digits = append(digits, data[i])
				}
				i++
			}
			if i < len(data) {
				i++
			}
			if len(digits)%2 == 1 {
				digits = append(digits, '0')
			}
			raw := make([]byte, len(digits)/2)
			for j := 0; j < len(raw); j++ {
				hi := hexVal(digits[j*2])
				lo := hexVal(digits[j*2+1])
				raw[j] = hi<<4 | lo
			}
			toks = append(toks, cmapToken{kind: 'h', hex: raw})
		case c == '[':
			toks = append(toks, cmapToken{kind: '['})
			i++
		case c == ']':
			toks = append(toks, cmapToken{kind: ']'})
			i++
		case c == '/' || c == '(':
			if c == '/' {
				i++
				for i < len(data) && !isDelimiterOrWhitespace(data[i]) {
					i++
				}
			} else {
				i++
				depth := 1
				for i < len(data) && depth > 0 {
					if data[i] == '\\' && i+1 < len(data) {
						i += 2
						continue
					}
					if data[i] == '(' {
						depth++
					} else if data[i] == ')' {
						depth--
					}
					i++
				}
			}
		case (c >= '0' && c <= '9') || c == '-' || c == '+':
			start := i
			for i < len(data) && !isDelimiterOrWhitespace(data[i]) {
				i++
			}
			n, _ := strconv.ParseFloat(string(data[start:i]), 64)
			toks = append(toks, cmapToken{kind: 'n', num: n})
		default:
			start := i
			for i < len(data) && !isDelimiterOrWhitespace(data[i]) {
				i++
			}
			if i == start {
				i++
				continue
			}
			toks = append(toks, cmapToken{kind: 'w', word: string(data[start:i])})
		}
	}
	return toks
}

func hexVal(c byte) byte {
	switch {
	case c >= '0' && c <= '9':
		return c - '0'
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10
	}
	return 0
}

func parseToUnicodeCMap(data []byte) map[uint32]string {
	m := map[uint32]string{}
	toks := tokenizeCMap(data)
	for i := 0; i < len(toks); i++ {
		if toks[i].kind != 'w' {
			continue
		}
		switch toks[i].word {
		case "beginbfchar":
			i++
			for i+1 < len(toks) && !(toks[i].kind == 'w' && toks[i].word == "endbfchar") {
				if toks[i].kind == 'h' && toks[i+1].kind == 'h' {
					code := bytesToUint32(toks[i].hex)
					m[code] = decodeUTF16BE(toks[i+1].hex)
					i += 2
					continue
				}
				i++
			}
		case "beginbfrange":
			i++
			for i < len(toks) && !(toks[i].kind == 'w' && toks[i].word == "endbfrange") {
				if i+2 >= len(toks) || toks[i].kind != 'h' || toks[i+1].kind != 'h' {
					i++
					continue
				}
				lo := bytesToUint32(toks[i].hex)
				hi := bytesToUint32(toks[i+1].hex)
				i += 2
				if i < len(toks) && toks[i].kind == '[' {
					i++
					code := lo
					for i < len(toks) && toks[i].kind != ']' {
						if toks[i].kind == 'h' {
							m[code] = decodeUTF16BE(toks[i].hex)
							code++
						}
						i++
					}
					if i < len(toks) && toks[i].kind == ']' {
						i++
					}
					continue
				}
				if i < len(toks) && toks[i].kind == 'h' {
					start := decodeUTF16First(toks[i].hex)
					for c := lo; c <= hi && c-lo < 100000; c++ {
						m[c] = string(rune(start + int(c-lo)))
					}
					i++
				}
			}
		}
	}
	return m
}

func bytesToUint32(b []byte) uint32 {
	var v uint32
	for _, x := range b {
		v = v<<8 | uint32(x)
	}
	return v
}

func decodeUTF16First(b []byte) int {
	if len(b) == 0 {
		return 0
	}
	if len(b) == 1 {
		return int(b[0])
	}
	return int(binary.BigEndian.Uint16(b[len(b)-2:]))
}

func decodeUTF16BE(b []byte) string {
	if len(b) == 0 {
		return ""
	}
	if len(b)%2 != 0 {
		return string(b)
	}
	units := make([]uint16, len(b)/2)
	for i := range units {
		units[i] = binary.BigEndian.Uint16(b[i*2 : i*2+2])
	}
	return string(utf16.Decode(units))
}
