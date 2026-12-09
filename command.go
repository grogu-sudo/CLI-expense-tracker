package main

import(
	"fmt"
	"errors"
	"flag"


)


func runCommand(expenses *Expenses, args []string) (bool, error){

	if len(args) < 1{
		return false, errors.New("No command requested")
	}

	switch args[0]{
		case "add":
			cmd := flag.NewFlagSet("add", flag.ExitOnError)
			description := cmd.String("description", "", "Expense description")
			amount := cmd.Int("amount",-1, "Expense amount")

			cmd.Parse(args[1:])


			if *description == ""{
				return false, errors.New("Description not found")

			}

			if *amount <= -1{
				return false, errors.New("amount not found")
			}

			expenses.add(*description, *amount)
			return true, nil

		case "list":
			expenses.list()
			return false, nil

		case "summary":
			cmd := flag.NewFlagSet("summary", flag.ExitOnError)

			month := cmd.Int("month", 0, "Monthly Expenses")

			cmd.Parse(args[1:])

			if *month != 0{


				return false, expenses.monthlyExpenses(*month)
			}

			expenses.summary()
			return true, nil

		case "delete":
			cmd := flag.NewFlagSet("delete", flag.ExitOnError)

			id := cmd.Int("id", 0, "Expense ID")

			cmd.Parse(args[1:])

			if *id <= 0{
				return false, errors.New("Invalid ID")
			}

			if err := expenses.delete(*id); err != nil{
				return false, err
			}

			return true, nil

		default:
			return false, fmt.Errorf("unknown command: %s", args[0])

	}
}
