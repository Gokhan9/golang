package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {

	// TODO: "Atoi" returns an error value
	// So, you should always check it.

	n, err := strconv.Atoi(os.Args[1])

	fmt.Println("Converted Number: ", n)
	fmt.Println("Returned error value: ", err)
}
