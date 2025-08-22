package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

func main() {
	day6Level1and2()
}

func day6PrintLoop(in []string, visits map[day6GridPos]bool, obstaclePosition day6GridPos, startPos day6GridPos, startDirection day6GuardDirection) {
	for rowIndex, row := range in {
		for colIndex, col := range row {
			_, visited := visits[day6GridPos{rowIndex, colIndex}]
			switch {
			case rowIndex == startPos.Row && colIndex == startPos.Col:
				switch {
				case startDirection.ChangeX == -1:
					fmt.Print("L")
				case startDirection.ChangeX == 1:
					fmt.Print("R")
				case startDirection.ChangeY == -1:
					fmt.Print("U")
				case startDirection.ChangeY == 1:
					fmt.Print("D")
				}
			case visited:
				fmt.Print("o")
			case obstaclePosition.Row == rowIndex && obstaclePosition.Col == colIndex:
				fmt.Print("?")
			case col == '^':
				fmt.Print(".")
			default:
				fmt.Print(string(col))
			}
		}
		fmt.Println()
	}
	fmt.Println()
}

func day6Level1and2() {
	in := day6Input()

	guardPos := day6GridPos{}
	for rIndex, r := range in {
		for cIndex, c := range r {
			if c == '^' {
				guardPos = day6GridPos{rIndex, cIndex}
			}
		}
	}

	guardDirection := (&day6GuardDirection{}).NextDirection()
	distinctMoves := make(map[day6GridPos]bool)
	distinctMoves[guardPos] = true
	newObstaclePositions := make(map[day6GridPos]bool)

	type positionWithVector struct {
		Pos       day6GridPos
		Direction day6GuardDirection
	}

	for {
		nextPos := guardPos.NextPosition(guardDirection)
		_, positionAlreadyVisited := distinctMoves[nextPos]
		if nextPos.Row < 0 || nextPos.Row == len(in) || nextPos.Col < 0 || nextPos.Col == len(in[0]) {
			break
		} else if in[nextPos.Row][nextPos.Col] == '#' {
			guardDirection = guardDirection.NextDirection()
			continue
		} else if len(distinctMoves) > 1 && !positionAlreadyVisited {
			// let's create an obstacle at the new position and see if it creates a loop
			obstaclePos := nextPos
			loopDirection := guardDirection.NextDirection()
			curPosition := guardPos
			visited := make(map[day6GridPos]bool)
			positionVectors := make(map[positionWithVector]bool)

			for {
				curPosition = curPosition.NextPosition(loopDirection)

				if curPosition.Row < 0 || curPosition.Row == len(in) || curPosition.Col < 0 || curPosition.Col == len(in[0]) {
					break
				} else if in[curPosition.Row][curPosition.Col] == '#' || curPosition == obstaclePos {
					curPosition = curPosition.PrevPosition(loopDirection)
					loopDirection = loopDirection.NextDirection()
				} else if _, ok := positionVectors[positionWithVector{curPosition, loopDirection}]; ok {
					newObstaclePositions[obstaclePos] = true
					break
				} else {
					visited[curPosition] = true
					positionVectors[positionWithVector{curPosition, loopDirection}] = true
				}
			}
		}
		guardPos = nextPos
		distinctMoves[nextPos] = true
	}

	fmt.Println("Positions Visited: ", len(distinctMoves))
	fmt.Println("Obstacle Count: ", len(newObstaclePositions))
}

func day6Input() []string {
	scanner := bufio.NewScanner(os.Stdin)
	rows := make([]string, 0)
	for scanner.Scan() {
		rows = append(rows, scanner.Text())
	}
	return rows
}

// NextDirection Change the guards direction by one turn. If given an unitialized guard direction, we initialize it.
func (d day6GuardDirection) NextDirection() day6GuardDirection {
	switch {
	case d.ChangeX == 0 && d.ChangeY == -1:
		return day6GuardDirection{1, 0}
	case d.ChangeX == 1 && d.ChangeY == 0:
		return day6GuardDirection{0, 1}
	case d.ChangeX == 0 && d.ChangeY == 1:
		return day6GuardDirection{-1, 0}
	case d.ChangeX == -1 && d.ChangeY == 0 || d.ChangeX == 0 && d.ChangeY == 0:
		return day6GuardDirection{0, -1}
	default:
		panic("invalid combination for x and y")
	}
}

type day6GuardDirection struct {
	ChangeX, ChangeY int
}

func (g day6GridPos) NextPosition(d day6GuardDirection) day6GridPos {
	return day6GridPos{Col: g.Col + d.ChangeX, Row: g.Row + d.ChangeY}
}

func (g day6GridPos) PrevPosition(d day6GuardDirection) day6GridPos {
	return day6GridPos{Col: g.Col - d.ChangeX, Row: g.Row - d.ChangeY}
}

type day6GridPos struct {
	Row, Col int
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

type day5Rule struct {
	First, Second int
}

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
