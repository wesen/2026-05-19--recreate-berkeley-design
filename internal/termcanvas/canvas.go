package termcanvas

import (
	"fmt"
	"strings"
)

// Canvas is a tiny dependency-free rune canvas for monospaced terminal art.
type Canvas struct {
	W, H  int
	cells [][]rune
}

func New(w, h int) *Canvas {
	cells := make([][]rune, h)
	for y := range cells {
		cells[y] = make([]rune, w)
		for x := range cells[y] {
			cells[y][x] = ' '
		}
	}
	return &Canvas{W: w, H: h, cells: cells}
}

func (c *Canvas) Set(x, y int, r rune) {
	if x < 0 || y < 0 || x >= c.W || y >= c.H {
		return
	}
	c.cells[y][x] = r
}

func (c *Canvas) At(x, y int) rune {
	if x < 0 || y < 0 || x >= c.W || y >= c.H {
		return ' '
	}
	return c.cells[y][x]
}

func (c *Canvas) Text(x, y int, s string) {
	for i, r := range []rune(s) {
		c.Set(x+i, y, r)
	}
}

func (c *Canvas) CenterText(x, y, w int, s string) {
	r := []rune(s)
	start := x + max(0, (w-len(r))/2)
	c.Text(start, y, s)
}

func (c *Canvas) HLine(x1, x2, y int) {
	if x2 < x1 {
		x1, x2 = x2, x1
	}
	for x := x1; x <= x2; x++ {
		c.SetLine(x, y, '─')
	}
}

func (c *Canvas) VLine(x, y1, y2 int) {
	if y2 < y1 {
		y1, y2 = y2, y1
	}
	for y := y1; y <= y2; y++ {
		c.SetLine(x, y, '│')
	}
}

// SetLine keeps rough connector intersections readable without a full box-drawing graph model.
func (c *Canvas) SetLine(x, y int, r rune) {
	old := c.At(x, y)
	if old == ' ' || old == r {
		c.Set(x, y, r)
		return
	}
	if isHorizontal(old) && isVertical(r) || isVertical(old) && isHorizontal(r) {
		c.Set(x, y, '┼')
		return
	}
	if old == '┼' || old == '├' || old == '┤' || old == '┬' || old == '┴' {
		return
	}
	c.Set(x, y, r)
}

func isHorizontal(r rune) bool { return r == '─' || r == '━' }
func isVertical(r rune) bool   { return r == '│' || r == '┃' }

func (c *Canvas) Box(x, y, w, h int) {
	if w < 2 || h < 2 {
		return
	}
	c.Set(x, y, '┌')
	c.Set(x+w-1, y, '┐')
	c.Set(x, y+h-1, '└')
	c.Set(x+w-1, y+h-1, '┘')
	for ix := x + 1; ix < x+w-1; ix++ {
		c.Set(ix, y, '─')
		c.Set(ix, y+h-1, '─')
	}
	for iy := y + 1; iy < y+h-1; iy++ {
		c.Set(x, iy, '│')
		c.Set(x+w-1, iy, '│')
	}
}

func (c *Canvas) DoubleBox(x, y, w, h int) {
	if w < 2 || h < 2 {
		return
	}
	c.Set(x, y, '╔')
	c.Set(x+w-1, y, '╗')
	c.Set(x, y+h-1, '╚')
	c.Set(x+w-1, y+h-1, '╝')
	for ix := x + 1; ix < x+w-1; ix++ {
		c.Set(ix, y, '═')
		c.Set(ix, y+h-1, '═')
	}
	for iy := y + 1; iy < y+h-1; iy++ {
		c.Set(x, iy, '║')
		c.Set(x+w-1, iy, '║')
	}
}

func (c *Canvas) LabeledBox(x, y, w, h int, lines ...string) {
	c.Box(x, y, w, h)
	start := y + max(1, (h-len(lines))/2)
	for i, line := range lines {
		c.CenterText(x+1, start+i, w-2, line)
	}
}

func (c *Canvas) LabeledDoubleBox(x, y, w, h int, lines ...string) {
	c.DoubleBox(x, y, w, h)
	start := y + max(1, (h-len(lines))/2)
	for i, line := range lines {
		c.CenterText(x+1, start+i, w-2, line)
	}
}

func (c *Canvas) Shadow(x, y, w, h int) {
	for yy := y; yy < y+h; yy++ {
		for xx := x; xx < x+w; xx++ {
			if c.At(xx, yy) == ' ' && (xx+yy)%2 == 0 {
				c.Set(xx, yy, '░')
			}
		}
	}
}

func (c *Canvas) ArrowRight(x1, x2, y int) {
	if x2 <= x1 {
		return
	}
	c.HLine(x1, x2-1, y)
	c.Set(x2, y, '▶')
}

func (c *Canvas) ArrowLeft(x1, x2, y int) {
	if x2 <= x1 {
		return
	}
	c.Set(x1, y, '◀')
	c.HLine(x1+1, x2, y)
}

func (c *Canvas) ArrowDown(x, y1, y2 int) {
	if y2 <= y1 {
		return
	}
	c.VLine(x, y1, y2-1)
	c.Set(x, y2, '▼')
}

func (c *Canvas) ArrowUp(x, y1, y2 int) {
	if y2 <= y1 {
		return
	}
	c.Set(x, y1, '▲')
	c.VLine(x, y1+1, y2)
}

func (c *Canvas) String() string {
	var b strings.Builder
	for y, row := range c.cells {
		line := string(row)
		line = strings.TrimRight(line, " ")
		b.WriteString(line)
		if y != len(c.cells)-1 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func (c *Canvas) Print() {
	fmt.Println(c.String())
}
