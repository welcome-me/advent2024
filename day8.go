package main

import (
	"bufio"
	"fmt"
	"maps"
	"os"
	"slices"
)

type day8Cordinate struct {
	C, R int
}

type day8Antinode day8Cordinate

func day8CreatAntinodes(f, s day8Cordinate) (day8Antinode, day8Antinode) {
	fx, fy, sx, sy := 0, 0, 0, 0
	if s.C < f.C { // s is left of f, so f needs added to, and s needs subtracted from
		fx = f.C - s.C
		sx = -fx
	} else {
		sx = s.C - f.C
		fx = -sx
	}
	if s.R < f.R {
		fy = f.R - s.R
		sy = -fy
	} else {
		sy = s.R - f.R
		fy = -sy
	}
	return day8Antinode{f.C + fx, f.R + fy}, day8Antinode{s.C + sx, s.R + sy}
}

type day8Map struct {
	Antennae   map[rune][]day8Cordinate
	Cols, Rows int
	Topology   []string
}

func (m *day8Map) containsAntinode(a day8Antinode) bool {
	return a.R >= 0 && a.C >= 0 && a.R < m.Rows && a.C < m.Cols
}

func (m *day8Map) printAntinodes(nodes []day8Antinode, antennaeToPrint rune) {
	for ri, r := range m.Topology {
		for ci, c := range r {
			if slices.Contains(nodes, day8Antinode{ci, ri}) {
				if c == antennaeToPrint {
					fmt.Print("!")
				} else {
					fmt.Print("#")
				}
			} else if c == antennaeToPrint {
				fmt.Print(string(c))
			} else {
				fmt.Print(".")
			}
		}
		fmt.Println()
	}
}

func day8Level1() {
	grid := day8Input()
	antinodes := make(map[day8Antinode]bool, 0)
	for key := range maps.Keys(grid.Antennae) {
		groupedAntennae, _ := grid.Antennae[key]
		for a1ind, a1 := range groupedAntennae {
			for _, a2 := range groupedAntennae[a1ind+1:] {
				ant1, ant2 := day8CreatAntinodes(a1, a2)
				if grid.containsAntinode(ant1) {
					antinodes[ant1] = true
				}
				if grid.containsAntinode(ant2) {
					antinodes[ant2] = true
				}
			}
		}

		//grid.printAntinodes(antinodes, key)
		//fmt.Println()
	}

	fmt.Println("Unique Antinodes: ", len(antinodes))
}

func day8Input() (m day8Map) {
	scanner := bufio.NewScanner(os.Stdin)
	mapLines := make([]string, 0)
	for scanner.Scan() {
		mapLines = append(mapLines, scanner.Text())
	}

	m.Rows = len(mapLines)
	m.Cols = len(mapLines[0])
	m.Antennae = make(map[rune][]day8Cordinate)
	m.Topology = mapLines

	for ri, r := range mapLines {
		for ci, c := range r {
			if c == '.' {
				continue
			}
			antennaeSlice, _ := m.Antennae[c]
			antennaeSlice = append(antennaeSlice, day8Cordinate{ci, ri})
			m.Antennae[c] = antennaeSlice
		}
	}

	return
}
