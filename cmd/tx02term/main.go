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
	c := termcanvas.New(118, 48)

	// Top identity/header row.
	c.LabeledBox(4, 2, 25, 7, "UWORK®INC", "RFC  9000", "JAN  2026")
	c.LabeledDoubleBox(35, 2, 46, 7, "CONTAINERIZATION", "ARCHITECTURE OF", "SCALABLE TECHNOLOGIES")
	c.LabeledBox(88, 2, 24, 7, "*~~~~~~~~*", "DEEP DIVE", "*~~~~~~~~*")

	// Shadows are drawn before/around their owning objects to mimic the offset stipple of the source.
	c.Shadow(18, 18, 5, 7)   // NO SQL
	c.Shadow(12, 29, 9, 4)   // PAAS
	c.Shadow(58, 19, 30, 2)  // microservice under-shadow
	c.Shadow(83, 15, 4, 7)   // microservice right-shadow
	c.Shadow(81, 25, 29, 2)  // data sewage under-shadow
	c.Shadow(106, 22, 4, 10) // data sewage right-shadow
	c.Shadow(41, 32, 15, 3)  // JS lib shadow
	c.Shadow(63, 32, 17, 3)  // OOP shadow
	c.Shadow(78, 27, 3, 8)   // OOP side shadow
	c.Shadow(26, 43, 13, 2)  // GIF shadow
	c.Shadow(49, 43, 13, 2)  // JIF shadow
	c.Shadow(98, 33, 5, 11)  // ERR/NOP/SOE shadow

	// Left network and WEB 3.0 trunk.
	c.LabeledBox(6, 15, 12, 6, "NO", "SQL")
	c.ArrowRight(18, 22, 18)
	c.VLine(23, 13, 27)
	c.ArrowLeft(18, 23, 27)
	c.LabeledBox(6, 26, 10, 4, "PAAS")
	c.Text(30, 21, "WEB")
	c.Text(30, 23, "3.0")
	c.VLine(33, 24, 35)

	// Central microservice cluster.
	c.LabeledBox(55, 12, 29, 6, "WEBSCALE™", "MICROSERVICE")
	c.ArrowDown(45, 16, 26)
	c.HLine(45, 53, 16)
	c.LabeledBox(38, 27, 14, 4, "JS LIB")
	c.ArrowRight(52, 58, 29)
	c.LabeledBox(61, 25, 16, 6, "OOP", "FACTORY")
	c.ArrowUp(69, 19, 23)
	c.HLine(55, 69, 23)
	c.VLine(55, 23, 29)
	c.ArrowLeft(77, 80, 29)
	c.ArrowUp(67, 32, 42)

	// LOG4J and data sewage/right side.
	c.ArrowLeft(84, 92, 16)
	c.Text(95, 16, "LOG4J")
	c.HLine(106, 113, 16)
	c.VLine(113, 16, 44)
	c.LabeledBox(80, 22, 27, 4, "DATA SEWAGE")
	c.ArrowUp(93, 26, 31)
	c.Text(84, 31, "KUBERPODS")
	c.VLine(81, 29, 40)
	c.ArrowRight(81, 86, 35)
	c.ArrowRight(81, 86, 38)
	c.ArrowRight(81, 86, 41)
	c.LabeledBox(87, 33, 12, 4, "ERR")
	c.LabeledBox(87, 36, 12, 4, "NOP")
	c.LabeledBox(87, 39, 12, 4, "SOE")

	// Lower-left application chain and Fermion UI bus.
	c.Text(20, 38, "AI ENGINE")
	c.VLine(12, 30, 41)
	c.HLine(12, 20, 41)
	c.Set(21, 41, '▶')
	c.LabeledBox(23, 39, 12, 4, "GIF")
	c.ArrowRight(36, 44, 41)
	c.LabeledBox(46, 39, 12, 4, "JIF")
	c.VLine(52, 35, 38)
	c.Text(42, 35, "FERMION UI")
	c.HLine(33, 40, 35)
	c.HLine(61, 66, 35)
	c.VLine(67, 31, 44)
	c.HLine(67, 113, 44)
	c.Text(80, 46, "DISTRIBUTED")

	// Tie WEB trunk into Fermion UI like the original long elbow.
	c.HLine(33, 39, 35)

	return c
}
