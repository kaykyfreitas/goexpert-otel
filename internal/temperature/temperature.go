package temperature

import "math"

type Converted struct {
	Celsius    float64
	Fahrenheit float64
	Kelvin     float64
}

func FromCelsius(celsius float64) Converted {
	return Converted{
		Celsius:    round2(celsius),
		Fahrenheit: round2(celsius*1.8 + 32),
		Kelvin:     round2(celsius + 273.15),
	}
}

func round2(value float64) float64 {
	return math.Round(value*100) / 100
}
