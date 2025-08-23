package main

import (
	"bufio"
	"os"
)

type day10Point struct {
	C, R int
}

type day10Map struct {
	NinePoints []day10Point
	Rows       [][]int
	ZeroPoints []day10Point
}

func day10Input() (topo day10Map) {
	scanner := bufio.NewScanner(os.Stdin)
	row := 0
	for scanner.Scan() {
		bytes := scanner.Bytes()
		r := make([]int, len(bytes))
		for col, b := range bytes {
			r[col] = int(b - '0')
			if r[col] == 0 {
				topo.ZeroPoints = append(topo.ZeroPoints, day10Point{C: col, R: row})
			} else if r[col] == 9 {
				topo.NinePoints = append(topo.NinePoints, day10Point{C: col, R: row})
			}
		}
		topo.Rows = append(topo.Rows, r)
		row++
	}

	return
}
