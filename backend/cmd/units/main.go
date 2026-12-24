package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/ensklc93/ChefsChoice/backend/internal/units"
)

func main() {
	err := run(os.Args)

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	const usage = "usage: units convert <amount> <from> <to> | units list"

	if len(args) < 2 {
		return errors.New(usage)
	}

	switch args[1] {
	case "convert":

		if len(args) != 5 {
			return errors.New(usage)
		}

		amount, err := strconv.ParseFloat(args[2], 64)

		if err != nil {
			return fmt.Errorf("error: invalid amount %q", args[2])
		}

		from, err := units.ParseUnit(args[3])

		if err != nil {
			return fmt.Errorf("error: %s", err)
		}
		to, err := units.ParseUnit(args[4])

		if err != nil {
			return fmt.Errorf("error: %s", err)
		}

		result, err := units.Convert(amount, from, to)

		if err != nil {
			return fmt.Errorf("error: %s", err)
		}

		fmt.Printf("%.2f %s = %.2f %s\n", amount, from, result, to)

	case "list":
		if len(args) != 2 {
			return errors.New(usage)
		}

		fmt.Println("mass:          g kg")
		fmt.Println("volume:        ml l tsp tbsp cup")
		fmt.Println("temperature:   c f")
	default:
		return errors.New(usage)
	}
	return nil
}
