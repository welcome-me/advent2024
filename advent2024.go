package main

import (
	"fmt"
	"time"
)

func main() {
	t := time.Now()
	day9Input()
	d := time.Now()
	fmt.Println(d.Sub(t))
}
