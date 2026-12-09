package main

import(
	"errors"
	"fmt"
	"time"
	"os"
	"strconv"

	"github.com/aquasecurity/table"
)

type Expense struct{
	ID int
	Description string
	Amount int
	Date time.Time
}





type Expenses []Expense


func (e *Expenses) nextID() int{
	maxID := 0

	for _, temp := range *e{
		if temp.ID > maxID{
			maxID = temp.ID
		}
	}

	return maxID +1
}

func (e *Expenses) add(description string, amount int) {
 	temp := Expense{
  		ID : e.nextID(),
  		Description : description,
    	Amount : amount,
     	Date : time.Now(),
  }


  	*e = append(*e, temp)

   fmt.Printf("Expense added successfully (ID: %d)\n", temp.ID)
}


func (e *Expenses) list(){

	t := table.New(os.Stdout)

	t.SetRowLines(false)
	t.SetHeaders("ID", "Date", "Description", "Amount")
	for _, temp := range *e{
		t.AddRow(strconv.Itoa(temp.ID),
			temp.Date.Format("2006-01-02"),
			temp.Description,
			strconv.Itoa(temp.Amount),
		)
	}

	t.Render()
}


func (e *Expenses) summary(){
	var total int
	for _, temp := range *e{
		total += temp.Amount
	}

	fmt.Printf("Total expenses: $%d\n", total)
}

func (e *Expenses) indexByID(id int) (int,error){

	for i , temp := range *e{
		if temp.ID == id{
			return i, nil
		}
	}

	return -1, errors.New("expense not found")
}


func (e *Expenses) delete(id int) error{



	eTemp := *e
	i, err := e.indexByID(id)
	if err != nil{
		return err
	}

	*e = append(eTemp[:i], eTemp[i+1:]...)
	fmt.Println("Expense deleted successfully")

	return nil
}


func (e *Expenses) monthlyExpenses(month int) error{

	if month <1 || month > 12{
		return errors.New("month must be between 1 and 12")

	}

	var total int
	name := time.Month(month).String()



	for _, temp := range *e{
		monthName := temp.Date.Month()

		monthNum := int(monthName)

		if monthNum == month{
			total += temp.Amount
		}
	}

	fmt.Printf("Total expenses for %s: $%d\n", name, total)
	return nil
}
