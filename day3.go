package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
)

func day3Level2() {
	ops := day3Input()
	total := 0
	skipMuls := false
	for _, o := range ops {
		if o.Dont {
			skipMuls = true
			continue
		} else if o.Do {
			skipMuls = false
			continue
		} else if skipMuls {
			continue
		}

		total += o.MulTotal
	}

	fmt.Println("Inputs: ", len(ops))
	fmt.Println("Total: ", total)
}

func day3Level1() {
	ops := day3Input()
	total := 0
	for _, o := range ops {
		total += o.MulTotal
	}

	fmt.Println("Inputs: ", len(ops))
	fmt.Println("Total: ", total)
}

func day3Input() (operations []day3Match) {
	scanner := bufio.NewScanner(os.Stdin)
	r, err := regexp.Compile(`(do\(\)|don't\(\))|(mul\((\d{1,3}),(\d{1,3})\))`)
	if err != nil {
		panic(err)
	}

	for scanner.Scan() {
		line := scanner.Text()
		matches := r.FindAllStringSubmatch(line, -1)
		if matches == nil {
			panic(err)
		}
		for _, m := range matches {
			switch m[0] {
			case "don't()":
				operations = append(operations, day3Match{Dont: true})
			case "do()":
				operations = append(operations, day3Match{Do: true})
			default:
				f, s := m[3], m[4]
				fi, errf := strconv.Atoi(f)
				si, errs := strconv.Atoi(s)
				if errf != nil || errs != nil {
					panic("Not ints")
				}
				operations = append(operations, day3Match{MulTotal: fi * si})
			}
		}
	}
	return
}

type day3Match struct {
	Dont     bool
	Do       bool
	MulTotal int
}
