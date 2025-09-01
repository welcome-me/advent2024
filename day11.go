package main

import (
	"fmt"
	"strconv"
)

func day11Level1() {
	stones := day11Input()
	for i := 0; i < 25; i++ {
		newStones := make([]int, 0)
		for _, s := range stones {
			if s == 0 {
				newStones = append(newStones, 1)
			} else if str := fmt.Sprint(s); len(str)%2 == 0 {
				first, _ := strconv.Atoi(str[0 : len(str)/2])
				second, _ := strconv.Atoi(str[len(str)/2:])
				newStones = append(newStones, first, second)
			} else {
				newStones = append(newStones, s*2024)
			}
		}
		stones = newStones
	}

	fmt.Println("Length: ", len(stones))
}

func day11Input() []int {
	//return []int{125, 17}
	return []int{6571, 0, 5851763, 526746, 23, 69822, 9, 989}
}
