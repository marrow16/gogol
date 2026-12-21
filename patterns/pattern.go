package patterns

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"io"
	"slices"

	"github.com/marrow16/gogol/logic"
)

type Pattern struct {
	Name          string
	Width         int
	Height        int
	Cells         []bool // flat slice of cells - rows x cols
	Comments      []string
	Origination   string
	Position      []int
	RelPosition   []int
	Rule          *logic.Rule
	Filename      string
	CellsEncoding CellsEncoding // used for json marshalling
}

func (p Pattern) String() string {
	if len(p.Name) > 0 {
		return p.Name
	}
	return p.Filename
}

func (p Pattern) Rle() string {
	var buf bytes.Buffer
	_ = PatternRleEncode(p, &buf)
	return buf.String()
}

func (p Pattern) Trimmed() Pattern {
	if p.Width <= 0 || p.Height <= 0 || len(p.Cells) != p.Width*p.Height {
		return Pattern{}
	}
	minRow, minCol := p.Height, p.Width
	maxRow, maxCol := -1, -1
	for row := 0; row < p.Height; row++ {
		for col := 0; col < p.Width; col++ {
			if !p.Cells[row*p.Width+col] {
				continue
			}
			if row < minRow {
				minRow = row
			}
			if row > maxRow {
				maxRow = row
			}
			if col < minCol {
				minCol = col
			}
			if col > maxCol {
				maxCol = col
			}
		}
	}
	if maxRow == -1 || maxCol == -1 {
		// no live cells...
		return Pattern{
			Width:  1,
			Height: 1,
			Cells:  []bool{false},
		}
	}
	width := maxCol - minCol + 1
	height := maxRow - minRow + 1
	if width == p.Width && height == p.Height {
		p2 := p
		p2.Position = []int{0, 0}
		return p2
	}
	cells := make([]bool, width*height)
	for row := range height {
		src := (minRow+row)*p.Width + minCol
		dst := row * width
		copy(cells[dst:dst+width], p.Cells[src:src+width])
	}
	return Pattern{
		Width:    width,
		Height:   height,
		Cells:    cells,
		Position: []int{minCol, minRow},
		Rule:     p.Rule,
	}
}

func (p Pattern) Rotated(rotation Rotation) Pattern {
	if rotation >= 90 {
		rotation = rotation / 90
	}
	if rotation < 0 {
		rotation = -rotation
	}
	if rotation > Rotate270 {
		rotation = rotation % 4
	}
	switch rotation {
	case Rotate0:
		return p
	case Rotate90:
		cells := make([]bool, len(p.Cells))
		width, height := p.Height, p.Width
		for row := 0; row < p.Height; row++ {
			for col := 0; col < p.Width; col++ {
				newRow := col
				newCol := p.Height - 1 - row
				cells[newRow*width+newCol] =
					p.Cells[row*p.Width+col]
			}
		}
		return Pattern{
			Width:  width,
			Height: height,
			Cells:  cells,
			Rule:   p.Rule,
		}
	case Rotate180:
		cells := make([]bool, len(p.Cells))
		for i := range p.Cells {
			cells[len(p.Cells)-1-i] = p.Cells[i]
		}
		return Pattern{
			Width:  p.Width,
			Height: p.Height,
			Cells:  cells,
			Rule:   p.Rule,
		}
	case Rotate270:
		cells := make([]bool, len(p.Cells))
		width, height := p.Height, p.Width
		for row := 0; row < p.Height; row++ {
			for col := 0; col < p.Width; col++ {
				newRow := p.Width - 1 - col
				newCol := row
				cells[newRow*width+newCol] =
					p.Cells[row*p.Width+col]
			}
		}
		return Pattern{
			Width:  width,
			Height: height,
			Cells:  cells,
			Rule:   p.Rule,
		}
	default:
		return p
	}
}

// ReflectHorizontally returns a horizontally reflected version of the pattern
func (p Pattern) ReflectHorizontally() Pattern {
	cells := make([]bool, len(p.Cells))
	for row := 0; row < p.Height; row++ {
		for col := 0; col < p.Width; col++ {
			cells[row*p.Width+(p.Width-1-col)] = p.Cells[row*p.Width+col]
		}
	}
	return Pattern{
		Width:  p.Width,
		Height: p.Height,
		Cells:  cells,
		Rule:   p.Rule,
	}
}

// ReflectVertically returns a vertically reflected version of the pattern
func (p Pattern) ReflectVertically() Pattern {
	cells := make([]bool, len(p.Cells))
	for row := 0; row < p.Height; row++ {
		for col := 0; col < p.Width; col++ {
			cells[(p.Height-1-row)*p.Width+col] = p.Cells[row*p.Width+col]
		}
	}
	return Pattern{
		Width:  p.Width,
		Height: p.Height,
		Cells:  cells,
		Rule:   p.Rule,
	}
}

// Hash returns a SHA-256 hash for the pattern
// Note that the pattern is expected to have been trimmed
//
// The hash is SHA-256 sum of:
//   - 8-bytes for dimensions (width followed by height)
//   - packed alive cell bits
func (p Pattern) Hash() [32]byte {
	data := make([]byte, 8+(len(p.Cells)+7)/8)
	binary.LittleEndian.PutUint32(data[0:4], uint32(p.Width))
	binary.LittleEndian.PutUint32(data[4:8], uint32(p.Height))
	for i, alive := range p.Cells {
		if alive {
			data[8+i/8] |= 1 << (i % 8)
		}
	}
	return sha256.Sum256(data)
}

func (p Pattern) Clone() Pattern {
	return Pattern{
		Name:        p.Name,
		Width:       p.Width,
		Height:      p.Height,
		Cells:       slices.Clone(p.Cells),
		Comments:    slices.Clone(p.Comments),
		Origination: p.Origination,
		Position:    slices.Clone(p.Position),
		RelPosition: slices.Clone(p.RelPosition),
		Rule:        p.Rule,
	}
}

func (p Pattern) DrawPattern(other Pattern, row, col int) Pattern {
	if len(p.Cells) == 0 || len(other.Cells) == 0 {
		return p
	}
	result := p.Clone()
	for r := range other.Height {
		dstRow := row + r
		if dstRow < 0 || dstRow >= p.Height {
			continue
		}
		for c := range other.Width {
			dstCol := col + c
			if dstCol < 0 || dstCol >= p.Width {
				continue
			}
			result.Cells[dstRow*p.Width+dstCol] = other.Cells[r*other.Width+c]
		}
	}
	return result
}

func (p Pattern) DrawPatternInterlaced(other Pattern, row, col int) Pattern {
	if len(p.Cells) == 0 || len(other.Cells) == 0 {
		return p
	}
	result := p.Clone()
	for r := range other.Height {
		dstRow := row + r
		if dstRow < 0 || dstRow >= p.Height {
			continue
		}
		for c := range other.Width {
			dstCol := col + c
			if dstCol < 0 || dstCol >= p.Width {
				continue
			}
			if other.Cells[r*other.Width+c] {
				result.Cells[dstRow*p.Width+dstCol] = true
			}
		}
	}
	return result
}

// AllHashes returns all unique hashes under reflection and rotation
// for the pattern, up to a maximum of 8
//
// The pattern is expected to have been trimmed
func (p Pattern) AllHashes() [][32]byte {
	result := make([][32]byte, 0, 8)
	seen := make(map[[32]byte]struct{}, 8)
	add := func(p Pattern) {
		h := p.Hash()
		if _, ok := seen[h]; ok {
			return
		}
		seen[h] = struct{}{}
		result = append(result, h)
	}
	add(p)
	add(p.Rotated(Rotate90))
	add(p.Rotated(Rotate180))
	add(p.Rotated(Rotate270))
	reflected := p.ReflectHorizontally()
	add(reflected)
	add(reflected.Rotated(Rotate90))
	add(reflected.Rotated(Rotate180))
	add(reflected.Rotated(Rotate270))
	return result
}

func NewPattern(name string, width int, cells []bool) (Pattern, error) {
	if len(cells)%width != 0 {
		return Pattern{}, errors.New("pattern cells must be a multiple of width")
	}
	return Pattern{
		Name:   name,
		Width:  width,
		Height: len(cells) / width,
		Cells:  cells,
		Rule:   &logic.StandardRule,
	}, nil
}

func MustNewPattern(name string, width int, cells []bool) Pattern {
	if p, err := NewPattern(name, width, cells); err != nil {
		panic(err)
	} else {
		return p
	}
}

func NewPatternFromRle(r io.Reader) (Pattern, error) {
	return PatternRleDecoder(r)
}

func MustNewPatternFromRle(r io.Reader) Pattern {
	if p, err := NewPatternFromRle(r); err != nil {
		panic(err)
	} else {
		return p
	}
}

func NewPatternFromGrid(grid *logic.Grid) (result Pattern, err error) {
	if grid == nil {
		return Pattern{}, errors.New("grid must not be nil")
	}
	rule := grid.Rule()
	result = Pattern{
		Name:   "Grid",
		Width:  grid.Width(),
		Height: grid.Height(),
		Rule:   &rule,
		Cells:  make([]bool, grid.Width()*grid.Height()),
	}
	idx := 0
	for r := 0; r < grid.Height(); r++ {
		for c := 0; c < grid.Width(); c++ {
			result.Cells[idx] = grid.GetCell(r, c)
			idx++
		}
	}
	return result, nil
}

func NewPatternFromGridPortion(grid *logic.Grid, startRow, startCol, height, width int) Pattern {
	startRow = max(0, min(startRow, grid.Height()-1))
	startCol = max(0, min(startCol, grid.Width()-1))
	height = max(1, height)
	width = max(1, width)
	if startRow+height > grid.Height() {
		height = grid.Height() - startRow
	}
	if startCol+width > grid.Width() {
		width = grid.Width() - startCol
	}
	rule := grid.Rule()
	result := Pattern{
		Width:  width,
		Height: height,
		Rule:   &rule,
		Cells:  make([]bool, width*height),
	}
	idx := 0
	for r := 0; r < height; r++ {
		for c := 0; c < width; c++ {
			result.Cells[idx] = grid.GetCell(startRow+r, startCol+c)
			idx++
		}
	}
	return result
}

type Rotation int

const (
	Rotate0 Rotation = iota
	Rotate90
	Rotate180
	Rotate270
)

func (r Rotation) String() string {
	switch r {
	case Rotate90:
		return "90°"
	case Rotate180:
		return "180°"
	case Rotate270:
		return "270°"
	default:
		return "0°"
	}
}

func (p Pattern) Draw(grid *logic.Grid, row, col int, rot Rotation, flags ...bool) {
	interlaced := len(flags) > 0 && flags[0]
	p.DrawTo(rot, func(y, x int, alive bool) {
		if !interlaced || (interlaced && alive) {
			grid.SetCell(row+y, col+x, alive)
		}
	})
}

func (p Pattern) DrawTo(rot Rotation, fn func(row, col int, alive bool)) {
	if fn == nil {
		return
	}
	for y := 0; y < p.Height; y++ {
		for x := 0; x < p.Width; x++ {
			alive := p.Cells[y*p.Width+x]
			var row, col int
			switch rot {
			case Rotate90:
				row, col = x, p.Height-1-y
			case Rotate180:
				row, col = p.Height-1-y, p.Width-1-x
			case Rotate270:
				row, col = p.Width-1-x, y
			default:
				row, col = y, x
			}
			fn(row, col, alive)
		}
	}
}

func (p Pattern) ShiftedUp() Pattern {
	result := Pattern{
		Width:  p.Width,
		Height: p.Height,
		Rule:   p.Rule,
		Cells:  slices.Clone(p.Cells),
	}
	if p.Width <= 0 || p.Height <= 1 || len(p.Cells) != p.Width*p.Height {
		return result
	}
	width := result.Width
	firstRow := append([]bool(nil), result.Cells[:width]...)
	copy(result.Cells, result.Cells[width:])
	copy(result.Cells[len(result.Cells)-width:], firstRow)
	return result
}

func (p Pattern) ShiftedDown() Pattern {
	result := Pattern{
		Width:  p.Width,
		Height: p.Height,
		Rule:   p.Rule,
		Cells:  slices.Clone(p.Cells),
	}
	if p.Width <= 0 || p.Height <= 1 || len(p.Cells) != p.Width*p.Height {
		return result
	}
	width := result.Width
	lastRowStart := len(result.Cells) - width
	lastRow := append([]bool(nil), result.Cells[lastRowStart:]...)
	copy(result.Cells[width:], result.Cells[:lastRowStart])
	copy(result.Cells[:width], lastRow)
	return result
}

func (p Pattern) ShiftedLeft() Pattern {
	result := Pattern{
		Width:  p.Width,
		Height: p.Height,
		Rule:   p.Rule,
		Cells:  slices.Clone(p.Cells),
	}
	if p.Width <= 1 || p.Height <= 0 || len(p.Cells) != p.Width*p.Height {
		return result
	}
	for row := 0; row < result.Height; row++ {
		start := row * result.Width
		end := start + result.Width
		first := result.Cells[start]
		copy(result.Cells[start:end-1], result.Cells[start+1:end])
		result.Cells[end-1] = first
	}
	return result
}

func (p Pattern) ShiftedRight() Pattern {
	result := Pattern{
		Width:  p.Width,
		Height: p.Height,
		Rule:   p.Rule,
		Cells:  slices.Clone(p.Cells),
	}
	if p.Width <= 1 || p.Height <= 0 || len(p.Cells) != p.Width*p.Height {
		return result
	}
	for row := 0; row < result.Height; row++ {
		start := row * result.Width
		end := start + result.Width
		last := result.Cells[end-1]
		copy(result.Cells[start+1:end], result.Cells[start:end-1])
		result.Cells[start] = last
	}
	return result
}

type PhasesResult int

const (
	PhaseRepeat PhasesResult = iota
	PhaseStopped
	PhaseExtinct
	PhaseGrowth
	PhaseDecay
	PhaseLimit
)

// Phases returns the different phase patterns of a pattern (that might be a glider, spaceship or blinker etc.)
//
//   - maxSteps is the maximum number of steps (generations) - values < 1 default to 1 (suggested is > max "expected" period, e.g. 50+)
//   - populationFactor is the change in population used to determine growth/decay - values < 1 default to 4
//   - sizeFactor is the overall size factor of the grid (universe) to use - values < 3 default to 3
func (p Pattern) Phases(maxSteps int, populationFactor int, sizeFactor int) (phases []Pattern, result PhasesResult) {
	if maxSteps < 1 {
		maxSteps = 1
	}
	if populationFactor < 1 {
		populationFactor = 4
	}
	if sizeFactor < 3 {
		sizeFactor = 3
	}
	orig := p.Trimmed()
	orig.Position = []int{0, 0}
	phases = []Pattern{orig}
	hash := orig.Hash()
	seen := map[[32]byte]struct{}{
		hash: {},
	}
	gh, gw := orig.Height*sizeFactor, orig.Width*sizeFactor
	rule := logic.StandardRule
	if p.Rule != nil {
		rule = *p.Rule
	}
	g, _ := logic.NewGrid(gh, gw, rule, logic.WrapAll, logic.DeadBoundary)
	g.SetRule(rule)
	row := (gh - orig.Height) / 2
	col := (gw - orig.Width) / 2
	orig.Draw(g, row, col, Rotate0)
	initialPop := g.Population()
	maxPop := initialPop * populationFactor
	minPop := initialPop / populationFactor
	for i := 0; i < maxSteps; i++ {
		stepped, _ := g.Step()
		if !stepped {
			result = PhaseStopped
			return
		}
		pop := g.Population()
		switch {
		case pop == 0:
			result = PhaseExtinct
			return
		case pop >= maxPop:
			result = PhaseGrowth
			return
		case pop <= minPop:
			result = PhaseDecay
			return
		}
		pt, _ := NewPatternFromGrid(g)
		pt = pt.Trimmed()
		pt.Position = []int{pt.Position[0] - col, pt.Position[1] - row}
		h := pt.Hash()
		if _, ok := seen[h]; ok {
			result = PhaseRepeat
			return
		}
		seen[h] = struct{}{}
		phases = append(phases, pt)
	}
	result = PhaseLimit
	return
}
