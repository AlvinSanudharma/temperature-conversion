package temperature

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
