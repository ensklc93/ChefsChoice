package units

import (
	"math"
	"testing"
)

func TestConvert(t *testing.T) {
	const tolerance = 1e-9

	almostEqual := func(a, b float64) bool {
		return math.Abs(a-b) <= tolerance
	}

	tests := []struct {
		name   string
		amount float64
		from   Unit
		to     Unit
		want   float64
	}{
		{"kg_to_gram", 1, Kilogram, Gram, 1000},
		{"g_to_kg", 250, Gram, Kilogram, 0.25},
		{"cup_to_ml", 2, Cup, Milliliter, 480},
		{"tsp_to_tbsp", 3, Teaspoon, Tablespoon, 1},
		{"l_to_cup", 1.5, Liter, Cup, 6.25},
		{"g_to_g", 7, Gram, Gram, 7},
		{"c_to_f", 180, Celsius, Fahrenheit, 356},
		{"c_to_c", 180, Celsius, Celsius, 180},
		{"f_to_c", 350, Fahrenheit, Celsius, 176.66666666666666},
		{"minusC_to_f", -10, Celsius, Fahrenheit, 14},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Convert(tt.amount, tt.from, tt.to)

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !almostEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestConvertErrors(t *testing.T) {

	tests := []struct {
		name   string
		amount float64
		from   Unit
		to     Unit
	}{
		{"mass_to_volume", 1, Gram, Milliliter},
		{"negative_amount", -1, Gram, Kilogram},
		{"convert_from_unknown_unit", 1, UnitUnknown, Gram},
		{"convert_to_unknown_unit", 1, Kilogram, UnitUnknown},
		{"c_to_g", 100, Celsius, Gram},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			_, err := Convert(tt.amount, tt.from, tt.to)

			if err == nil {
				t.Error("Expected an error got nil instead")
			}

		})
	}
}

func TestParseUnit(t *testing.T) {

	tests := []struct {
		name    string
		input   string
		want    Unit
		wantErr bool
	}{
		{"Kilogram", " KG ", Kilogram, false},
		{"Gram", "g ", Gram, false},
		{"Gram wrong written", "GraM ", UnitUnknown, true},
		{"Oz unit unknown", "oz ", UnitUnknown, true},
		{"Cup", "Cup", Cup, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseUnit(tt.input)

			if got != tt.want {
				t.Errorf("Got %v, want %v", got, tt.want)
			}

			if tt.wantErr && err == nil {
				t.Error("Expected an error but got nil instead")
			}

			if !tt.wantErr && err != nil {
				t.Errorf("unexpected error: %v", err)

			}
		})
	}
}
