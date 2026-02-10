package class

func MoneyValidator(money float64) bool {
	return money >= 0.0
}

func AmountValidator(amount int) bool {
	return amount >= 0
}

var id int = 0

func GetClientId() int {
	id++
	return id
}
