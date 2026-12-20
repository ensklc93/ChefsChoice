package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/ensklc93/ChefsChoice/backend/internal/units"
)

func main() {

	const usage = "usage: units convert <amount> <from> <to> | units list"

	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(1)
	}

	switch os.Args[1] {
	case "convert":

		if len(os.Args) != 5 {
			fmt.Fprintln(os.Stderr, usage)
			os.Exit(1)
		}

		amount, err := strconv.ParseFloat(os.Args[2], 64)

		if err != nil {
			fmt.Fprintf(os.Stderr, "error: invalid amount %q\n", os.Args[2])
			os.Exit(1)
		}

		from, err := units.ParseUnit(os.Args[3])

		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		to, err := units.ParseUnit(os.Args[4])

		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}

		result, err := units.Convert(amount, from, to)

		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}

		fmt.Printf("%.2f %s = %.2f %s\n", amount, from, result, to)

	case "list":
		if len(os.Args) != 2 {
			fmt.Fprintln(os.Stderr, usage)
			os.Exit(1)
		}
		fmt.Println("mass:          g kg")
		fmt.Println("volume:        ml l tsp tbsp cup")
		fmt.Println("temperature:   c f")
	default:
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(1)
	}

}
