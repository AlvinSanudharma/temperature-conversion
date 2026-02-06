package main

import "fmt"

func main() {
	for {
		var celsius float64
		var choice int

		fmt.Println("======================")
		fmt.Println("APLIKASI KONVERSI SUHU")
		fmt.Println("======================")

		fmt.Print("Masukan suhu dalam celsius: ")
		fmt.Scanln(&celsius)

		fmt.Println("1. Fahrenheit")
		fmt.Println("2. Reamur")
		fmt.Println("3. Kelvin")

		fmt.Print("Pilih konversi ke (1/2/3): ")
		fmt.Scanln(&choice)
	}
}
