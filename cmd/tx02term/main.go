package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/wesen/tx02-term-recreation/internal/termcanvas"
)

func main() {
	noClear := flag.Bool("no-clear", false, "do not emit the leading ANSI clear-screen sequence")
	flag.Parse()

	if !*noClear {
		fmt.Print("\033[H\033[2J")
	}

	c := render()
	fmt.Fprintln(os.Stdout, c.String())
}

func render() *termcanvas.Canvas {
	c := termcanvas.New(118, 47)

	// Top identity/header row.
	c.LabeledBox(4, 2, 25, 7, "UWORK®INC", "RFC  9000", "JAN  2026")
	c.LabeledDoubleBox(35, 2, 46, 7, "CONTAINERIZATION", "ARCHITECTURE OF", "SCALABLE TECHNOLOGIES")
	c.LabeledBox(88, 2, 24, 7, "*~~~~~~~~*", "DEEP DIVE", "*~~~~~~~~*")

	// Full shaded drop shadows, offset down/right like the reference.
	c.Shadow(18, 18, 6, 7)
	c.Shadow(12, 29, 10, 4)
	c.Shadow(57, 19, 31, 2)
	c.Shadow(84, 15, 4, 7)
	c.Shadow(81, 25, 29, 2)
	c.Shadow(107, 22, 4, 10)
	c.Shadow(40, 31, 16, 3)
	c.Shadow(63, 31, 18, 3)
	c.Shadow(78, 27, 4, 8)
	c.Shadow(26, 42, 14, 2)
	c.Shadow(49, 42, 14, 2)
	c.Shadow(98, 33, 5, 10)

	// Left network and WEB 3.0 trunk.
	c.LabeledBox(6, 15, 12, 4, "NO", "SQL")
	c.ArrowRight(18, 22, 17)
	c.VLine(23, 13, 27)
	c.ArrowLeft(18, 23, 27)
	c.LabeledBox(6, 26, 10, 3, "PAAS")
	c.Text(30, 20, "WEB")
	c.Text(30, 22, "3.0")
	c.VLine(33, 23, 35)

	// Central microservice cluster.
	c.LabeledBox(55, 12, 29, 4, "WEBSCALE™", "MICROSERVICE")
	c.HLine(45, 53, 15)
	c.ArrowDown(45, 15, 25)
	c.LabeledBox(38, 26, 14, 3, "JS LIB")
	c.ArrowRight(52, 58, 27)
	c.LabeledBox(61, 24, 16, 4, "OOP", "FACTORY")
	c.Set(69, 18, '▲')
	c.VLine(69, 19, 22)
	c.Set(69, 23, '┘')
	c.HLine(55, 68, 23)
	c.Set(55, 23, '┌')
	c.VLine(55, 24, 27)
	c.ArrowLeft(77, 80, 27)
	c.Set(67, 30, '▲')
	c.VLine(67, 31, 43)

	// LOG4J and data sewage/right side.
	c.ArrowLeft(84, 92, 15)
	c.Text(95, 15, "LOG4J")
	c.HLine(106, 113, 15)
	c.VLine(113, 15, 43)
	c.LabeledBox(80, 22, 27, 3, "DATA SEWAGE")
	c.Set(93, 25, '▲')
	c.VLine(93, 26, 30)
	c.Text(84, 30, "KUBERPODS")
	c.VLine(81, 28, 39)
	c.ArrowRight(81, 86, 34)
	c.ArrowRight(81, 86, 37)
	c.ArrowRight(81, 86, 40)
	c.LabeledBox(87, 32, 12, 3, "ERR")
	c.LabeledBox(87, 35, 12, 3, "NOP")
	c.LabeledBox(87, 38, 12, 3, "SOE")

	// Lower-left application chain and Fermion UI bus.
	c.Text(20, 37, "AI ENGINE")
	c.VLine(12, 29, 40)
	c.ArrowRight(12, 21, 40)
	c.LabeledBox(23, 39, 12, 3, "GIF")
	c.ArrowRight(36, 44, 40)
	c.LabeledBox(46, 39, 12, 3, "JIF")
	c.VLine(52, 35, 38)
	c.Text(42, 35, "FERMION UI")
	c.HLine(33, 40, 35)
	c.HLine(61, 66, 35)

	// Large lower-right distributed frame.
	c.VLine(67, 31, 43)
	c.HLine(67, 113, 43)
	c.Set(67, 43, '└')
	c.Set(113, 43, '┘')
	c.Text(80, 45, "DISTRIBUTED")

	return c
}
