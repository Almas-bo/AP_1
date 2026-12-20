package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/username/assignment1/bank"
	"github.com/username/assignment1/company"
	"github.com/username/assignment1/library"
	"github.com/username/assignment1/shapes"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println()
		fmt.Println("=== Assignment 1 ===")
		fmt.Println("1. Library  2. Shapes  3. Company  4. Bank  0. Exit")
		fmt.Print("> ")

		if !scanner.Scan() {
			return
		}

		switch strings.TrimSpace(scanner.Text()) {
		case "1":
			library.RunMenu(scanner)
		case "2":
			shapes.RunDemo()
		case "3":
			company.RunDemo()
		case "4":
			bank.RunMenu(scanner)
		case "0":
			fmt.Println("Bye!")
			return
		default:
			fmt.Println("Unknown option, try again.")
		}
	}
}
