package calculator

// CalculateTotal возвращает price * quantity * 1.10
func CalculateTotal(price float64, quantity int) float64 {
	if price == 0 || quantity == 0 {
		return 0
	}
	return price * float64(quantity) * 1.10
}
