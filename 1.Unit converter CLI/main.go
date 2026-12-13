package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode"
)

func main() {
	var v int
	var u, du string

	fmt.Println("Welcome To Unit converter CLI")
	fmt.Print("Enter your value with prefix(Eg: 100s for 100m and 100k for 100km)")
	err := Parser(&v, &u)

	if err != nil {
		fmt.Printf("Error: %v \n", err)
		return
	}

	fmt.Printf("Input Summary \n \tMagnitude: %v \n \tUnit: %v \n", v, u)

	fmt.Println("Enter the desired prefix")
	prifixes := []string{"T-10e9", "G-10e6", "K-10e3", "h-10e2", "da-10e1", "s-10e0", "d-10e-1", "c-10e-2", "m-10e-3", "u-10e-6", "n-10e-9", "p-10e-12"}
	PrintOptions(prifixes)

	fmt.Println("Enter the prefix(only letter)")
	err = In(&du)

	if err != nil {
		fmt.Printf("Error:%v \n", err)
		return
	}
	fmt.Printf("Desired Unit is %v \n", du)
	e, err := ChangeValue(u, du)
	if err != nil {
		fmt.Printf("Error:%v \n", err)
		return
	}
	fmt.Printf("%vx10^%v%v\n", v, e, du)
}

func PrintOptions(arr []string) {
	for _, ele := range arr {
		fmt.Println(ele)
	}
}

func In(a *string) error {
	in := bufio.NewReader(os.Stdin)
	input, err := in.ReadString('\n')
	if err != nil {
		*a = ""
		return err
	}
	input = strings.TrimSpace(input)
	*a = input
	return nil
}

func Parser(V *int, U *string) error {
	var value, unit, input string
	err := In(&input)

	if err != nil {
		*V = 0
		*U = ""
		return err
	}

	input = strings.TrimSpace(input)
	lenght := len(input)

	if lenght == 0 {
		*V = 0
		*U = ""
		return errors.New("No Input Detected")
	}

	for _, v := range input {
		sv := string(v)

		if unicode.IsLetter(v) {
			strs := []string{unit, sv}
			unit = strings.Join(strs, "")
		}
		if unicode.IsNumber(v) {
			strs := []string{value, sv}
			value = strings.Join(strs, "")
		}
	}

	if len(value) == 0 {
		*V = 0
		*U = ""
		return errors.New("No Magnitude detected")
	}
	mag, err := strconv.Atoi(value)

	if err != nil {
		*V = 0
		*U = ""
		return err
	}

	if len(unit) == 0 {
		*V = 0
		*U = ""
		return errors.New("No Unit detected")
	}

	*V = mag
	*U = unit

	return nil
}

func ChangeValue(have, want string) (int, error) {
	x, err1 := GetExpovalue(have)
	if err1 != nil {
		return 0, err1
	}
	y, err2 := GetExpovalue(want)
	if err2 != nil {
		return 0, err2
	}
	return x - y, nil
}

func GetExpovalue(u string) (int, error) {
	switch u {
	case "T":
		return 12, nil
	case "G":
		return 9, nil
	case "M":
		return 6, nil
	case "K", "k":
		return 3, nil
	case "h":
		return 2, nil
	case "da":
		return 1, nil
	case "s":
		return 0, nil
	case "d":
		return -1, nil
	case "c":
		return -2, nil
	case "m":
		return -3, nil
	case "u":
		return -6, nil
	case "n":
		return -9, nil
	case "p":
		return -12, nil
	default:
		return 0, errors.New("Unidentified Prefix")
	}
}
