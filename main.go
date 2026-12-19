package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/Shaashlik08/Advanced-programming-assignment1/bank"
	"github.com/Shaashlik08/Advanced-programming-assignment1/company"
	"github.com/Shaashlik08/Advanced-programming-assignment1/library"
	"github.com/Shaashlik08/Advanced-programming-assignment1/shapes"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\n1. Library 2. Shapes 3. Company 4. Bank 0. Exit")
		fmt.Print("> ")
		if !sc.Scan() {
			return
		}

		switch strings.TrimSpace(sc.Text()) {
		case "1":
			library.RunMenu(sc)
		case "2":
			shapes.RunMenu()
		case "3":
			company.RunMenu()
		case "4":
			bank.RunMenu(sc)
		case "0":
			return
		default:
			fmt.Println("Unknown option.")
		}
	}
}
