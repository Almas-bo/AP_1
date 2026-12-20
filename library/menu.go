package library

import (
	"bufio"
	"fmt"
	"strings"
)

// RunMenu runs the library console menu until the user chooses Back (L7).
func RunMenu(scanner *bufio.Scanner) {
	lib := NewLibrary()

	for {
		fmt.Println()
		fmt.Println("=== Library ===")
		fmt.Println("1. Add book  2. Borrow  3. Return  4. List available  0. Back")
		fmt.Print("> ")

		if !scanner.Scan() {
			return
		}

		switch strings.TrimSpace(scanner.Text()) {
		case "1":
			book := Book{
				ID:     readLine(scanner, "ID: "),
				Title:  readLine(scanner, "Title: "),
				Author: readLine(scanner, "Author: "),
			}
			if err := lib.AddBook(book); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added.")
			}
		case "2":
			if err := lib.BorrowBook(readLine(scanner, "ID: ")); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed.")
			}
		case "3":
			if err := lib.ReturnBook(readLine(scanner, "ID: ")); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned.")
			}
		case "4":
			books := lib.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books.")
			}
			for _, b := range books {
				fmt.Printf("[%s] %s by %s\n", b.ID, b.Title, b.Author)
			}
		case "0":
			return
		default:
			fmt.Println("Unknown option, try again.")
		}
	}
}

// readLine prints a prompt and returns the next trimmed input line.
func readLine(scanner *bufio.Scanner, prompt string) string {
	fmt.Print(prompt)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}
