package pdf

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

var errEndOfContent = errors.New("fim do stream de conteúdo")

type matrix struct {
	a, b, c, d, e, f float64
}

func identityMatrix() matrix {
	return matrix{a: 1, d: 1}
}

func translationMatrix(tx, ty float64) matrix {
	return matrix{a: 1, d: 1, e: tx, f: ty}
}

func (m matrix) apply(x, y float64) (float64, float64) {
	return m.a*x + m.c*y + m.e, m.b*x + m.d*y + m.f
}

// mul devolve a composição m∘n: aplica n e depois m.
func (m matrix) mul(n matrix) matrix {
	return matrix{
		a: m.a*n.a + m.c*n.b,
		b: m.b*n.a + m.d*n.b,
		c: m.a*n.c + m.c*n.d,
		d: m.b*n.c + m.d*n.d,
		e: m.a*n.e + m.c*n.f + m.e,
		f: m.b*n.e + m.d*n.f + m.f,
	}
}

type graphicsState struct {
	ctm         matrix
	fillColor   Color
	strokeColor Color
	lineWidth   float64
	fontName    string
	fontSize    float64
	charSpacing float64
	wordSpacing float64
	hScale      float64
	leading     float64
	rise        float64
	tm          matrix
	tlm         matrix
}

func defaultGraphicsState() graphicsState {
	return graphicsState{
		ctm:         identityMatrix(),
		fillColor:   Color{},
		strokeColor: Color{},
		lineWidth:   1,
		hScale:      100,
		tm:          identityMatrix(),
		tlm:         identityMatrix(),
	}
}

type point struct{ x, y float64 }

type segment struct {
	x1, y1, x2, y2 float64
}

type pathRect struct {
	x, y, w, h float64
	corners    [4]point
}

type pathState struct {
	segments   []segment
	rects      []pathRect
	current    point
	start      point
	hasCurrent bool
}

func (ps *pathState) reset() {
	ps.segments = nil
	ps.rects = nil
	ps.hasCurrent = false
}

type resources struct {
	fonts    map[string]*fontInfo
	xobjects map[string]value
}

func (s *store) buildResources(v value) *resources {
	d := s.dictOf(v)
	res := &resources{
		fonts:    map[string]*fontInfo{},
		xobjects: map[string]value{},
	}
	if d == nil {
		return res
	}
	for name, fv := range s.dictOf(d["Font"]) {
		res.fonts[name] = s.buildFont(fv)
	}
	for name, xv := range s.dictOf(d["XObject"]) {
		xv = s.deref(xv)
		if xv.kind == kindStream {
			res.xobjects[name] = xv
		}
	}
	return res
}

type pageInterpreter struct {
	store     *store
	page      *Page
	resources *resources
	depth     int
}

type contentToken struct {
	isOp bool
	op   string
	val  value
}

func (p *parser) nextContentToken() (contentToken, error) {
	p.skipWhitespace()
	if p.pos >= len(p.data) {
		return contentToken{}, errEndOfContent
	}
	c := p.data[p.pos]
	switch {
	case c == '/' || c == '(' || c == '[' || (c == '<' && p.pos+1 < len(p.data) && p.data[p.pos+1] != '<') ||
		c == '+' || c == '-' || c == '.' || (c >= '0' && c <= '9'):
		v, err := p.parseValue()
		if err != nil {
			return contentToken{}, err
		}
		return contentToken{val: v}, nil
	case c == '<' && p.pos+1 < len(p.data) && p.data[p.pos+1] == '<':
		v, err := p.parseValue()
		if err != nil {
			return contentToken{}, err
		}
		return contentToken{val: v}, nil
	default:
		start := p.pos
		for p.pos < len(p.data) && !isDelimiterOrWhitespace(p.data[p.pos]) {
			p.pos++
		}
		if p.pos == start {
			p.pos++
			return p.nextContentToken()
		}
		word := string(p.data[start:p.pos])
		return contentToken{isOp: true, op: word}, nil
	}
}

func (in *pageInterpreter) run(content []byte, gs graphicsState) error {
	if in.depth > 12 {
		return errors.New("recursão excessiva em formulários PDF")
	}
	p := &parser{data: content, allowRefs: false}
	var operands []value
	var path pathState
	var stateStack []graphicsState
	state := gs

	num := func(v value) (float64, bool) {
		if v.kind == kindNumber {
			return v.num, true
		}
		return 0, false
	}
	lastNums := func(n int) ([]float64, bool) {
		if len(operands) < n {
			return nil, false
		}
		out := make([]float64, n)
		for i := 0; i < n; i++ {
			x, ok := num(operands[len(operands)-n+i])
			if !ok {
				return nil, false
			}
			out[i] = x
		}
		return out, true
	}

	for {
		tok, err := p.nextContentToken()
		if err != nil {
			if errors.Is(err, errEndOfContent) {
				break
			}
			return err
		}
		if !tok.isOp {
			operands = append(operands, tok.val)
			continue
		}
		op := tok.op
		switch op {
		case "q":
			stateStack = append(stateStack, state)
		case "Q":
			if n := len(stateStack); n > 0 {
				state = stateStack[n-1]
				stateStack = stateStack[:n-1]
			}
		case "cm":
			if v, ok := lastNums(6); ok {
				state.ctm = state.ctm.mul(matrix{a: v[0], b: v[1], c: v[2], d: v[3], e: v[4], f: v[5]})
			}
		case "w":
			if v, ok := num(lastOperand(operands)); ok {
				state.lineWidth = v
			}
		case "g":
			if v, ok := num(lastOperand(operands)); ok {
				state.fillColor = Gray(v)
			}
		case "G":
			if v, ok := num(lastOperand(operands)); ok {
				state.strokeColor = Gray(v)
			}
		case "rg":
			if v, ok := lastNums(3); ok {
				state.fillColor = Color{R: v[0], G: v[1], B: v[2]}
			}
		case "RG":
			if v, ok := lastNums(3); ok {
				state.strokeColor = Color{R: v[0], G: v[1], B: v[2]}
			}
		case "k":
			if v, ok := lastNums(4); ok {
				state.fillColor = cmykToRGB(v[0], v[1], v[2], v[3])
			}
		case "K":
			if v, ok := lastNums(4); ok {
				state.strokeColor = cmykToRGB(v[0], v[1], v[2], v[3])
			}
		case "sc", "scn":
			if len(operands) > 0 && operands[len(operands)-1].kind != kindName {
				if c, ok := colorFromOperands(operands); ok {
					state.fillColor = c
				}
			}
		case "SC", "SCN":
			if len(operands) > 0 && operands[len(operands)-1].kind != kindName {
				if c, ok := colorFromOperands(operands); ok {
					state.strokeColor = c
				}
			}
		case "BT":
			state.tm = identityMatrix()
			state.tlm = identityMatrix()
		case "ET":
		case "Tf":
			if len(operands) >= 2 && operands[len(operands)-2].kind == kindName {
				state.fontName = operands[len(operands)-2].name
				if v, ok := num(operands[len(operands)-1]); ok {
					state.fontSize = v
				}
			}
		case "Tc":
			if v, ok := num(lastOperand(operands)); ok {
				state.charSpacing = v
			}
		case "Tw":
			if v, ok := num(lastOperand(operands)); ok {
				state.wordSpacing = v
			}
		case "Tz":
			if v, ok := num(lastOperand(operands)); ok {
				state.hScale = v
			}
		case "TL":
			if v, ok := num(lastOperand(operands)); ok {
				state.leading = v
			}
		case "Ts":
			if v, ok := num(lastOperand(operands)); ok {
				state.rise = v
			}
		case "Td":
			if v, ok := lastNums(2); ok {
				state.tlm = state.tlm.mul(translationMatrix(v[0], v[1]))
				state.tm = state.tlm
			}
		case "TD":
			if v, ok := lastNums(2); ok {
				state.leading = -v[1]
				state.tlm = state.tlm.mul(translationMatrix(v[0], v[1]))
				state.tm = state.tlm
			}
		case "Tm":
			if v, ok := lastNums(6); ok {
				m := matrix{a: v[0], b: v[1], c: v[2], d: v[3], e: v[4], f: v[5]}
				state.tm = m
				state.tlm = m
			}
		case "T*":
			state.tlm = state.tlm.mul(translationMatrix(0, -state.leading))
			state.tm = state.tlm
		case "Tj":
			if len(operands) > 0 {
				if s, ok := stringOperand(operands[len(operands)-1]); ok {
					in.showText(&state, s)
				}
			}
		case "TJ":
			if len(operands) > 0 {
				if arr := operands[len(operands)-1]; arr.kind == kindArray {
					in.showTJ(&state, arr.arr)
				}
			}
		case "'":
			state.tlm = state.tlm.mul(translationMatrix(0, -state.leading))
			state.tm = state.tlm
			if len(operands) > 0 {
				if s, ok := stringOperand(operands[len(operands)-1]); ok {
					in.showText(&state, s)
				}
			}
		case `"`:
			if len(operands) >= 3 {
				if aw, ok := num(operands[len(operands)-3]); ok {
					state.wordSpacing = aw
				}
				if ac, ok := num(operands[len(operands)-2]); ok {
					state.charSpacing = ac
				}
				state.tlm = state.tlm.mul(translationMatrix(0, -state.leading))
				state.tm = state.tlm
				if s, ok := stringOperand(operands[len(operands)-1]); ok {
					in.showText(&state, s)
				}
			}
		case "m", "l", "c", "v", "y", "re", "h":
			in.applyPathOp(&path, op, operands, state.ctm, lastNums)
		case "S", "s", "f", "F", "f*", "B", "B*", "b", "b*":
			in.paintPath(&path, op, state)
			path.reset()
		case "n":
			path.reset()
		case "Do":
			if len(operands) > 0 && operands[len(operands)-1].kind == kindName {
				if err := in.doXObject(operands[len(operands)-1].name, state); err != nil {
					return err
				}
			}
		case "BI":
			p.skipWhitespace()
			idx := indexEI(p.data[p.pos:])
			if idx >= 0 {
				p.pos += idx + 2
			} else {
				p.pos = len(p.data)
			}
		default:
			// Operadores não relevantes (BMC, BDC, EMC, J, j, M, cs, CS, etc.).
		}
		operands = operands[:0]
	}
	return nil
}

func lastOperand(operands []value) value {
	if len(operands) == 0 {
		return nullValue()
	}
	return operands[len(operands)-1]
}

func stringOperand(v value) ([]byte, bool) {
	if v.kind == kindString {
		return v.str, true
	}
	if v.kind == kindName {
		return []byte(v.name), true
	}
	return nil, false
}

func colorFromOperands(operands []value) (Color, bool) {
	var nums []float64
	for _, v := range operands {
		if v.kind == kindNumber {
			nums = append(nums, v.num)
		}
	}
	switch len(nums) {
	case 1:
		return Gray(nums[0]), true
	case 3:
		return Color{R: nums[0], G: nums[1], B: nums[2]}, true
	case 4:
		return cmykToRGB(nums[0], nums[1], nums[2], nums[3]), true
	}
	return Color{}, false
}

func cmykToRGB(c, m, y, k float64) Color {
	return Color{
		R: (1 - c) * (1 - k),
		G: (1 - m) * (1 - k),
		B: (1 - y) * (1 - k),
	}
}

func (in *pageInterpreter) showTJ(state *graphicsState, arr []value) {
	m := state.ctm.mul(state.tm)
	startX, startY := m.apply(0, state.rise)
	var sb strings.Builder
	for _, item := range arr {
		switch item.kind {
		case kindString:
			text, advance := in.decodeAndAdvance(state, item.str)
			sb.WriteString(text)
			state.tm = state.tm.mul(translationMatrix(advance, 0))
		case kindNumber:
			adj := -item.num / 1000 * state.fontSize * state.hScale / 100
			state.tm = state.tm.mul(translationMatrix(adj, 0))
		}
	}
	if sb.Len() > 0 {
		in.addTextRun(state, sb.String(), startX, startY)
	}
}

func (in *pageInterpreter) showText(state *graphicsState, chunk []byte) {
	m := state.ctm.mul(state.tm)
	startX, startY := m.apply(0, state.rise)
	text, advance := in.decodeAndAdvance(state, chunk)
	state.tm = state.tm.mul(translationMatrix(advance, 0))
	if text != "" {
		in.addTextRun(state, text, startX, startY)
	}
}

func (in *pageInterpreter) decodeAndAdvance(state *graphicsState, chunk []byte) (string, float64) {
	fi := in.font(state.fontName)
	if fi == nil {
		adv := float64(len(chunk)) * 0.5 * state.fontSize * state.hScale / 100
		return string(chunk), adv
	}
	glyphs, text := fi.decode(chunk)
	adv := 0.0
	for _, g := range glyphs {
		adv += fi.width(g.code)*state.fontSize + state.charSpacing
		if g.code == 32 {
			adv += state.wordSpacing
		}
	}
	return text, adv * state.hScale / 100
}

func (in *pageInterpreter) addTextRun(state *graphicsState, text string, x, y float64) {
	in.page.TextRuns = append(in.page.TextRuns, TextRun{
		Text:        text,
		Font:        in.fontName(state.fontName),
		NotEmbedded: in.fontNotEmbedded(state.fontName),
		Size:        in.effectiveFontSize(state),
		Color:       state.fillColor,
		X:           x,
		Y:           y,
	})
}

func (in *pageInterpreter) font(name string) *fontInfo {
	if in.resources == nil {
		return nil
	}
	return in.resources.fonts[name]
}

func (in *pageInterpreter) fontNotEmbedded(name string) bool {
	if fi := in.font(name); fi != nil {
		return fi.notEmbedded
	}
	return false
}

func (in *pageInterpreter) fontName(name string) string {
	if fi := in.font(name); fi != nil && fi.baseFont != "" {
		return fi.baseFont
	}
	return name
}

func (in *pageInterpreter) effectiveFontSize(state *graphicsState) float64 {
	m := state.ctm.mul(state.tm)
	return state.fontSize * math.Hypot(m.b, m.d)
}

func (in *pageInterpreter) applyPathOp(path *pathState, op string, operands []value, ctm matrix, lastNums func(int) ([]float64, bool)) {
	switch op {
	case "m":
		if v, ok := lastNums(2); ok {
			x, y := ctm.apply(v[0], v[1])
			path.current = point{x, y}
			path.start = path.current
			path.hasCurrent = true
		}
	case "l":
		if v, ok := lastNums(2); ok {
			x, y := ctm.apply(v[0], v[1])
			if path.hasCurrent {
				path.segments = append(path.segments, segment{path.current.x, path.current.y, x, y})
			} else {
				path.start = point{x, y}
			}
			path.current = point{x, y}
			path.hasCurrent = true
		}
	case "c":
		if v, ok := lastNums(6); ok {
			x, y := ctm.apply(v[4], v[5])
			path.current = point{x, y}
			path.hasCurrent = true
		}
	case "v", "y":
		if v, ok := lastNums(4); ok {
			x, y := ctm.apply(v[2], v[3])
			path.current = point{x, y}
			path.hasCurrent = true
		}
	case "h":
		if path.hasCurrent {
			path.segments = append(path.segments, segment{path.current.x, path.current.y, path.start.x, path.start.y})
			path.current = path.start
		}
	case "re":
		if v, ok := lastNums(4); ok {
			x, y, w, h := v[0], v[1], v[2], v[3]
			cornersUser := [4]point{
				{x, y}, {x + w, y}, {x + w, y + h}, {x, y + h},
			}
			var corners [4]point
			minX, minY := math.Inf(1), math.Inf(1)
			maxX, maxY := math.Inf(-1), math.Inf(-1)
			for i, c := range cornersUser {
				cx, cy := ctm.apply(c.x, c.y)
				corners[i] = point{cx, cy}
				if cx < minX {
					minX = cx
				}
				if cx > maxX {
					maxX = cx
				}
				if cy < minY {
					minY = cy
				}
				if cy > maxY {
					maxY = cy
				}
			}
			path.rects = append(path.rects, pathRect{x: minX, y: minY, w: maxX - minX, h: maxY - minY, corners: corners})
			path.current = point{corners[0].x, corners[0].y}
			path.start = path.current
			path.hasCurrent = true
		}
	}
}

func (in *pageInterpreter) paintPath(path *pathState, op string, state graphicsState) {
	fill := op == "f" || op == "F" || op == "f*" || op == "B" || op == "B*" || op == "b" || op == "b*"
	stroke := op == "S" || op == "s" || op == "B" || op == "B*" || op == "b" || op == "b*"
	if op == "s" || op == "b" || op == "b*" {
		if path.hasCurrent {
			path.segments = append(path.segments, segment{path.current.x, path.current.y, path.start.x, path.start.y})
		}
	}
	if fill {
		for _, r := range path.rects {
			in.page.Rects = append(in.page.Rects, Rect{
				X:      r.x,
				Y:      r.y,
				Width:  r.w,
				Height: r.h,
				Color:  state.fillColor,
			})
		}
	}
	if stroke {
		width := state.lineWidth
		if det := math.Abs(state.ctm.a*state.ctm.d - state.ctm.b*state.ctm.c); det > 0 {
			width *= math.Sqrt(det)
		}
		for _, seg := range path.segments {
			in.page.Lines = append(in.page.Lines, Line{
				X1: seg.x1, Y1: seg.y1, X2: seg.x2, Y2: seg.y2,
				Width: width,
				Color: state.strokeColor,
			})
		}
		for _, r := range path.rects {
			for i := 0; i < 4; i++ {
				a := r.corners[i]
				b := r.corners[(i+1)%4]
				in.page.Lines = append(in.page.Lines, Line{
					X1: a.x, Y1: a.y, X2: b.x, Y2: b.y,
					Width: width,
					Color: state.strokeColor,
				})
			}
		}
	}
}

func (in *pageInterpreter) doXObject(name string, state graphicsState) error {
	if in.resources == nil {
		return nil
	}
	xv, ok := in.resources.xobjects[name]
	if !ok {
		return nil
	}
	s := in.store
	subtype := s.name(xv.dict["Subtype"])
	switch subtype {
	case "Image":
		corners := [4]point{{0, 0}, {1, 0}, {1, 1}, {0, 1}}
		minX, minY := math.Inf(1), math.Inf(1)
		maxX, maxY := math.Inf(-1), math.Inf(-1)
		for _, c := range corners {
			cx, cy := state.ctm.apply(c.x, c.y)
			if cx < minX {
				minX = cx
			}
			if cx > maxX {
				maxX = cx
			}
			if cy < minY {
				minY = cy
			}
			if cy > maxY {
				maxY = cy
			}
		}
		filter := ""
		if f := s.streamFilters(xv.dict["Filter"]); len(f) > 0 {
			filter = strings.Join(f, "/")
		}
		var decoded []byte
		if d, err := s.decodeStream(xv); err == nil {
			decoded = d
		}
		colorSpace, baseColorSpace, palette := s.imageColorSpace(xv.dict["ColorSpace"])
		bits := int(s.number(xv.dict["BitsPerComponent"]))
		if bits <= 0 {
			bits = 8
		}
		imageMask := false
		if mv := s.deref(xv.dict["ImageMask"]); mv.kind == kindBool {
			imageMask = mv.b
		}
		var decode []float64
		if dv := s.deref(xv.dict["Decode"]); dv.kind == kindArray {
			for _, item := range dv.arr {
				item = s.deref(item)
				if item.kind == kindNumber {
					decode = append(decode, item.num)
				}
			}
		}
		in.page.Images = append(in.page.Images, Image{
			Name:             name,
			X:                minX,
			Y:                minY,
			Width:            maxX - minX,
			Height:           maxY - minY,
			PixelWidth:       int(s.number(xv.dict["Width"])),
			PixelHeight:      int(s.number(xv.dict["Height"])),
			Filter:           filter,
			ColorSpace:       colorSpace,
			BaseColorSpace:   baseColorSpace,
			Palette:          palette,
			BitsPerComponent: bits,
			ImageMask:        imageMask,
			Decode:           decode,
			Data:             xv.stream,
			Decoded:          decoded,
		})
	case "Form":
		data, err := s.decodeStream(xv)
		if err != nil {
			return fmt.Errorf("formulário %s: %w", name, err)
		}
		formState := state
		if mv, ok := xv.dict["Matrix"]; ok {
			mv = s.deref(mv)
			if mv.kind == kindArray && len(mv.arr) == 6 {
				vals := make([]float64, 6)
				okNums := true
				for i := 0; i < 6; i++ {
					v := s.deref(mv.arr[i])
					if v.kind != kindNumber {
						okNums = false
						break
					}
					vals[i] = v.num
				}
				if okNums {
					m := matrix{a: vals[0], b: vals[1], c: vals[2], d: vals[3], e: vals[4], f: vals[5]}
					formState.ctm = state.ctm.mul(m)
				}
			}
		}
		res := in.resources
		if rv, exists := xv.dict["Resources"]; exists {
			res = s.buildResources(rv)
		}
		child := &pageInterpreter{
			store:     s,
			page:      in.page,
			resources: res,
			depth:     in.depth + 1,
		}
		if err := child.run(data, formState); err != nil {
			return err
		}
	}
	return nil
}

func indexEI(data []byte) int {
	for i := 0; i+1 < len(data); i++ {
		if data[i] == 'E' && data[i+1] == 'I' {
			if (i == 0 || isWhitespace(data[i-1])) && (i+2 >= len(data) || isWhitespace(data[i+2])) {
				return i
			}
		}
	}
	return -1
}
