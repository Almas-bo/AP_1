package bank

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

// RunMenu runs the bank console menu until the user chooses Back (B6).
func RunMenu(scanner *bufio.Scanner) {
	account := NewBankAccount("KZ001", "Almas")

	for {
		fmt.Println()
		fmt.Printf("=== Bank (%s, %s) ===\n", account.AccountNumber, account.HolderName)
		fmt.Println("1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back")
		fmt.Print("> ")

		if !scanner.Scan() {
			return
		}

		switch strings.TrimSpace(scanner.Text()) {
		case "1":
			amount, err := readAmount(scanner)
			if err == nil {
				err = account.Deposit(amount)
			}
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Deposited %.2f.\n", amount)
			}
		case "2":
			amount, err := readAmount(scanner)
			if err == nil {
				err = account.Withdraw(amount)
			}
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Withdrew %.2f.\n", amount)
			}
		case "3":
			fmt.Printf("Balance: %.2f\n", account.GetBalance())
		case "4":
			if len(account.Transactions) == 0 {
				fmt.Println("No transactions yet.")
			}
			for i, t := range account.Transactions {
				fmt.Printf("%d. %-8s %10.2f\n", i+1, t.Type, t.Amount)
			}
		case "0":
			return
		default:
			fmt.Println("Unknown option, try again.")
		}
	}
}

// readAmount asks for an amount and parses it as a number.
func readAmount(scanner *bufio.Scanner) (float64, error) {
	fmt.Print("Amount: ")
	scanner.Scan()
	amount, err := strconv.ParseFloat(strings.TrimSpace(scanner.Text()), 64)
	if err != nil {
		return 0, fmt.Errorf("%q is not a number", scanner.Text())
	}
	return amount, nil
}
