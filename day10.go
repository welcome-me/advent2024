package main

import (
	"bufio"
	"fmt"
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

func (m *day10Map) elevation(point day10Point) int {
	return m.Rows[point.R][point.C]
}

func (m *day10Map) pointsReachable(startPoint, endPoint day10Point, targetElevation int) bool {
	elevation, pointExists := m.elevationIfExists(startPoint)
	if startPoint == endPoint {
		return elevation == targetElevation
	}
	if !pointExists || elevation != targetElevation {
		return false
	}

	up := day10Point{C: startPoint.C, R: startPoint.R - 1}
	down := day10Point{C: startPoint.C, R: startPoint.R + 1}
	left := day10Point{C: startPoint.C - 1, R: startPoint.R}
	right := day10Point{C: startPoint.C + 1, R: startPoint.R}
	return m.pointsReachable(up, endPoint, targetElevation+1) || m.pointsReachable(down, endPoint, targetElevation+1) || m.pointsReachable(left, endPoint, targetElevation+1) || m.pointsReachable(right, endPoint, targetElevation+1)
}

func (m *day10Map) isReachable(zero, nine day10Point) bool {
	return m.pointsReachable(zero, nine, 0)
}

func (m *day10Map) elevationIfExists(point day10Point) (int, bool) {
	if point.C < 0 || point.C >= len(m.Rows[0]) || point.R < 0 || point.R >= len(m.Rows) {
		return -1, false
	}
	return m.elevation(point), true
}

func day10Level1() {
	topo := day10Input()
	score := 0
	for _, z := range topo.ZeroPoints {
		for _, n := range topo.NinePoints {
			hikeable := topo.isReachable(z, n)
			if hikeable {
				score++
			}
		}
	}

	fmt.Println("Score: ", score)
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
