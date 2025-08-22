package main

import (
	"bufio"
	"fmt"
	"os"
)

func day4Level2Solver(r, c int, board []string) bool {
	rOutOfBounds := r == 0 || r > len(board)-2
	cOutOfBounds := c == 0 || c > len(board[0])-2
	if rOutOfBounds || cOutOfBounds || board[r][c] != 'A' {
		return false
	}

	tlToBrCorrect := (board[r-1][c-1] == 'M' && board[r+1][c+1] == 'S') || (board[r-1][c-1] == 'S' && board[r+1][c+1] == 'M')
	trToBlCorrect := (board[r-1][c+1] == 'M' && board[r+1][c-1] == 'S') || (board[r-1][c+1] == 'S' && board[r+1][c-1] == 'M')

	return tlToBrCorrect && trToBlCorrect
}

func day4Level2() {
	board := day4Input()
	occurences := 0
	for r, _ := range board {
		for c, _ := range board[r] {
			if board[r][c] == 'A' {
				pass := day4Level2Solver(r, c, board)
				if pass {
					occurences++
				}
			}
		}
	}

	fmt.Println("Occurs: ", occurences)
}

func day4Level1WordsFromPos(r, c int, board []string) (count int) {
	if board[r][c] != 'X' {
		return
	}

	checkFunc := func(rChange, cChange int) bool {
		rNew, cNew := r, c
		for _, letter := range "MAS" {
			rNew = rNew + rChange
			cNew = cNew + cChange
			rInvalid := rNew < 0 || rNew >= len(board)
			cInvalid := cNew < 0 || cNew >= len(board[0])
			if rInvalid || cInvalid {
				return false
			} else if board[rNew][cNew] != uint8(letter) {
				return false
			}
		}

		return true
	}

	for rChange := -1; rChange <= 1; rChange++ {
		for cChange := -1; cChange <= 1; cChange++ {
			match := checkFunc(rChange, cChange)
			if match {
				count++
			}
		}
	}

	return
}

func day4Level1() {
	board := day4Input()
	occurences := 0
	ch := make(chan int)

	for loo := 0; loo < 1000; loo++ {
		go func() {
			count := 0
			for r, _ := range board {
				for c, _ := range board[r] {
					if board[r][c] == 'X' {
						count += day4Level1WordsFromPos(r, c, board)
					}
				}
			}
			ch <- count
		}()
	}

	for r := 0; r < 1000; r++ {
		occurences += <-ch
	}

	fmt.Println("Occurs: ", occurences)
}

func day4Input() (board []string) {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Text()
		board = append(board, line)
	}
	return
}
