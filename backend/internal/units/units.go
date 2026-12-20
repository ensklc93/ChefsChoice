package units

import (
	"errors"
	"fmt"
	"strings"
)

type Unit int
type Category int

const (
	UnitUnknown Unit = iota
	Gram
	Kilogram
	Milliliter
	Liter
	Teaspoon
	Tablespoon
	Cup
	Celsius
	Fahrenheit
)

const (
	CategoryUnknown Category = iota
	Mass
	Volume
	Temperature
)

func ParseUnit(s string) (Unit, error) {

	processedUnitStrings := strings.TrimSpace(strings.ToLower(s))

	switch processedUnitStrings {
	case "g":
		return Gram, nil
	case "kg":
		return Kilogram, nil
	case "ml":
		return Milliliter, nil
	case "l":
		return Liter, nil
	case "tsp":
		return Teaspoon, nil
	case "tbsp":
		return Tablespoon, nil
	case "cup":
		return Cup, nil
	case "c":
		return Celsius, nil
	case "f":
		return Fahrenheit, nil
	default:
		return UnitUnknown, fmt.Errorf("unknown unit %q", processedUnitStrings)
	}
}

func CategoryOf(u Unit) Category {

	switch u {
	case Gram:
		return Mass
	case Kilogram:
		return Mass
	case Milliliter:
		return Volume
	case Liter:
		return Volume
	case Teaspoon:
		return Volume
	case Tablespoon:
		return Volume
	case Cup:
		return Volume
	case Celsius:
		return Temperature
	case Fahrenheit:
		return Temperature
	default:
		return CategoryUnknown
	}
}

func Convert(amount float64, from, to Unit) (float64, error) {

	categoryFrom := CategoryOf(from)
	categoryTo := CategoryOf(to)

	if categoryFrom != categoryTo {
		return 0, errors.New("unit categories are not matching")
	}

	if categoryFrom == CategoryUnknown {
		return 0, errors.New("converting to and/or from an unknown category")
	}

	if amount < 0 && categoryFrom != Temperature {
		return 0, errors.New("amount can't be a negative value for mass and volume conversion")
	}

	switch categoryFrom {
	case Mass:
		gramConversion := map[Unit]float64{
			Gram:     1,
			Kilogram: 1000,
		}

		return (gramConversion[from] * amount) / gramConversion[to], nil

	case Volume:
		milliliterConversion := map[Unit]float64{
			Milliliter: 1,
			Liter:      1000,
			Teaspoon:   5,
			Tablespoon: 15,
			Cup:        240,
		}

		return (milliliterConversion[from] * amount) / milliliterConversion[to], nil

	case Temperature:

		switch from {
		case to:
			return amount, nil
		case Celsius:
			return (amount * 9 / 5) + 32, nil
		case Fahrenheit:
			return (amount - 32) * 5 / 9, nil
		default:
			return 0, fmt.Errorf("cannot convert %v to %v", from, to)
		}

	default:
		return 0, fmt.Errorf("cannot convert %v to %v", from, to)

	}
}

func (u Unit) String() string {

	switch u {
	case Gram:
		return "g"
	case Kilogram:
		return "kg"
	case Milliliter:
		return "ml"
	case Liter:
		return "l"
	case Teaspoon:
		return "tsp"
	case Tablespoon:
		return "tbsp"
	case Cup:
		return "cup"
	case Celsius:
		return "c"
	case Fahrenheit:
		return "f"
	default:
		return "unknown unit"
	}
}
