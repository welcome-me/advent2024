package main

import (
	"bufio"
	"os"
)

type day8Cordinate struct {
	C, R int
}

type day8Map struct {
	Antennae   map[rune][]day8Cordinate
	Cols, Rows int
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
