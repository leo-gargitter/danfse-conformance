package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
)

type store struct {
	objects map[int]value
}

func parseDocument(data []byte) (*Document, error) {
	if !bytes.Contains(data[:min(len(data), 1024)], []byte("%PDF-")) {
		return nil, errors.New("arquivo não parece ser um PDF válido")
	}
	s := &store{objects: map[int]value{}}
	if err := s.scanObjects(data); err != nil {
		return nil, err
	}
	if err := s.expandObjectStreams(); err != nil {
		return nil, err
	}
	pages, err := s.readPages()
	if err != nil {
		return nil, err
	}
	if len(pages) == 0 {
		return nil, errors.New("PDF sem páginas")
	}
	return &Document{Pages: pages}, nil
}

func bufferHasPrefixAt(data []byte, at int, prefix string) bool {
	if at < 0 || at+len(prefix) > len(data) {
		return false
	}
	return string(data[at:at+len(prefix)]) == prefix
}

func (s *store) scanObjects(data []byte) error {
	search := 0
	for search < len(data) {
		idx := bytes.Index(data[search:], []byte("obj"))
		if idx < 0 {
			break
		}
		at := search + idx
		if at > 0 && !isDelimiterOrWhitespace(data[at-1]) {
			search = at + 3
			continue
		}
		if at+3 < len(data) && !isDelimiterOrWhitespace(data[at+3]) {
			search = at + 3
			continue
		}
		num, gen, ok := parseObjectHeader(data, at)
		if !ok {
			search = at + 3
			continue
		}
		p := &parser{data: data, pos: at + 3, allowRefs: true}
		p.skipWhitespace()
		v, err := p.parseValue()
		if err != nil {
			search = at + 3
			continue
		}
		p.skipWhitespace()
		if v.kind == kindDict && bufferHasPrefixAt(data, p.pos, "stream") {
			after := p.pos + len("stream")
			if after < len(data) && data[after] == '\r' {
				after++
				if after < len(data) && data[after] == '\n' {
					after++
				}
			} else if after < len(data) && data[after] == '\n' {
				after++
			}
			length := -1
			if lv, exists := v.dict["Length"]; exists && lv.kind == kindNumber {
				length = int(lv.num)
			}
			var raw []byte
			var nextPos int
			if length >= 0 && after+length <= len(data) {
				raw = data[after : after+length]
				nextPos = after + length
				if es := bytes.Index(data[nextPos:], []byte("endstream")); es >= 0 {
					nextPos += es + len("endstream")
				}
			} else {
				es := bytes.Index(data[after:], []byte("endstream"))
				if es < 0 {
					search = at + 3
					continue
				}
				end := after + es
				raw = data[after:end]
				if len(raw) > 0 && raw[len(raw)-1] == '\n' {
					raw = raw[:len(raw)-1]
					if len(raw) > 0 && raw[len(raw)-1] == '\r' {
						raw = raw[:len(raw)-1]
					}
				} else if len(raw) > 0 && raw[len(raw)-1] == '\r' {
					raw = raw[:len(raw)-1]
				}
				nextPos = after + es + len("endstream")
			}
			if eo := bytes.Index(data[nextPos:], []byte("endobj")); eo >= 0 && eo < 4096 {
				nextPos += eo + len("endobj")
			}
			v = value{kind: kindStream, dict: v.dict, stream: raw}
			search = nextPos
		} else {
			search = p.pos
		}
		if _, exists := s.objects[num]; !exists {
			s.objects[num] = v
		}
		_ = gen
	}
	if len(s.objects) == 0 {
		return errors.New("nenhum objeto encontrado no PDF")
	}
	return nil
}

func parseObjectHeader(data []byte, at int) (int, int, bool) {
	i := at - 1
	for i >= 0 && isWhitespace(data[i]) {
		i--
	}
	genEnd := i + 1
	j := i
	for j >= 0 && data[j] >= '0' && data[j] <= '9' {
		j--
	}
	if j == i {
		return 0, 0, false
	}
	gen, err := strconv.Atoi(string(data[j+1 : genEnd]))
	if err != nil {
		return 0, 0, false
	}
	i = j
	for i >= 0 && isWhitespace(data[i]) {
		i--
	}
	numEnd := i + 1
	j = i
	for j >= 0 && data[j] >= '0' && data[j] <= '9' {
		j--
	}
	if j == numEnd-1 {
		return 0, 0, false
	}
	if j >= 0 && !isDelimiterOrWhitespace(data[j]) {
		return 0, 0, false
	}
	num, err := strconv.Atoi(string(data[j+1 : numEnd]))
	if err != nil {
		return 0, 0, false
	}
	return num, gen, true
}

func (s *store) expandObjectStreams() error {
	toAdd := map[int]value{}
	for _, v := range s.objects {
		if v.kind != kindStream {
			continue
		}
		if s.name(v.dict["Type"]) != "ObjStm" {
			continue
		}
		decoded, err := s.decodeStream(v)
		if err != nil {
			return fmt.Errorf("lendo object stream: %w", err)
		}
		n := int(s.number(v.dict["N"]))
		first := int(s.number(v.dict["First"]))
		if n <= 0 || first < 0 || first > len(decoded) {
			continue
		}
		header := &parser{data: decoded[:first], allowRefs: false}
		type pair struct{ num, off int }
		pairs := make([]pair, 0, n)
		for i := 0; i < n; i++ {
			nv, err := header.parseValue()
			if err != nil || nv.kind != kindNumber {
				break
			}
			ov, err := header.parseValue()
			if err != nil || ov.kind != kindNumber {
				break
			}
			pairs = append(pairs, pair{int(nv.num), int(ov.num)})
		}
		for i, pr := range pairs {
			start := first + pr.off
			if start < 0 || start > len(decoded) {
				continue
			}
			end := len(decoded)
			if i+1 < len(pairs) {
				next := first + pairs[i+1].off
				if next >= start && next <= len(decoded) {
					end = next
				}
			}
			objParser := &parser{data: decoded[start:end], allowRefs: true}
			pv, err := objParser.parseValue()
			if err != nil {
				continue
			}
			if _, exists := s.objects[pr.num]; !exists {
				toAdd[pr.num] = pv
			}
		}
	}
	for num, v := range toAdd {
		s.objects[num] = v
	}
	return nil
}

func (s *store) deref(v value) value {
	for i := 0; i < 64 && v.kind == kindRef; i++ {
		obj, ok := s.objects[v.refNum]
		if !ok {
			return nullValue()
		}
		v = obj
	}
	if v.kind == kindRef {
		return nullValue()
	}
	return v
}

func (s *store) name(v value) string {
	v = s.deref(v)
	if v.kind == kindName {
		return v.name
	}
	return ""
}

func (s *store) number(v value) float64 {
	v = s.deref(v)
	if v.kind == kindNumber {
		return v.num
	}
	return 0
}

func (s *store) array(v value) []value {
	v = s.deref(v)
	if v.kind == kindArray {
		return v.arr
	}
	return nil
}

func (s *store) dictOf(v value) map[string]value {
	v = s.deref(v)
	if v.kind == kindDict || v.kind == kindStream {
		return v.dict
	}
	return nil
}

func (s *store) stringOf(v value) string {
	v = s.deref(v)
	if v.kind == kindName {
		return v.name
	}
	if v.kind == kindString {
		return string(v.str)
	}
	return ""
}

func parseMediaBox(v value) (MediaBox, bool) {
	if v.kind != kindArray || len(v.arr) != 4 {
		return MediaBox{}, false
	}
	var nums [4]float64
	for i := 0; i < 4; i++ {
		if v.arr[i].kind != kindNumber {
			return MediaBox{}, false
		}
		nums[i] = v.arr[i].num
	}
	x0, y0, x1, y1 := nums[0], nums[1], nums[2], nums[3]
	if x0 > x1 {
		x0, x1 = x1, x0
	}
	if y0 > y1 {
		y0, y1 = y1, y0
	}
	return MediaBox{X0: x0, Y0: y0, X1: x1, Y1: y1}, true
}

type inheritedAttrs struct {
	mediaBox     MediaBox
	hasMediaBox  bool
	rotate       int
	hasRotate    bool
	resources    value
	hasResources bool
}

type pageSpec struct {
	dict  map[string]value
	attrs inheritedAttrs
}

func (s *store) resolveMediaBox(v value) (MediaBox, bool) {
	v = s.deref(v)
	if v.kind != kindArray {
		return MediaBox{}, false
	}
	resolved := value{kind: kindArray, arr: make([]value, len(v.arr))}
	for i := range v.arr {
		resolved.arr[i] = s.deref(v.arr[i])
	}
	return parseMediaBox(resolved)
}

func (s *store) readPages() ([]Page, error) {
	var root value
	for _, v := range s.objects {
		if v.kind == kindStream || v.kind != kindDict {
			if theDict := s.dictOf(v); theDict != nil && s.name(theDict["Type"]) == "Catalog" {
				root = v
				break
			}
			continue
		}
		if s.name(v.dict["Type"]) == "Catalog" {
			root = v
			break
		}
	}
	var pagesRef value
	if root.kind != kindNull {
		pagesRef = root.dict["Pages"]
	}
	if pagesRef.kind == kindNull {
		for num, v := range s.objects {
			d := s.dictOf(v)
			if d != nil && s.name(d["Type"]) == "Pages" {
				if _, hasParent := d["Parent"]; !hasParent {
					pagesRef = value{kind: kindRef, refNum: num}
					break
				}
			}
		}
	}
	if pagesRef.kind == kindNull {
		return nil, errors.New("PDF sem árvore de páginas")
	}

	var specs []pageSpec
	visited := map[int]bool{}
	var walk func(node value, inherited inheritedAttrs, depth int) error
	walk = func(node value, inherited inheritedAttrs, depth int) error {
		if depth > 64 {
			return errors.New("árvore de páginas excessivamente profunda")
		}
		if node.kind == kindRef {
			if visited[node.refNum] {
				return nil
			}
			visited[node.refNum] = true
		}
		resolved := s.deref(node)
		dict := s.dictOf(resolved)
		if dict == nil {
			return nil
		}
		attrs := inherited
		if mb, ok := s.resolveMediaBox(dict["MediaBox"]); ok {
			attrs.mediaBox = mb
			attrs.hasMediaBox = true
		}
		if rv, ok := dict["Rotate"]; ok {
			attrs.rotate = int(s.number(rv))
			attrs.hasRotate = true
		}
		if rv, ok := dict["Resources"]; ok {
			attrs.resources = rv
			attrs.hasResources = true
		}
		typ := s.name(dict["Type"])
		if typ == "Pages" || (typ == "" && dict["Kids"].kind != kindNull) {
			for _, kid := range s.array(dict["Kids"]) {
				if err := walk(kid, attrs, depth+1); err != nil {
					return err
				}
			}
			return nil
		}
		if typ == "Page" || typ == "" || dict["Contents"].kind != kindNull {
			specs = append(specs, pageSpec{dict: dict, attrs: attrs})
		}
		return nil
	}
	if err := walk(pagesRef, inheritedAttrs{}, 0); err != nil {
		return nil, err
	}

	pages := make([]Page, 0, len(specs))
	for i, spec := range specs {
		page := Page{Number: i + 1}
		if spec.attrs.hasMediaBox {
			page.MediaBox = spec.attrs.mediaBox
		} else {
			page.MediaBox = MediaBox{X0: 0, Y0: 0, X1: 612, Y1: 792}
		}
		rotate := spec.attrs.rotate
		if !spec.attrs.hasRotate {
			rotate = int(s.number(spec.dict["Rotate"]))
		}
		rotate %= 360
		if rotate < 0 {
			rotate += 360
		}
		page.Rotate = rotate

		resDict := spec.dict["Resources"]
		if resDict.kind == kindNull {
			resDict = spec.attrs.resources
		}
		res := s.buildResources(resDict)

		var content bytes.Buffer
		contents := s.deref(spec.dict["Contents"])
		switch contents.kind {
		case kindStream:
			data, err := s.decodeStream(contents)
			if err != nil {
				return nil, fmt.Errorf("página %d: %w", i+1, err)
			}
			content.Write(data)
		case kindArray:
			for _, item := range contents.arr {
				st := s.deref(item)
				if st.kind != kindStream {
					continue
				}
				data, err := s.decodeStream(st)
				if err != nil {
					return nil, fmt.Errorf("página %d: %w", i+1, err)
				}
				content.Write(data)
				content.WriteByte('\n')
			}
		}

		interp := &pageInterpreter{
			store:     s,
			page:      &page,
			resources: res,
		}
		if err := interp.run(content.Bytes(), defaultGraphicsState()); err != nil {
			return nil, fmt.Errorf("página %d: %w", i+1, err)
		}
		pages = append(pages, page)
	}
	return pages, nil
}

func normalizeRotation(r int) int {
	r %= 360
	if r < 0 {
		r += 360
	}
	return r
}
