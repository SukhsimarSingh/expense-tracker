## Expense Tracker CLI

This application allows you to add, update, delete expenses using the terminal. It also can generate overall expense summary (total of all the expenses) and also monthly expense summary (total of all the expenses for a particular month)

- Run the application using ``` go run .```
- To add an Expense ``` add --description "Expense 2" --amount 20```
An expense gets added in a CSV file which is the `Expense.csv` file
- To update an Expense ``` update 1 --description "Updated Expense" --amount 20``
The expense with ID=1 gets updated with the new description and amount
- To delete an Expense ``` delete 1```
The expense with the ID=1 gets deleted
- To view overall expense summary ``` summary```
The totals of all the expenses gets listed
- To view overall expense summary for a particular month ``` summary --month 12```
The totals of all the expenses gets listed for the month of December

Project URL - https://roadmap.sh/projects/expense-tracker

Written in Go