package main

import (
	"fmt"
	"strconv"
)

func main() {
	if n, err := strconv.Atoi("42"); err == nil {
		// "n" and "err" are avaiable here.
		fmt.Println("There was no err, n is", n)
	}

	// ! "n" and "err" not available here.

}
