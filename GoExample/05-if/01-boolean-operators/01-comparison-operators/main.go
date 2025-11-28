package main

import "fmt"

func main() {

	speed := 100 // #1

	fast := speed >= 80
	slow := speed < 20

	fmt.Printf("fast's type is %T\n", fast)

	fmt.Printf("Going fast? %t\n", fast)
	fmt.Printf("Going slow? %t\n", slow)

	fmt.Printf("Is it 100 mph? %t\n", speed == 100)
	fmt.Printf("Is it not 100 mph? %t\n", speed != 100)
}
