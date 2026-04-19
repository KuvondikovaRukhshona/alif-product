package main

import (
	"alif-product/internal/product"
	"fmt"
)

func main() {
	p := product.Product{
		ID:     7291,
		Name:   "Xiaomi Redmi Note 14",
		Price:  2499000,
		Months: 12,
	}
	if !product.IsValidMonths(p) {
		fmt.Println("Ошибка: срок должен быть от 3 до 24 месяцев")
		return
	}
	product.PrintProduct(p)
}
