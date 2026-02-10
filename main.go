package main

import (
	"fmt"

	"waterbill/waterbill"

	"github.com/fatih/color"
)

func main() {

	usage, err := waterbill.WaterUsage(100, 123.456)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	cost, err := waterbill.WaterCost(usage, 21.789)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	err = waterbill.ApplyPenalty(&cost, 5)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Printf("Usage: %8.2f m³\n", usage)
	fmt.Printf("Cost:  %8.3f RUB\n", cost)

	report, err := waterbill.FormatReport("Ivan Ivanov", usage, cost)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	color.Green("\n%s\n", report)
}
