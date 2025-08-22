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

func (d *day7data) isValid(i, t int) bool {
	if i > t {
		return false
	}
	if i == len(d.Numbers) {
		return t == d.Target
	}
	withAdd := t + d.Numbers[i]
	withMult := t * d.Numbers[i]
	conV := fmt.Sprintf("%v%v", t, d.Numbers[i])
	withConcat, _ := strconv.Atoi(conV)
	return d.isValid(i+1, withAdd) || d.isValid(i+1, withMult) || d.isValid(i+1, withConcat)
}

func day7Level1() {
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
