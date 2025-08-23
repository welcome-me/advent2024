package main

import (
	"bufio"
	"os"
)

type day9diskBlock struct {
	// FileId -1 if free space
	FileId int
}

type day9diskMap []day9diskBlock

func day9Input() day9diskMap {
	scanner := bufio.NewScanner(os.Stdin)
	dMap := make(day9diskMap, 0)

	lastFileId := 0
	isFilePos := false
	for scanner.Scan() {
		bytes := scanner.Bytes()
		for _, b := range bytes {
			isFilePos = !isFilePos
			length := int(b - '0')
			for ii := 0; ii < length; ii++ {
				if isFilePos {
					dMap = append(dMap, day9diskBlock{FileId: lastFileId})
				} else {
					dMap = append(dMap, day9diskBlock{FileId: -1})
				}
			}
			if isFilePos {
				lastFileId++
			}
		}
	}

	return dMap
}
