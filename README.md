# CLI Expense Tracker

A CLI expense tracker written in Go that includes commands such as add, list, delete, and summarize
the expenses from the terminal. Data is stored in a local JSON file.

## Requirements

- Go 1.21 or later

## Installation

```
git clone https://github.com/grogu-sudo/CLI-expense-tracker-.git
cd CLI-expense-tracker-
go build -o expense-tracker
```

## Usage

Add an expense:

```
./expense-tracker add --description "Lunch" --amount 20
# Expense added successfully (ID: 1)
```

List all expenses:

```
./expense-tracker list
# ID  Date        Description  Amount
# 1   2024-08-06  Lunch        $20
```

Show the total:

```
./expense-tracker summary
# Total expenses: $20
```

Show the total for a month of the current year:

```
./expense-tracker summary --month 8
# Total expenses for August: $20
```

Delete an expense:

```
./expense-tracker delete --id 1
# Expense deleted successfully
```

## Data storage

Expenses are saved to `expenses.json` in the directory you run the program from.

## Project structure

- `main.go`: entry point
- `command.go`: subcommand and flag parsing
- `expense.go`: expense logic (add, list, delete, summary)
- `storage.go`: JSON load and save

## Learning notes

Built to practice Go: the `flag` package, slices, generics, and file I/O.
