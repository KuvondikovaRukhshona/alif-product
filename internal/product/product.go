package product

import (
	"fmt"
)

type ProductID int
type Price int
type Months int

type Product struct {
	ID     ProductID
	Name   string
	Price  Price
	Months Months
}

func IsValidMonths(p Product) bool {
	if p.Months < 3 || p.Months > 24 {
		return false
	}
	return true
}

func MonthlyPayment(p Product) int {
	if IsValidMonths(p) == true {
		return int(p.Price) / int(p.Months)
	}
	return 0
}
func PrintProduct(p Product) {
	fmt.Println("========= Alif shop =========")
	fmt.Printf("ID:      %d\n", int(p.ID))
	fmt.Printf("Товар:        %s\n", string(p.Name))
	fmt.Printf("Цена: %d\n", int(p.Price))
	fmt.Printf("Рассрочка:  %d\n", int(p.Months))
	fmt.Printf("В месяц:     %d\n", MonthlyPayment(p))
	fmt.Println("===================================")
	return
}
