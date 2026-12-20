package bank

import (
	"errors"
	"fmt"
)

// Transaction records one successful deposit or withdrawal.
type Transaction struct {
	Type   string // "deposit" or "withdraw"
	Amount float64
}

// BankAccount is one account with its transaction history (B1).
type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []Transaction
}

// NewBankAccount creates an account with a zero balance.
func NewBankAccount(number, holder string) *BankAccount {
	return &BankAccount{AccountNumber: number, HolderName: holder}
}

// Deposit adds money to the balance; the amount must be positive (B2, B5).
func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return errors.New("deposit amount must be greater than 0")
	}
	a.Balance += amount
	a.Transactions = append(a.Transactions, Transaction{Type: "deposit", Amount: amount})
	return nil
}

// Withdraw takes money from the balance; the amount must be positive
// and not more than the balance (B3, B5).
func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("withdraw amount must be greater than 0")
	}
	if amount > a.Balance {
		return fmt.Errorf("insufficient funds: balance %.2f, requested %.2f", a.Balance, amount)
	}
	a.Balance -= amount
	a.Transactions = append(a.Transactions, Transaction{Type: "withdraw", Amount: amount})
	return nil
}

// GetBalance returns the current balance (B4).
func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}
