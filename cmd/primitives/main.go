package main

import (
	"fmt"

	"github.com/wesen/tx02-term-recreation/internal/termcanvas"
)

func main() {
	c := termcanvas.New(98, 40)

	c.Text(2, 1, "TX-02 TERMINAL PRIMITIVE STUDY")
	c.Text(2, 2, "Berkeley Mono / Unicode box drawing / arrows / shadows")

	// 1. A simple box with a plain label.
	c.Text(2, 5, "1. simple box")
	c.LabeledBox(2, 7, 18, 4, "PLAIN", "BOX")

	// 2. A simple shaded box: one-cell right/bottom offset, clear border.
	c.Text(27, 5, "2. shaded box")
	c.Shadow(31, 11, 18, 2)
	c.Shadow(45, 9, 4, 4)
	c.LabeledBox(27, 7, 18, 4, "SHADED", "BOX")

	// 3. A straight arrow from one box into another.
	c.Text(55, 5, "3. straight arrow")
	c.LabeledBox(55, 7, 10, 3, "IN")
	c.ArrowRight(66, 73, 8)
	c.LabeledBox(74, 7, 10, 3, "OUT")

	// 4. An arrow with multiple clean corners.
	c.Text(2, 16, "4. multi-corner arrow")
	c.LabeledBox(2, 18, 12, 3, "SOURCE")
	c.HLine(14, 21, 19)
	c.Set(22, 19, '┐')
	c.VLine(22, 20, 26)
	c.Set(22, 27, '└')
	c.HLine(23, 37, 27)
	c.Set(38, 27, '┘')
	c.VLine(38, 18, 26)
	c.Set(38, 17, '┌')
	c.ArrowRight(39, 45, 17)
	c.LabeledBox(46, 16, 12, 3, "SINK")

	// 5. Arrow routed above a shaded box, then down into it.
	c.Text(63, 16, "5. arrow over shade")
	c.Shadow(67, 26, 20, 2)
	c.Shadow(83, 24, 4, 4)
	c.LabeledBox(65, 23, 18, 4, "SHADOW", "TARGET")
	c.HLine(63, 75, 20)
	c.Set(76, 20, '┐')
	c.VLine(76, 21, 21)
	c.Set(76, 22, '▼')

	// 6. Small vertical feed with an up-arrow into a box.
	c.Text(55, 32, "6. vertical feed")
	c.LabeledBox(75, 30, 13, 4, "UP", "FEED")
	c.Set(81, 34, '▲')
	c.VLine(81, 35, 37)

	fmt.Println(c.String())
}
