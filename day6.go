package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
)

type day6Pos struct {
	R, C int
}

func day6PrintLoop(in []string, visits []day6Pos, obstaclePosition day6Pos) {
	for rowIndex, row := range in {
		for colIndex, col := range row {
			switch {
			case slices.Contains(visits, day6Pos{rowIndex, colIndex}):
				fmt.Print("o")
			case obstaclePosition.R == rowIndex && obstaclePosition.C == colIndex:
				fmt.Print("?")
			case col == '^':
				fmt.Print(".")
			default:
				fmt.Print(string(col))
			}
		}
		fmt.Println()
	}
	fmt.Println()
}

func day6Level1and2() {
	in := day6Input()

	nextGuardDirection := func(x, y int) (newX, newY int) {
		switch {
		case x == 0 && y == -1:
			return 1, 0
		case x == 1 && y == 0:
			return 0, 1
		case x == 0 && y == 1:
			return -1, 0
		case x == -1 && y == 0:
			return 0, -1
		default:
			panic("invalid combination for x and y")
		}
	}

	guardR, guardC := 0, 0
	for rIndex, r := range in {
		for cIndex, c := range r {
			if c == '^' {
				guardR = rIndex
				guardC = cIndex
			}
		}
	}

	vectorX, vectorY := 0, -1
	distinctMoves := make(map[day6Pos]bool)
	distinctMoves[day6Pos{guardR, guardC}] = true
	newObstaclePositions := make(map[day6Pos]bool)

	type positionWithVector struct {
		Pos        day6Pos
		VecX, VecY int
	}

	for {
		newR := guardR + vectorY
		newC := guardC + vectorX
		_, alreadyVisited := distinctMoves[day6Pos{newR, newC}]
		if newR < 0 || newR == len(in) || newC < 0 || newC == len(in[0]) {
			break
		} else if in[newR][newC] == '#' {
			vectorX, vectorY = nextGuardDirection(vectorX, vectorY)
			continue
		} else if len(distinctMoves) > 1 && !alreadyVisited {
			// let's create an obstacle at the new position and see if it creates a loop
			lVecX, lVecY := nextGuardDirection(vectorX, vectorY)
			loopStartCol, loopStartRow := guardC, guardR
			loopCol, loopRow := loopStartCol, loopStartRow
			positions := make([]day6Pos, 0)
			positionVectors := make(map[positionWithVector]bool)
			for {
				loopRow += lVecY
				loopCol += lVecX
				curPosition := day6Pos{loopRow, loopCol}

				if loopRow < 0 || loopRow == len(in) || loopCol < 0 || loopCol == len(in[0]) {
					break
				} else if in[loopRow][loopCol] == '#' || loopRow == newR && loopCol == newC {
					// reset to position before obstacle!
					loopRow -= lVecY
					loopCol -= lVecX

					lVecX, lVecY = nextGuardDirection(lVecX, lVecY)
				} else if _, ok := positionVectors[positionWithVector{curPosition, lVecX, lVecY}]; ok {
					newObstaclePositions[day6Pos{newR, newC}] = true
					//day6PrintLoop(in, positions, day6Pos{newR, newC})
					break
				} else {
					positions = append(positions, day6Pos{loopRow, loopCol})
					positionVectors[positionWithVector{curPosition, lVecX, lVecY}] = true
				}
			}
		}
		guardR = newR
		guardC = newC
		distinctMoves[day6Pos{newR, guardC}] = true
	}

	fmt.Println("Positions Visited: ", len(distinctMoves))
	// fmt.Println("Obstacle Positiosn: ", newObstaclePositions)
	fmt.Println("Obstacle Count: ", len(newObstaclePositions))
}

func day6Input() []string {
	scanner := bufio.NewScanner(os.Stdin)
	rows := make([]string, 0)
	for scanner.Scan() {
		rows = append(rows, scanner.Text())
	}
	return rows
}
