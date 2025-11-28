package main

func main() {
	var speed int
	// speed = "100" // not ok

	var running bool
	// running = 50 // not ok

	var force float64
	// speed = force // not ok

	_, _, _ = speed, running, force
}
