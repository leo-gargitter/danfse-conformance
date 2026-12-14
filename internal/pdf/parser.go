package pdf

import (
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

type valueKind int

const (
	kindNull valueKind = iota
	kindBool
	kindNumber
	kindName
	kindString
	kindArray
	kindDict
	kindRef
	kindStream
)

type value struct {
	kind   valueKind
	b      bool
	num    float64
	name   string
	str    []byte
	arr    []value
	dict   map[string]value
	refNum int
	refGen int
	stream []byte
}

func nullValue() value { return value{kind: kindNull} }

func isWhitespace(c byte) bool {
	switch c {
	case 0, '\t', '\n', '\f', '\r', ' ':
		return true
	}
	return false
}

func isDelimiter(c byte) bool {
	switch c {
	case '(', ')', '<', '>', '[', ']', '{', '}', '/', '%':
		return true
	}
	return false
}

func isDelimiterOrWhitespace(c byte) bool {
	return isWhitespace(c) || isDelimiter(c)
}

type parser struct {
	data      []byte
	pos       int
	allowRefs bool
}

func (p *parser) skipWhitespace() {
	for p.pos < len(p.data) {
		c := p.data[p.pos]
		if isWhitespace(c) {
			p.pos++
			continue
		}
		if c == '%' {
			for p.pos < len(p.data) && p.data[p.pos] != '\n' && p.data[p.pos] != '\r' {
				p.pos++
			}
			continue
		}
		break
	}
}

func (p *parser) parseValue() (value, error) {
	p.skipWhitespace()
	if p.pos >= len(p.data) {
		return nullValue(), errors.New("fim inesperado do PDF")
	}
	c := p.data[p.pos]
	switch {
	case c == '/':
		return p.parseName()
	case c == '(':
		s, err := p.parseLiteralString()
		if err != nil {
			return nullValue(), err
		}
		return value{kind: kindString, str: s}, nil
	case c == '<' && p.pos+1 < len(p.data) && p.data[p.pos+1] == '<':
		return p.parseDict()
	case c == '<':
		s, err := p.parseHexString()
		if err != nil {
			return nullValue(), err
		}
		return value{kind: kindString, str: s}, nil
	case c == '[':
		return p.parseArray()
	case c == '+' || c == '-' || c == '.' || (c >= '0' && c <= '9'):
		return p.parseNumberOrRef()
	default:
		return p.parseKeywordValue()
	}
}

func (p *parser) parseName() (value, error) {
	p.pos++
	start := p.pos
	var out []byte
	for p.pos < len(p.data) {
		c := p.data[p.pos]
		if isDelimiterOrWhitespace(c) {
			break
		}
		if c == '#' && p.pos+2 < len(p.data) {
			if b, err := hex.DecodeString(string(p.data[p.pos+1 : p.pos+3])); err == nil {
				out = append(out, b...)
				p.pos += 3
				continue
			}
		}
		out = append(out, c)
		p.pos++
	}
	if len(out) == 0 {
		out = append(out, p.data[start:p.pos]...)
	}
	return value{kind: kindName, name: string(out)}, nil
}

func (p *parser) parseLiteralString() ([]byte, error) {
	p.pos++
	depth := 1
	var out []byte
	for p.pos < len(p.data) {
		c := p.data[p.pos]
		p.pos++
		switch c {
		case '\\':
			if p.pos >= len(p.data) {
				break
			}
			e := p.data[p.pos]
			p.pos++
			switch e {
			case 'n':
				out = append(out, '\n')
			case 'r':
				out = append(out, '\r')
			case 't':
				out = append(out, '\t')
			case 'b':
				out = append(out, '\b')
			case 'f':
				out = append(out, '\f')
			case '(', ')', '\\':
				out = append(out, e)
			case '\r':
				if p.pos < len(p.data) && p.data[p.pos] == '\n' {
					p.pos++
				}
			case '\n':
			default:
				if e >= '0' && e <= '7' {
					v := int(e - '0')
					for n := 0; n < 2 && p.pos < len(p.data); n++ {
						d := p.data[p.pos]
						if d < '0' || d > '7' {
							break
						}
						v = v*8 + int(d-'0')
						p.pos++
					}
					out = append(out, byte(v))
				} else {
					out = append(out, e)
				}
			}
		case '(':
			depth++
			out = append(out, '(')
		case ')':
			depth--
			if depth == 0 {
				return out, nil
			}
			out = append(out, ')')
		case '\r':
			if p.pos < len(p.data) && p.data[p.pos] == '\n' {
				p.pos++
			}
			out = append(out, '\n')
		default:
			out = append(out, c)
		}
	}
	return nil, errors.New("string literal não terminada")
}

func (p *parser) parseHexString() ([]byte, error) {
	p.pos++
	var digits []byte
	for p.pos < len(p.data) {
		c := p.data[p.pos]
		p.pos++
		if c == '>' {
			if len(digits)%2 == 1 {
				digits = append(digits, '0')
			}
			out, err := hex.DecodeString(string(digits))
			if err != nil {
				return nil, fmt.Errorf("string hexadecimal inválida: %w", err)
			}
			return out, nil
		}
		if isWhitespace(c) {
			continue
		}
		digits = append(digits, c)
	}
	return nil, errors.New("string hexadecimal não terminada")
}

func (p *parser) parseArray() (value, error) {
	p.pos++
	arr := []value{}
	for {
		p.skipWhitespace()
		if p.pos >= len(p.data) {
			return nullValue(), errors.New("array não terminado")
		}
		if p.data[p.pos] == ']' {
			p.pos++
			return value{kind: kindArray, arr: arr}, nil
		}
		v, err := p.parseValue()
		if err != nil {
			return nullValue(), err
		}
		arr = append(arr, v)
	}
}

func (p *parser) parseDict() (value, error) {
	p.pos += 2
	dict := map[string]value{}
	for {
		p.skipWhitespace()
		if p.pos >= len(p.data) {
			return nullValue(), errors.New("dicionário não terminado")
		}
		if p.data[p.pos] == '>' && p.pos+1 < len(p.data) && p.data[p.pos+1] == '>' {
			p.pos += 2
			return value{kind: kindDict, dict: dict}, nil
		}
		key, err := p.parseValue()
		if err != nil {
			return nullValue(), err
		}
		if key.kind != kindName {
			return nullValue(), fmt.Errorf("chave de dicionário inválida")
		}
		val, err := p.parseValue()
		if err != nil {
			return nullValue(), err
		}
		dict[key.name] = val
	}
}

func (p *parser) parseNumberOrRef() (value, error) {
	start := p.pos
	num, isInt, err := p.parseNumberToken()
	if err != nil {
		return nullValue(), err
	}
	if p.allowRefs && isInt && num >= 0 {
		afterFirst := p.pos
		saved := p.pos
		p.skipWhitespace()
		if p.pos > saved && p.pos < len(p.data) && p.data[p.pos] >= '0' && p.data[p.pos] <= '9' {
			gen, genIsInt, err2 := p.parseNumberToken()
			if err2 == nil && genIsInt && gen >= 0 && math.Trunc(num) == num && math.Trunc(gen) == gen {
				saved2 := p.pos
				p.skipWhitespace()
				if p.pos > saved2 && p.pos < len(p.data) && p.data[p.pos] == 'R' {
					next := p.pos + 1
					if next >= len(p.data) || isDelimiterOrWhitespace(p.data[next]) {
						p.pos = next
						return value{
							kind:   kindRef,
							refNum: int(num),
							refGen: int(gen),
						}, nil
					}
				}
			}
		}
		p.pos = afterFirst
	}
	_ = start
	return value{kind: kindNumber, num: num}, nil
}

func (p *parser) parseNumberToken() (float64, bool, error) {
	start := p.pos
	for p.pos < len(p.data) {
		c := p.data[p.pos]
		if (c >= '0' && c <= '9') || c == '+' || c == '-' || c == '.' || c == 'e' || c == 'E' {
			p.pos++
			continue
		}
		break
	}
	tok := string(p.data[start:p.pos])
	if tok == "" || tok == "+" || tok == "-" || tok == "." {
		return 0, false, fmt.Errorf("número inválido %q", tok)
	}
	num, err := strconv.ParseFloat(tok, 64)
	if err != nil {
		return 0, false, fmt.Errorf("número inválido %q: %w", tok, err)
	}
	isInt := !strings.ContainsAny(tok, ".eE")
	return num, isInt, nil
}

func (p *parser) parseKeywordValue() (value, error) {
	start := p.pos
	for p.pos < len(p.data) && !isDelimiterOrWhitespace(p.data[p.pos]) {
		p.pos++
	}
	tok := string(p.data[start:p.pos])
	switch tok {
	case "true":
		return value{kind: kindBool, b: true}, nil
	case "false":
		return value{kind: kindBool, b: false}, nil
	case "null":
		return nullValue(), nil
	default:
		return nullValue(), fmt.Errorf("token inesperado %q", tok)
	}
}
