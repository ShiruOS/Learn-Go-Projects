package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func main() {
	var people int
	var bill, tipPercent, totalTip float64
	var input string

	fmt.Print("Enter the number of people:")
	fmt.Scan(&people)
	fmt.Print("Enter the total bill amount:")
	fmt.Scan(&bill)
	fmt.Print("Enter the percentage of tip:")
	fmt.Scan(&tipPercent)

	share := make([]float64, people)

	totalTip = bill * tipPercent / 100

	for i, _ := range share {
		for {
			fmt.Println("Enter * to autocomplete")
			fmt.Printf("Enter the Share of person %d: ", i+1)

			_, err := fmt.Scan(&input)

			if err != nil {
				fmt.Printf("Error:%v\n", err)
				fmt.Println("Try again...")
			}

			input = strings.TrimSpace(input)

			if input == "*" {
				break
			} else if Sum(share) == 100 {
				break
			} else if isNumeric(input) {
				share[i], err = strconv.ParseFloat(input, 64)

				if err != nil {
					fmt.Printf("Error:%v\n", err)
					fmt.Println("Try again...")
				}

				if Sum(share) > 100 {
					fmt.Println("Exceeding 100%")
					fmt.Println("Try again...")
				}
				break
			}
		}
		if input == "*" {
			break
		} else if Sum(share) == 100 {
			break
		}
	}
	fmt.Println(share)
	AutoComplete(&share)

	fmt.Printf("Total Tip is %v \n", totalTip)
	fmt.Printf("Total Amount is %v\n", bill+totalTip)
	for i := 0; i < people; i++ {
		fmt.Printf("Person %v has to pay: %.2f\n", i+1, ((bill + totalTip) * share[i] / 100))
	}
}

func Sum(s []float64) float64 {
	var sum float64
	for i := 0; i < len(s); i++ {
		sum += s[i]
	}
	return sum
}

func isNumeric(s string) bool {
	f, err := strconv.ParseFloat(s, 64)
	return err == nil && !math.IsNaN(f) && !math.IsInf(f, 0)
}

func AutoComplete(s *[]float64) {
	sh := *s
	n := Sum(sh)
	if n < 100 {

		n0s := 0
		for i, _ := range sh {
			if sh[i] == 0 {
				n0s++
			}
		}

		for i, _ := range sh {
			if sh[i] == 0 {
				sh[i] = (100.0 - n) / float64(n0s)
			}
		}
	}
	*s = sh
}
