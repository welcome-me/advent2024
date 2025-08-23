package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type day7data struct {
	Numbers []int
	Target  int
}

func (d *day7data) isValid(ind, total int) bool {
	if total > d.Target {
		return false
	}
	if ind == len(d.Numbers) {
		return total == d.Target
	}
	withAdd := total + d.Numbers[ind]
	withMult := total * d.Numbers[ind]
	// comment out withConcat stuff for level 1
	conV := fmt.Sprintf("%v%v", total, d.Numbers[ind])
	withConcat, _ := strconv.Atoi(conV)
	return d.isValid(ind+1, withAdd) || d.isValid(ind+1, withMult) || d.isValid(ind+1, withConcat)
}

func day7() {
	input := day7Input()
	sum := 0
	for _, d := range input {
		if d.isValid(0, 0) {
			sum += d.Target
		}
	}

	fmt.Println("Sum: ", sum)
}

func day7Input() (data []day7data) {
	s := bufio.NewScanner(os.Stdin)
	for s.Scan() {
		line := s.Text()
		fields := strings.Fields(line)
		numbers := make([]int, len(fields))
		for f := range fields {
			v := fields[f]
			if f == 0 {
				v = v[:len(v)-1]
			}
			i, _ := strconv.Atoi(v)
			numbers[f] = i
		}
		data = append(data, day7data{numbers[1:], numbers[0]})
	}

	return
}
