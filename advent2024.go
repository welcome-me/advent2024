package main

import (
	"fmt"
	"time"
)

func main() {
	t := time.Now()
	day8Level2()
	d := time.Now()
	fmt.Println(d.Sub(t))
}
