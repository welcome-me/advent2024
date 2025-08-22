package main

import (
	"fmt"
	"sort"
)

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
