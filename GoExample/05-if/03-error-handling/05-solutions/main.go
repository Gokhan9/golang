package main

import (
	"fmt"     // Ekrana çıktı vermek için formatlı yazdırma paketini içe aktarır
	"os"      // Komut satırı argümanlarını almak için kullanılır
	"strconv" // String → sayı dönüşümleri için gerekli paket
	"strings" // Metin işleme fonksiyonları için kullanılır
)

const usage = `
Feet to Meters
--------------
This program converts feet into meters.

Usage:
feet [feetToConvert]` //TODO: Kullanım metni, kullanıcı argüman vermezse gösterilir

func main() {

	if len(os.Args) < 2 { // Argüman sayısı 2'den azsa kullanıcı değer girmemiş demektir
		fmt.Println(strings.TrimSpace(usage)) // Kullanım metnini baştaki boşlukları kırparak gösterir
		return                                // Programı sonlandırır
	}

	arg := os.Args[1] //TODO: Kullanıcının girdiği ilk argümanı(arg) alır

	feet, err := strconv.ParseFloat(arg, 64) //TODO: Argümanı(arg) float64 tipine dönüştürmeye çalışır
	if err != nil {                          // Eğer hata varsa sayı değildir
		fmt.Printf("error: '%s' is not a number.\n", arg) // Hata mesajı yazdırır
		return
	}

	meters := feet * 0.3048 //TODO: Feet → metre dönüşümü (1 feet = 0.3048 metre)

	fmt.Printf("%g feet is %g meters.\n", feet, meters)

	/*
		* %g : float türündeki sayıları yazdırmak için kullanılır.

			fmt.Printf("%g", 3.14000)
			Çıktı: 3.14 -> (Gereksiz sıfırları atar.)

			fmt.Printf("%g", 123456789.0)
			Çıktı: 1.23456789e+08 -> (Sayı çok büyükse otomatik olarak bilimsel gösterime geçer.)

			fmt.Printf("%f", 3.14000)
			Çıktı: 3.140000 -> (gereksiz sıfırlarla)
	*/
}
