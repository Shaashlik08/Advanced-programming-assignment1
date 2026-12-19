package bank

import (
	"bufio"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type Transaction struct {
	Type   string
	Amount float64
}

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []Transaction
}

func NewBankAccount(number, holder string) *BankAccount {
	return &BankAccount{AccountNumber: number, HolderName: holder}
}

func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return errors.New("deposit must be greater than 0")
	}
	a.Balance += amount
	a.Transactions = append(a.Transactions, Transaction{"deposit", amount})
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("withdrawal must be greater than 0")
	}
	if amount > a.Balance {
		return fmt.Errorf("not enough money, balance is %.2f", a.Balance)
	}
	a.Balance -= amount
	a.Transactions = append(a.Transactions, Transaction{"withdrawal", amount})
	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

func readAmount(sc *bufio.Scanner) (float64, bool) {
	fmt.Print("Amount: ")
	sc.Scan()
	amount, err := strconv.ParseFloat(strings.TrimSpace(sc.Text()), 64)
	if err != nil {
		fmt.Println("Error: please enter a number")
		return 0, false
	}
	return amount, true
}

func RunMenu(sc *bufio.Scanner) {
	fmt.Print("\nAccount holder name: ")
	sc.Scan()
	acc := NewBankAccount("1001", strings.TrimSpace(sc.Text()))

	for {
		fmt.Println("\n=== Bank ===")
		fmt.Println("1. Deposit 2. Withdraw 3. Balance 4. History 0. Back")
		fmt.Print("> ")
		if !sc.Scan() {
			return
		}

		switch strings.TrimSpace(sc.Text()) {
		case "1":
			if amount, ok := readAmount(sc); ok {
				if err := acc.Deposit(amount); err != nil {
					fmt.Println("Error:", err)
				} else {
					fmt.Println("Deposited.")
				}
			}
		case "2":
			if amount, ok := readAmount(sc); ok {
				if err := acc.Withdraw(amount); err != nil {
					fmt.Println("Error:", err)
				} else {
					fmt.Println("Withdrawn.")
				}
			}
		case "3":
			fmt.Printf("Balance: %.2f\n", acc.GetBalance())
		case "4":
			if len(acc.Transactions) == 0 {
				fmt.Println("No transactions yet.")
			}
			for i, t := range acc.Transactions {
				fmt.Printf("%d. %s %.2f\n", i+1, t.Type, t.Amount)
			}
		case "0":
			return
		default:
			fmt.Println("Unknown option.")
		}
	}
}
