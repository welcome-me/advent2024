package main

import (
	"bufio"
	"fmt"
	"os"
)

type day10Map struct {
	NinePoints []gridPoint
	Rows       [][]int
	ZeroPoints []gridPoint
}

func (m *day10Map) elevation(point gridPoint) int {
	return m.Rows[point.Row][point.Col]
}

func (m *day10Map) ColCount() int {
	return len(m.Rows[0])
}

func (m *day10Map) RowCount() int {
	return len(m.Rows)
}

func (m *day10Map) countClimableTrails(last, current gridPoint) int {
	if !current.inBounds(m) {
		return 0
	}

	lastElevation := m.elevation(last)
	newElevation := m.elevation(current)

	if newElevation != lastElevation+1 {
		return 0
	} else if newElevation == 9 {
		if lastElevation == 8 {
			return 1
		}
		return 0
	}

	up := current.movePoint(0, -1)
	down := current.movePoint(0, 1)
	left := current.movePoint(-1, 0)
	right := current.movePoint(1, 0)
	return m.countClimableTrails(current, up) + m.countClimableTrails(current, down) + m.countClimableTrails(current, left) + m.countClimableTrails(current, right)
}

func (m *day10Map) getTrailRating(zero gridPoint) int {
	up := zero.movePoint(0, -1)
	down := zero.movePoint(0, 1)
	left := zero.movePoint(-1, 0)
	right := zero.movePoint(1, 0)
	return m.countClimableTrails(zero, up) + m.countClimableTrails(zero, down) + m.countClimableTrails(zero, left) + m.countClimableTrails(zero, right)
}

func (m *day10Map) pointsReachable(curPoint, endPoint gridPoint, targetElevation int) bool {
	if !curPoint.inBounds(m) {
		return false
	}

	elevation := m.elevation(curPoint)
	if curPoint == endPoint {
		return elevation == targetElevation
	}
	if elevation != targetElevation {
		return false
	}

	up := curPoint.movePoint(0, -1)
	down := curPoint.movePoint(0, 1)
	left := curPoint.movePoint(-1, 0)
	right := curPoint.movePoint(1, 0)
	return m.pointsReachable(up, endPoint, targetElevation+1) || m.pointsReachable(down, endPoint, targetElevation+1) || m.pointsReachable(left, endPoint, targetElevation+1) || m.pointsReachable(right, endPoint, targetElevation+1)
}

func (m *day10Map) isReachable(zero, nine gridPoint) bool {
	return m.pointsReachable(zero, nine, 0)
}

func day10Level1and2() {
	topo := day10Input()
	score := 0
	rating := 0
	for _, z := range topo.ZeroPoints {
		for _, n := range topo.NinePoints {
			hikeable := topo.isReachable(z, n)
			if hikeable {
				score++
			}
		}
		rating += topo.getTrailRating(z)
	}

	fmt.Println("Score: ", score)
	fmt.Println("Rating: ", rating)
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
				topo.ZeroPoints = append(topo.ZeroPoints, gridPoint{Col: gridCol(col), Row: gridRow(row)})
			} else if r[col] == 9 {
				topo.NinePoints = append(topo.NinePoints, gridPoint{Col: gridCol(col), Row: gridRow(row)})
			}
		}
		topo.Rows = append(topo.Rows, r)
		row++
	}

	return
}
