package main

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Transaction struct {
	ID       int
	Amount   float64
	Category string
	Date     time.Time
	Type     string // income or expenses
}

type BudgetTracker struct {
	transactions []Transaction
	nextID       int
}

type FinancialRecord interface {
	GetAmount() float64
	GetType() string
}

func (t Transaction) GetAmount() float64 {
	return t.Amount
}

func (t Transaction) GetType() string {
	return t.Type
}

func (bt *BudgetTracker) AddTransaction(amount float64, category, tType string) {
	newTransaction := Transaction{
		ID:       bt.nextID,
		Amount:   amount,
		Category: category,
		Date:     time.Now(),
		Type:     tType,
	}

	bt.transactions = append(bt.transactions, newTransaction)
	bt.nextID++
}

func (bt BudgetTracker) DisplayTransactions() {
	fmt.Println("ID\tAmount\tCategory\tDate\t\tType")
	for _, transaction := range bt.transactions {
		fmt.Printf("%d\t%.2f\t%s\t%s\t%s\n",
			transaction.ID, transaction.Amount,
			transaction.Category, transaction.Date.Format("2006-03-10"),
			transaction.Type)
	}
}

func (bt BudgetTracker) CalculateTotal(tType string) float64 {
	var total float64
	for _, transaction := range bt.transactions {
		if transaction.Type == tType {
			total += transaction.Amount
		}
	}
	return total
}

func (bt BudgetTracker) ToCSV(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}

	defer file.Close()

	writer := csv.NewWriter(file) // creating new csv file
	defer writer.Flush()          // flush is vert important to make sure that date is writen before the file is closed

	writer.Write([]string{"ID", "Amount", "Category", "Date", "Type"})

	for _, t := range bt.transactions {
		record := []string{
			strconv.Itoa(t.ID),
			fmt.Sprintf("%.2f", t.Amount),
			t.Category,
			t.Date.Format("2006-10-03"),
			t.Type,
		}
		writer.Write(record)
	}
	fmt.Println("Transactions saved to ", filename)
	return nil
}

func main() {
	bt := BudgetTracker{}

	for {
		fmt.Println("\n--- Personal Budget Tracker ---")
		fmt.Println("1. Add Transaction")
		fmt.Println("2. Display Transactions")
		fmt.Println("3. Show Total Income")
		fmt.Println("4. Show Total Expense")
		fmt.Println("5. Save Transactions to CSV")
		fmt.Println("6. Exit")
		fmt.Println("Choose an option: ")

		var choice int
		fmt.Scanln(&choice)

		switch choice {
		case 1:
			reader := bufio.NewReader(os.Stdin)

			fmt.Print("Enter amount: ")
			amountInput, err := reader.ReadString('\n')
			amountInput = strings.TrimSpace(amountInput)

			amount, err := strconv.ParseFloat(amountInput, 64)
			if err != nil {
				fmt.Print("invalid input")
				continue
			}

			fmt.Print("Enter category: ")
			category, _ := reader.ReadString('\n')
			category = strings.TrimSpace(category)

			fmt.Print("Enter type (income/expense): ")
			tType, _ := reader.ReadString('\n')
			tType = strings.TrimSpace(tType)

			bt.AddTransaction(amount, category, tType)
			fmt.Println("Transaction added!")

		case 2:
			bt.DisplayTransactions()

		case 3:
			fmt.Printf("Total income: %.2f", bt.CalculateTotal("income"))

		case 4:
			fmt.Printf("Total expense: %.2f", bt.CalculateTotal("expense"))

		case 5:
			var filename string
			fmt.Println("Enter filename: ")
			fmt.Scanln(&filename)

			if err := bt.ToCSV(filename); err != nil {
				fmt.Println("Error saving transactions: ", err)
			}

		case 6:
			fmt.Println("Exiting...")
			return

		default:
			fmt.Println("Invalid choice. Please try again.")
		}
	}
}
