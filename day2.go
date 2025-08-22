package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func day2LevelPlays(nums []int) bool {
	for i := 0; i < len(nums); i++ {
		switch i {
		case 0:
			continue
		case 1:
			switch nums[0] - nums[1] {
			case -3, -2, -1, 1, 2, 3:
				continue
			default:
				return false
			}
		}

		lastD := nums[i-2] - nums[i-1]
		diff := nums[i-1] - nums[i]
		if (diff < 0 && lastD > 0) || (diff > 0 && lastD < 0) {
			return false
		}
		switch diff {
		case -3, -2, -1, 1, 2, 3:
			continue
		default:
			return false
		}
	}
	return true
}

func day2Level2() {
	levels := day2Input()
	validLevels := 0
	for _, origLevel := range levels {
		for i := range origLevel {
			level := make([]int, len(origLevel))
			copy(level, origLevel)
			copy(level[1:], level[0:i])
			level = level[1:]

			success := day2LevelPlays(level)
			if success {
				validLevels++
				break
			}
		}
	}

	fmt.Println("Valid Levels: ", validLevels)
}

func day2Level1() {
	levels := day2Input()
	validLevels := 0
	for _, level := range levels {
		plays := day2LevelPlays(level)
		if !plays {
			continue
		}
		validLevels++
	}

	fmt.Println("Valid Levels: ", validLevels)
}

func day2Input() (levels [][]int) {
	scanner := bufio.NewScanner(os.Stdin)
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

	return
}
