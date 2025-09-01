package main

import (
	"fmt"
	"time"
)

func main() {
	t := time.Now()
	day11Level1()
	day11Level2()
	d := time.Now()
	fmt.Println(d.Sub(t))
}
