package pdf

import (
	"bytes"
	"compress/zlib"
	"encoding/ascii85"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
)

const maxDecodedStreamBytes = 256 << 20

func (s *store) decodeStream(v value) ([]byte, error) {
	if v.kind != kindStream {
		return nil, errors.New("objeto não é um stream")
	}
	data := v.stream
	filters := s.streamFilters(v.dict["Filter"])
	parms := s.streamDecodeParms(v.dict["DecodeParms"])
	for i, f := range filters {
		var parm map[string]value
		if i < len(parms) {
			parm = parms[i]
		}
		var err error
		switch f {
		case "FlateDecode", "Fl":
			data, err = decodeFlate(data)
			if err != nil {
				return nil, err
			}
			data, err = applyPredictor(data, parm)
			if err != nil {
				return nil, err
			}
		case "ASCIIHexDecode", "AHx":
			data, err = decodeASCIIHex(data)
			if err != nil {
				return nil, err
			}
		case "ASCII85Decode", "A85":
			data, err = decodeASCII85(data)
			if err != nil {
				return nil, err
			}
		case "RunLengthDecode", "RL":
			data, err = decodeRunLength(data)
			if err != nil {
				return nil, err
			}
		default:
			return nil, fmt.Errorf("filtro de stream não suportado: %s", f)
		}
		if err != nil {
			return nil, err
		}
	}
	return data, nil
}

func (s *store) streamFilters(v value) []string {
	v = s.deref(v)
	if v.kind == kindName {
		return []string{v.name}
	}
	if v.kind != kindArray {
		return nil
	}
	out := make([]string, 0, len(v.arr))
	for _, item := range v.arr {
		item = s.deref(item)
		if item.kind == kindName {
			out = append(out, item.name)
		}
	}
	return out
}

func (s *store) streamDecodeParms(v value) []map[string]value {
	v = s.deref(v)
	if v.kind == kindDict {
		return []map[string]value{v.dict}
	}
	if v.kind != kindArray {
		return nil
	}
	out := make([]map[string]value, 0, len(v.arr))
	for _, item := range v.arr {
		item = s.deref(item)
		if item.kind == kindDict || item.kind == kindStream {
			out = append(out, item.dict)
		} else {
			out = append(out, nil)
		}
	}
	return out
}

func decodeFlate(data []byte) ([]byte, error) {
	zr, err := zlib.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("stream FlateDecode inválido: %w", err)
	}
	defer zr.Close()
	out, err := io.ReadAll(io.LimitReader(zr, maxDecodedStreamBytes+1))
	if err != nil {
		return nil, fmt.Errorf("descompactando stream: %w", err)
	}
	if len(out) > maxDecodedStreamBytes {
		return nil, errors.New("stream descompactado excede o limite")
	}
	return out, nil
}

func decodeASCIIHex(data []byte) ([]byte, error) {
	var clean []byte
	for _, c := range data {
		if c == '>' {
			break
		}
		if isWhitespace(c) {
			continue
		}
		clean = append(clean, c)
	}
	if len(clean)%2 == 1 {
		clean = append(clean, '0')
	}
	out, err := hex.DecodeString(string(clean))
	if err != nil {
		return nil, fmt.Errorf("stream ASCIIHexDecode inválido: %w", err)
	}
	return out, nil
}

func decodeASCII85(data []byte) ([]byte, error) {
	var clean []byte
	for _, c := range data {
		if isWhitespace(c) {
			continue
		}
		clean = append(clean, c)
		if c == '~' {
			break
		}
	}
	if bytes.HasSuffix(clean, []byte("~>")) {
		clean = clean[:len(clean)-2]
	}
	dst := make([]byte, len(clean)*4/5+4)
	ndst, _, err := ascii85.Decode(dst, clean, true)
	if err != nil {
		return nil, fmt.Errorf("stream ASCII85Decode inválido: %w", err)
	}
	return dst[:ndst], nil
}

func decodeRunLength(data []byte) ([]byte, error) {
	var out []byte
	for i := 0; i < len(data); {
		n := data[i]
		i++
		switch {
		case n == 128:
			return out, nil
		case n < 128:
			count := int(n) + 1
			if i+count > len(data) {
				return nil, errors.New("stream RunLengthDecode truncado")
			}
			out = append(out, data[i:i+count]...)
			i += count
		default:
			if i >= len(data) {
				return nil, errors.New("stream RunLengthDecode truncado")
			}
			count := 257 - int(n)
			b := data[i]
			i++
			for j := 0; j < count; j++ {
				out = append(out, b)
			}
		}
	}
	return out, nil
}

func applyPredictor(data []byte, parm map[string]value) ([]byte, error) {
	if parm == nil {
		return data, nil
	}
	predictor := 0
	if pv, ok := parm["Predictor"]; ok && pv.kind == kindNumber {
		predictor = int(pv.num)
	}
	if predictor < 2 {
		return data, nil
	}
	colors := 1
	if v, ok := parm["Colors"]; ok && v.kind == kindNumber && v.num > 0 {
		colors = int(v.num)
	}
	bpc := 8
	if v, ok := parm["BitsPerComponent"]; ok && v.kind == kindNumber && v.num > 0 {
		bpc = int(v.num)
	}
	columns := 1
	if v, ok := parm["Columns"]; ok && v.kind == kindNumber && v.num > 0 {
		columns = int(v.num)
	}
	rowBytes := (colors*bpc*columns + 7) / 8
	if rowBytes <= 0 {
		return data, nil
	}
	bpp := (colors*bpc + 7) / 8
	if predictor == 2 {
		if len(data)%rowBytes != 0 {
			return nil, errors.New("dados incompatíveis com preditor TIFF")
		}
		out := append([]byte(nil), data...)
		for row := 0; row < len(out); row += rowBytes {
			for i := bpp; i < rowBytes; i++ {
				out[row+i] += out[row+i-bpp]
			}
		}
		return out, nil
	}
	if predictor >= 10 && predictor <= 15 {
		stride := rowBytes + 1
		if len(data)%stride != 0 {
			return nil, errors.New("dados incompatíveis com preditor PNG")
		}
		rows := len(data) / stride
		out := make([]byte, 0, rows*rowBytes)
		prev := make([]byte, rowBytes)
		cur := make([]byte, rowBytes)
		for r := 0; r < rows; r++ {
			filter := data[r*stride]
			rowData := data[r*stride+1 : (r+1)*stride]
			for i := 0; i < rowBytes; i++ {
				left := 0
				if i >= bpp {
					left = int(cur[i-bpp])
				}
				up := int(prev[i])
				upLeft := 0
				if i >= bpp {
					upLeft = int(prev[i-bpp])
				}
				x := int(rowData[i])
				var val int
				switch filter {
				case 0:
					val = x
				case 1:
					val = x + left
				case 2:
					val = x + up
				case 3:
					val = x + (left+up)/2
				case 4:
					val = x + paeth(left, up, upLeft)
				default:
					return nil, fmt.Errorf("filtro PNG desconhecido %d", filter)
				}
				cur[i] = byte(val)
			}
			out = append(out, cur...)
			copy(prev, cur)
		}
		return out, nil
	}
	return data, nil
}

func paeth(a, b, c int) int {
	p := a + b - c
	pa := p - a
	if pa < 0 {
		pa = -pa
	}
	pb := p - b
	if pb < 0 {
		pb = -pb
	}
	pc := p - c
	if pc < 0 {
		pc = -pc
	}
	if pa <= pb && pa <= pc {
		return a
	}
	if pb <= pc {
		return b
	}
	return c
}
