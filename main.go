package main

import "fmt"

func main() {
	var angka1, angka2, hasil float64
	var operator string
	var pembagi0 bool

	fmt.Println("KALKULATOR DENGAN OPERASI +,-,*,/ SEDERHANA SILAKAN MEMILIH OPERASI")
	fmt.Scan(&angka1)

	for operator != "=" {
		fmt.Scan(&operator)

		if !pembagi0 {

			if operator == "+" {
				hasil = hasil + angka1
				fmt.Scan(&angka2)
				angka1 = angka2

			} else if operator == "-" {
				hasil = hasil + angka1
				fmt.Scan(&angka2)
				angka1 = -angka2

			} else if operator == "*" {
				fmt.Scan(&angka2)
				angka1 = angka1 * angka2

			} else if operator == "/" {
				fmt.Scan(&angka2)
				if angka2 == 0 {
					fmt.Println("TIDAK ADA PEMBAGIAN 0")
					pembagi0 = true
				} else {
					angka1 = angka1 / angka2
				}
			}
		}
	}

	if !pembagi0 {
		hasil = hasil + angka1
		fmt.Print(hasil)
	}
}
