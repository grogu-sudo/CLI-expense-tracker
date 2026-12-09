package main

import(
	"fmt"
	"os"
)

func main(){

	expenses := Expenses{}

	storage :=  NewStorage[Expenses] ("expenses.json")

	if err := storage.Load(&expenses); err != nil{
		fmt.Println("Error loading expenses:", err)
		os.Exit(1)
	}

	changed, err := runCommand(&expenses,os.Args[1:])

	if err != nil{
		fmt.Println("Error: ", err)
		os.Exit(1)
	}

	if changed{
		if err := storage.Save(expenses); err != nil{
			fmt.Println("Error saving expenses: ", err)
			os.Exit(1)
		}
	}
}
