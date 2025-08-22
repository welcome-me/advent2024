package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type day5Rule struct {
	First, Second int
}

func day5PagesMatchRules(rules []day5Rule, pages []int) (bool, int) {
	for pI, p := range pages {
		for _, r := range rules {
			for _, p2 := range pages[pI+1:] {
				if r.First == p2 && r.Second == p {
					return false, pI
				}
			}
		}
	}
	return true, -1
}

func day5Level2() {
	rules, pageLists := day5Input()
	sum := 0

	getIndex := func(page int, orderedPages []int) int {
		if len(orderedPages) == 0 {
			return 0
		}

		matchingRules := make([]day5Rule, 0)
		for _, r := range rules {
			if r.First == page || r.Second == page {
				matchingRules = append(matchingRules, r)
			}
		}

		for i := 0; i < len(orderedPages); i++ {
			for _, r := range matchingRules {
				// we must be after this one
				if r.First == orderedPages[i] && r.Second == page {
					continue
					// we must be before this one
				} else if r.First == page && r.Second == orderedPages[i] {
					return i
				}
			}
		}

		return len(orderedPages)
	}

	for _, pageList := range pageLists {
		if m, _ := day5PagesMatchRules(rules, pageList); m {
			continue
		}

		lPage := len(pageList)
		orderedPages := make([]int, 0)
		// insert the rules at random by brute-forcing where they should be in the list
		for _, pageToInsert := range pageList {
			index := getIndex(pageToInsert, orderedPages)
			orderedPages = slices.Insert(orderedPages, index, pageToInsert)
		}
		plays, miss := day5PagesMatchRules(rules, orderedPages)
		if !plays {
			println(plays, miss)
			panic("Failed...")
		}
		sum += orderedPages[lPage/2]
	}

	fmt.Println("Sum: ", sum)
}

func day5Level1() {
	rules, pageLists := day5Input()
	sum := 0
	for _, pages := range pageLists {
		if m, _ := day5PagesMatchRules(rules, pages); m {
			sum += pages[len(pages)/2]
		}
	}

	fmt.Println("Sum: ", sum)
}

func day5Input() (ruleSets []day5Rule, update [][]int) {
	z := bufio.NewScanner(os.Stdin)
	for z.Scan() {
		line := z.Text()
		if line == "" {
			break
		}

		f, _ := strconv.Atoi(line[0:2])
		s, _ := strconv.Atoi(line[3:])
		ruleSets = append(ruleSets, day5Rule{First: f, Second: s})
	}
	for z.Scan() {
		line := z.Text()
		pages := make([]int, 0)
		tokens := strings.Split(line, ",")
		for _, token := range tokens {
			i, err := strconv.Atoi(token)
			if err != nil {
				panic(err)
			}
			pages = append(pages, i)
		}
		update = append(update, pages)
	}

	return
}
