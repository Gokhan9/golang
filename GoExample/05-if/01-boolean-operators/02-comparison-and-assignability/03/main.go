package main

import "fmt"

func main() {
	speed := 100 // #1
	// speed := 10 // #2

	fast := speed >= 80
	slow := speed < 20

	fmt.Printf("going fast? %t\n", fast)
	fmt.Printf("going slow? %t\n", slow)

	fmt.Printf("is it 100 mph? %t\n", speed == 100)
	fmt.Printf("is not 100 mph? %t\n", speed != 100)

	// ---------------------------------------------

	// #3
	speedB := 150.5
	faster := speedB > 100 // ok: untyped

	fmt.Printf("is the other car going faster? %t\n", faster)

	// ERROR: Type Mismatch
	// faster = speedB > speed

	faster = speedB > float64(speed)
	fmt.Printf("is the other car going fast? %t\n", faster)
}
