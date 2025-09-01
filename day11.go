package main

import (
	"fmt"
	"strconv"
)

type stone int

func (s stone) splitStones() (first, second stone) {
	if s == 0 {
		return 1, -1
	} else if str := fmt.Sprint(s); len(str)%2 == 0 {
		f, _ := strconv.Atoi(str[0 : len(str)/2])
		s, _ := strconv.Atoi(str[len(str)/2:])
		return stone(f), stone(s)
	} else {
		return 2024 * s, -1
	}
}

type cacheKey struct {
	Remaining int
	Stone     stone
}

var cache = make(map[cacheKey]int)

// day11PlayAndCache uses memoization so that a) I feel like a genius and b) the program can complete before I die
func day11PlayAndCache(s stone, remainingIterations int) int {
	if remainingIterations < 1 {
		panic("Must be at least 1 iteration")
	} else if s == -1 {
		return 0
	} else if val, ok := cache[cacheKey{Stone: s, Remaining: remainingIterations}]; ok {
		return val
	}

	s1, s2 := s.splitStones()
	if remainingIterations == 1 {
		if s2 == -1 {
			cache[cacheKey{remainingIterations, s}] = 1
			return 1
		} else {
			cache[cacheKey{remainingIterations, s}] = 2
			return 2
		}
	}

	sumf := day11PlayAndCache(s1, remainingIterations-1)
	sums := day11PlayAndCache(s2, remainingIterations-1)
	cache[cacheKey{remainingIterations, s}] = sumf + sums
	return sumf + sums
}

func day11Level2() {
	stones := day11Input()
	total := 0
	for _, s := range stones {
		//total += day11BrutePlay([]int{stone}, 75)
		total += day11PlayAndCache(stone(s), 75)
	}

	fmt.Println("Level 2, Length: ", total)
}

func day11Level1() {
	stones := day11Input()

	total := 0
	for _, s := range stones {
		total += day11PlayAndCache(stone(s), 25)
	}

	fmt.Println("Level 1, Length: ", total)
}

func day11Input() []int {
	//return []int{125, 17}
	return []int{6571, 0, 5851763, 526746, 23, 69822, 9, 989}
}
