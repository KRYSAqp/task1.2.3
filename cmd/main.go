package main

import (
	"fmt"

	"task1.2.3/pkg/handler"
)

func main() {
	orders := []struct {
		item  string
		price float64
		qty   int
	}{
		{"Laptop", 1200.00, 5},
		{"Mouse", 25.00, 2},
	}

	for _, o := range orders {
		line1, line2 := handler.ProcessOrder(o.item, o.price, o.qty)
		fmt.Println(line1)
		fmt.Println(line2)
	}
}
