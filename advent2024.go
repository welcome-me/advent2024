package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	day2Level1()
}

func day2Level1() {
	scanner := bufio.NewScanner(os.Stdin)
	levels := make([][]int, 0)
	for scanner.Scan() {
		line := scanner.Text()
		level := strings.Fields(line)
		if len(level) == 0 {
			break
		}
		intLevel := make([]int, len(level))
		for i := 0; i < len(intLevel); i++ {
			v, err := strconv.Atoi(level[i])
			if err != nil {
				panic(err)
			}
			intLevel[i] = v
		}
		levels = append(levels, intLevel)
	}

	validLevels := 0
	for _, level := range levels {
		if len(level) == 1 {
			validLevels++
			continue
		}

		descending := level[0] > level[1]
		last := level[0]
		for ind, current := range level {
			if ind == 0 {
				continue
			}
			diff := current - last
			last = current
			if descending && (diff > -1 || diff < -3) {
				break
			} else if !descending && (diff < 1 || diff > 3) {
				break
			} else if ind == len(level)-1 {
				validLevels++
			}
		}
	}

	fmt.Println("Valid Levels: ", validLevels)
}

func day1Level2() {
	fs, ss := sortDay1Data()
	total := 0
	for _, s := range ss {
		for fi := 0; fi < len(ss); fi++ {
			switch {
			case fs[fi] == s:
				total += s
			case fs[fi] > s:
				fi = len(ss)
			}
		}
	}
	fmt.Println("Similarity score: ", total)
}

func day1Level1() {
	fs, ss := sortDay1Data()
	total := 0
	for i := 0; i < len(fs); i++ {
		diff := fs[i] - ss[i]
		if diff > 0 {
			total += diff
		} else {
			total -= diff
		}
	}
	fmt.Println("Total: ", total)
}

func sortDay1Data() (fList, sList []int) {
	var f, s int
	for {
		_, err := fmt.Scanln(&f, &s)
		if err != nil {
			break
		}
		fList = append(fList, f)
		sList = append(sList, s)
	}
	sort.Ints(fList)
	sort.Ints(sList)
	return
}
