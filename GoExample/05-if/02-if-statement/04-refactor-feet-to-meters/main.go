package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// TODO: Program hatalı veya eksik kullanım durumunda bu yazıyı gösterecek.
const usage = `
Feet to Meters
--------------
This program converts feet into meters.

Usage:
feet [feetsToConvert]`

func main() {

	// * Komut satırında bir sayı verilmemişse (feet 10 gibi). Kullanım mesajını gösteriyor. "return" ile programı sonlandırıyor
	if len(os.Args) < 2 {
		fmt.Println(strings.TrimSpace(usage))

		// ALTERNATIVE:
		// fmt.Println("Please tell me a value in feet")

		return
	}

	arg := os.Args[1] // todo: Kullanıcı feet 12.5 yazdıysa: arg = "12.5"

	feet, _ := strconv.ParseFloat(arg, 64) // todo: _ hata dönüşü (şimdilik kullanılmıyor)

	meters := feet * 0.3048

	fmt.Printf("%g feet is %g meters.\n", feet, meters)
}
