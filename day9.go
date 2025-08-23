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

func (d day9diskMap) printCheckSum() {
	checkSum := 0
	for i, b := range d {
		if !b.isFreeSpace() {
			checkSum += b.FileId * i
		}
	}

	fmt.Println("Checksum: ", checkSum)
}

func day9Level2() {
	fragDisk := day9Input()

	alreadyChecked := make(map[int]bool)
	fileStartIndex := len(fragDisk) - 1
	for fileStartIndex > 0 { // if we are the first block, free space won't exist before us
		// skip free space
		for ; fileStartIndex > 0 && fragDisk[fileStartIndex].isFreeSpace(); fileStartIndex-- {
		}
		fileId := fragDisk[fileStartIndex].FileId
		fileLen := 1
		// get length of this file
		for ; fileStartIndex-fileLen >= 0 && fragDisk[fileStartIndex-fileLen].FileId == fileId; fileLen++ {
		}
		fileStartIndex = fileStartIndex - fileLen + 1
		_, wasChecked := alreadyChecked[fileId]
		if wasChecked {
			fileStartIndex--
			continue
		}
		alreadyChecked[fileId] = true
		// find first empty block that will fit this file
		continguousEmpties := 0
		emptyStartIndex := 0
		for emptyStartIndex+continguousEmpties <= fileStartIndex {
			if fragDisk[emptyStartIndex+continguousEmpties].isFreeSpace() {
				continguousEmpties++
				if continguousEmpties == fileLen {
					break
				}
			} else {
				emptyStartIndex += continguousEmpties + 1
				continguousEmpties = 0
			}
		}

		if continguousEmpties == fileLen {
			fileBlocks := make([]day9diskBlock, fileLen)
			// backup our file
			copy(fileBlocks, fragDisk[fileStartIndex:fileStartIndex+fileLen])
			// overwrite file with blank space
			copy(fragDisk[fileStartIndex:fileStartIndex+fileLen], fragDisk[emptyStartIndex:emptyStartIndex+fileLen])
			// copy file to blank space
			copy(fragDisk[emptyStartIndex:emptyStartIndex+fileLen], fileBlocks)
		}
	}

	fragDisk.printCheckSum()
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

	//fmt.Println(fragDisk)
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
