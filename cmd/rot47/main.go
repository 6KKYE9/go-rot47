package main

import (
	"bufio"
	"fmt"
	"os"

	"rot47"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		fmt.Println(rot47.ROT47(sc.Text()))
	}
}
