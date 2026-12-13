package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	var f1Present, f2Present, both bool
	var c1, c2 string

	f1 := flag.String("file1", "", "Name of file 1")
	f2 := flag.String("file2", "", "Name of file 2")
	o := flag.String("op", "=", "Operations: \n= print content of both\n>append file1 to file2 \n>> Overwrite contents of file1 onto file2\n")

	flag.Parse()

	file1 := *f1
	file2 := *f2
	op := *o

	if len(file1) != 0 {
		b1, err := os.ReadFile(file1)
		if err != nil {
			fmt.Println(err.Error())
			os.Exit(1)
		}
		c1 = string(b1)

		f1Present = true
	}

	if len(file2) != 0 {
		b2, err := os.ReadFile(file2)
		if err != nil {
			fmt.Println(err.Error())
			os.Exit(1)
		}
		c2 = string(b2)

		f2Present = true
	}

	both = f1Present && f2Present

	switch op {
	case "=":
		if both {
			v := strings.Join([]string{c1, c2}, fmt.Sprintf("\n---------%s---------\n", file2))
			fmt.Print(v)
		} else if f1Present {
			fmt.Print(c1)
		} else if f2Present {
			fmt.Print(c2)
		}

	case ">":
		if both {
			b := []byte(strings.Join([]string{c1, c2}, ""))
			err := os.WriteFile(file2, b, 0644)
			if err != nil {
				fmt.Println(err.Error())
				os.Exit(1)
			}
			fmt.Println("Appending Succesful")
		} else {
			fmt.Println("Error:Both Files are needed to append")
			os.Exit(1)
		}

	case ">>":
		if both {
			b := []byte(c1)
			err := os.WriteFile(file2, b, 0644)
			if err != nil {
				fmt.Println(err.Error())
				os.Exit(1)
			}
			fmt.Println("Overwritting Succesful")
		} else {
			fmt.Println("Error:Both Files are needed to Overwrite file2")
			os.Exit(1)
		}

	default:
		fmt.Println("Error:Unknown Operation")
		os.Exit(1)
	}
}
