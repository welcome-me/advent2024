package main

import (
	"bufio"
	"fmt"
	"os"
)

type day9diskBlock struct {
	// FileId -1 if free space
	FileId int
}

func (d *day9diskBlock) isFreeSpace() bool {
	return d.FileId == -1
}

type day9diskMap []day9diskBlock

func (d day9diskMap) lastFileIndex() int {
	for i := len(d) - 1; i >= 0; i-- {
		if !d[i].isFreeSpace() {
			return i
		}
	}
	return -1
}

func (d *day9diskMap) printCheckSum() {
	checkSum := 0
	for i, b := range *d {
		if !b.isFreeSpace() {
			checkSum += b.FileId * i
		}
	}

	fmt.Println("Checksum: ", checkSum)
}

func day9Level1() {
	fragDisk := day9Input()

	for blockInd, block := range fragDisk {
		lastFileInd := fragDisk.lastFileIndex()
		if lastFileInd == blockInd {
			break
		}
		if block.isFreeSpace() {
			fragDisk[blockInd] = fragDisk[lastFileInd]
			fragDisk[lastFileInd].FileId = -1
		}
	}

	fmt.Println(fragDisk)
	fragDisk.printCheckSum()
}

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
