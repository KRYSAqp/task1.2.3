package handler

import (
	"fmt"

	"task1.2.3/internal/calculator"
)

func ProcessOrder(item string, price float64, qty int) (string, string) {
	total := calculator.CalculateTotal(price, qty)
	line1 := fmt.Sprintf("Processing order for %d x %s...", qty, item)
	line2 := fmt.Sprintf("Total amount: $%.2f", total)
	return line1, line2
}
