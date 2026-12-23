package temperature

import "testing"

func TestFromCelsius(t *testing.T) {
	t.Parallel()

	got := FromCelsius(28.5)
	if got.Celsius != 28.5 {
		t.Fatalf("Celsius = %v, want 28.5", got.Celsius)
	}
	if got.Fahrenheit != 83.3 {
		t.Fatalf("Fahrenheit = %v, want 83.3", got.Fahrenheit)
	}
	if got.Kelvin != 301.65 {
		t.Fatalf("Kelvin = %v, want 301.65", got.Kelvin)
	}
}
