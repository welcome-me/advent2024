package main

import (
	"fmt"
	"time"
)

func main() {
	t := time.Now()
	day9Level1()
	d := time.Now()
	fmt.Println(d.Sub(t))
}
