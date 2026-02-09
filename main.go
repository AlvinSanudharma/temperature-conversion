package main

import "fmt"

func PrintApplicationHeader() {
	fmt.Println("======================")
	fmt.Println("APLIKASI KONVERSI SUHU")
	fmt.Println("======================")
}

func CelsiusToFahrenheit(celsius float64) float64 {
	var fahreinheit float64 = (celsius * 9 / 5) + 32

	return fahreinheit
}

func CelsiusToReamur(celsius float64) float64 {
	var reamur float64 = celsius * 4 / 5

	return reamur
}

func CelsiusToKelvin(celsius float64) float64 {
	var kelvin float64 = celsius + 273.15

	return kelvin
}

func main() {
	for {
		var celsius float64
		var choice int
		var again string

		// TODO: Print app header
		PrintApplicationHeader()

		fmt.Print("Masukan suhu dalam celsius: ")
		fmt.Scanln(&celsius)

		fmt.Println()
		fmt.Println("1. Fahrenheit")
		fmt.Println("2. Reamur")
		fmt.Println("3. Kelvin")
		fmt.Println()

		fmt.Print("Pilih konversi ke (1/2/3): ")
		fmt.Scanln(&choice)

		switch choice {
		case 1:
			var fahreinheit float64 = CelsiusToFahrenheit(celsius)

			fmt.Println()
			fmt.Println("Suhu dalam Fahrenheit : ", fahreinheit)
			fmt.Println()

		case 2:
			var reamur float64 = CelsiusToReamur(celsius)

			fmt.Println()
			fmt.Println("Suhu dalam Reamur : ", reamur)
			fmt.Println()

		case 3:
			var kelvin float64 = CelsiusToKelvin(celsius)

			fmt.Println()
			fmt.Println("Suhu dalam Kelvin : ", kelvin)
			fmt.Println()

		}

		fmt.Print("Ingin melakukan konversi lagi? (y/n) : ")
		fmt.Scanln(&again)
		fmt.Println()

		if again == "n" {
			fmt.Println("Terima kasih telah menggunakan aplikasi konversi suhu.")
			fmt.Println()

			break
		}

	}
}
