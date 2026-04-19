package product

import (
	"fmt"
	"testing"
)

func TestIsValidMonths(t *testing.T) {
	p1 := Product{Months: 2}
	result1 := IsValidMonths(p1)
	fmt.Println("месяц 2:", result1)

	p2 := Product{Months: 25}
	result2 := IsValidMonths(p2)
	fmt.Println("месяц 25:", result2)

	p3 := Product{Months: 15}
	result3 := IsValidMonths(p3)
	fmt.Println("месяц 15:", result3)

	//output
	//месяц 2: false
	//месяц 25: false
	//месяц 15: true
}
