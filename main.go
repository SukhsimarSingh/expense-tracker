package main

import (
	"bufio"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

// defining the expense struct
type Expense struct {
	ID          int
	Date        string
	Description string
	Amount      int
}

func main() {

	// Add expense (DONE)
	// Update expense (DONE)
	// Delete expense (DONE)
	// View expense (DONE)
	// Expense summary (DONE)
	// Monthly expense summary (DONE)
	// Storing the data where? - In CSV file (DONE)

	filename := "Expenses.csv"

	// check if file exists
	if info, err := os.Stat(filename); errors.Is(err, os.ErrNotExist) || (err == nil && info.Size() == 0) {
		fmt.Println("File doesn't exist")

		// create the file in append mode (creates the file if it doesn't exist)
		file, err := os.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0644)
		if err != nil {
			log.Fatal(err)
		}
		defer file.Close()

		info, err := file.Stat()
		if err != nil {
			log.Fatal(err)
		}

		writer := csv.NewWriter(file)
		defer writer.Flush()

		// add headers
		if info.Size() == 0 {
			header := []string{"ID", "Date", "Description", "Amount"}
			if err := writer.Write(header); err != nil {
				log.Fatal(err)
			}
		}

		writer.Flush()

	}

	scanner := bufio.NewScanner(os.Stdin)

	if scanner.Scan() {

		reader := csv.NewReader(strings.NewReader(scanner.Text()))
		reader.Comma = ' '
		reader.LazyQuotes = true
		reader.TrimLeadingSpace = true

		args, err := reader.Read()
		if err != nil {
			fmt.Println("Error parsing input arguments:", err)
		}

		switch action := args[0]; action {
		case "add":

			// add --description "Expense 2" --amount 20
			if len(args) != 5 {
				fmt.Println("Usage: add --description <desctiption> --amount <amount>")
				return
			}

			// flag check
			descriptionFlag := args[1]
			amountFlag := args[3]

			if descriptionFlag != "--description" {
				fmt.Println("Description flag incorrect, use --description")
			} else if amountFlag != "--amount" {
				fmt.Println("Amount flag incorrect, use --amount")
			}

			// parsing the arguments for the flags
			description := args[2]
			amount, err := strconv.Atoi(args[4])
			if err != nil {
				log.Fatal(err)
			}

			// adding the expense
			addExpense(filename, description, amount)

		case "update":

			// update 1 --description "Updated Expense" --amount 20
			if len(args) != 6 {
				fmt.Println("Usage: update <expenseID> --description <desctiption> --amount <amount>")
				return
			}

			// flag check
			descriptionFlag := args[2]
			amountFlag := args[4]

			if descriptionFlag != "--description" {
				fmt.Println("Description flag incorrect, use --description")
			} else if amountFlag != "--amount" {
				fmt.Println("Amount flag incorrect, use --amount")
			}

			// parsing the arguments for the flags
			expenseID, err := strconv.Atoi(args[1])
			if err != nil {
				log.Fatal(err)
			}
			description := args[3]
			amount, err := strconv.Atoi(args[5])
			if err != nil {
				log.Fatal(err)
			}

			// adding the expense
			updateExpense(filename, expenseID, description, amount)

		case "delete":

			// delete 1
			if len(args) != 2 {
				fmt.Println("Usage: delete <expenseID>")
				return
			}

			// parsing the arguments for the flags
			expenseID, err := strconv.Atoi(args[1])
			if err != nil {
				log.Fatal(err)
			}

			// deleting the expense
			deleteExpense(filename, expenseID)

		case "list":

			// deleting the expense
			listExpenses(filename)

		case "summary":

			if len(args) > 1 && args[1] == "--month" {

				if len(args) < 3 {
					fmt.Println("Usage: summary --momth <month number>")
					return
				}

				monthNum, err := strconv.Atoi(args[2])
				if err != nil {
					log.Fatal(err)
				}

				month := time.Month(monthNum).String()

				if monthNum < 1 || monthNum > 12 {
					fmt.Println("Month must be between 1 and 12")
					return
				}

				monthlyExp := monthlyExpenses(filename, month)
				fmt.Printf("Total expenses for %v: %d\n", month, monthlyExp)

			} else {
				// expense summary
				totalExpenses := expenseSummary(filename)
				fmt.Println("Total expenses:", totalExpenses)

			}

		}

	}
}

// adding an expense
func addExpense(filename string, description string, amount int) {

	f, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	reader := csv.NewReader(f)
	var lastRow []string

	// var expenses []Expense

	for {

		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		// index, err := strconv.Atoi(row[0])
		// if err != nil {
		// 	log.Fatal(err)
		// }
		// amount, err := strconv.Atoi(row[2])
		// if err != nil {
		// 	log.Fatal(err)
		// }

		// expenses = append(expenses, Expense{ID: index, Description: row[1], Amount: amount})
		lastRow = row

	}

	header := []string{"ID", "Date", "Description", "Amount"}
	emptyFlag := false

	// checking if the last row is header itself meaning the file has no data
	if len(lastRow) == 0 || lastRow[0] == header[0] {
		fmt.Println("No expense added")
		emptyFlag = true
	}

	// open the csv file in append mode
	file, err := os.OpenFile(filename, os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	// create a writer
	writer := csv.NewWriter(file)
	defer writer.Flush()

	var newExpense Expense

	if emptyFlag {
		newExpense = Expense{
			ID:          0,
			Date:        time.Now().Format(time.DateOnly),
			Description: description,
			Amount:      amount,
		}
		fmt.Println("Expense Added with ID:", newExpense.ID)

	} else {
		// check the last entry
		// last := expenses[len(expenses)-1]

		lastId, err := strconv.Atoi(lastRow[0])
		if err != nil {
			log.Fatal(err)
		}

		newExpense = Expense{
			ID:          lastId + 1,
			Date:        time.Now().Format(time.DateOnly),
			Description: description,
			Amount:      amount,
		}
		fmt.Println("Expense Added with ID:", newExpense.ID)
	}

	row := []string{strconv.Itoa(newExpense.ID), newExpense.Date, newExpense.Description, strconv.Itoa(newExpense.Amount)}
	if err := writer.Write(row); err != nil {
		log.Fatal(err)
	}
	writer.Flush()

}

// updating an expense
func updateExpense(filename string, expenseID int, description string, amount int) {

	f, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	reader := csv.NewReader(f)
	var records [][]string

	// generate row slice (2d slice)
	for {

		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		// fmt.Println(row)

		records = append(records, row)

	}

	// update the value in the row slice
	for idx, row := range records {

		if row[0] == "ID" {
			continue
		}

		rowID, err := strconv.Atoi(row[0])
		if err != nil {
			log.Fatal(err)
		}
		if rowID == expenseID {
			records[idx][2] = description
			records[idx][3] = strconv.Itoa(amount)
		}

	}

	//overwrite the file
	newFile, err := os.Create(filename)
	if err != nil {
		log.Fatal(err)
	}

	writer := csv.NewWriter(newFile)
	defer writer.Flush()

	for _, record := range records {
		if err := writer.Write(record); err != nil {
			log.Fatal(err)
		}
	}

	writer.Flush()

}

// deleting an expense
func deleteExpense(filename string, expenseID int) {

	f, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	reader := csv.NewReader(f)
	var records [][]string

	// generate row slice (2d slice)
	for {

		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		// fmt.Println(row)

		records = append(records, row)

	}

	// delete the value in the row slice
	for idx, row := range records {

		if row[0] == "ID" {
			continue
		}

		rowID, err := strconv.Atoi(row[0])
		if err != nil {
			log.Fatal(err)
		}
		if rowID == expenseID {
			fmt.Printf("Removing expense %v\n", rowID)
			records = append(records[:idx], records[idx+1:]...)
		}

	}

	//overwrite the file
	newFile, err := os.Create(filename)
	if err != nil {
		log.Fatal(err)
	}

	writer := csv.NewWriter(newFile)
	defer writer.Flush()

	for _, record := range records {
		if err := writer.Write(record); err != nil {
			log.Fatal(err)
		}
	}

	writer.Flush()

}

// list expenses
func listExpenses(filename string) {

	file, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	reader := csv.NewReader(file)

	for {

		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		fmt.Println(row)
	}

}

// summary of expenses
func expenseSummary(filename string) int {

	file, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	reader := csv.NewReader(file)

	var sumExpense int

	for {

		row, err := reader.Read()
		if err == io.EOF {
			break
		}

		if row[0] == "ID" {
			continue
		}

		amt, err := strconv.Atoi(row[3])
		if err != nil {
			log.Fatal(err)
		}

		sumExpense += amt
	}

	return sumExpense
}

// monthly summary of expenses
func monthlyExpenses(filename string, month string) int {

	file, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	reader := csv.NewReader(file)

	var monthlyExpense int

	for {

		row, err := reader.Read()
		if err == io.EOF {
			break
		}

		if row[0] == "ID" {
			continue
		}

		amt, err := strconv.Atoi(row[3])
		if err != nil {
			log.Fatal(err)
		}

		parsedDate, err := time.Parse(time.DateOnly, row[1])
		if err != nil {
			log.Fatal(err)
		}

		if parsedDate.Month().String() == month {
			monthlyExpense += amt
		}

	}

	return monthlyExpense
}
