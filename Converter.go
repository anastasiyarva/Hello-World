package main

import "fmt"

func main() {

	USDrate := 12_174.0
	usdToeuro := 0.90
	usdTorub := 90.0

	var amount float64
	fmt.Print("Введите сумму в $/USD/Долларах")
	fmt.Scan(&amount)

	resultuz := amount * USDrate
	resulteuro := amount * usdToeuro
	resultrub := amount * usdTorub
	fmt.Printf("Из %.2f $ в UZS = %.2f\n", amount, resultuz)
	fmt.Printf("Из %.2f $ в Euro = %.2f\n", amount, resulteuro)
	fmt.Printf("Из %.2f $ в Rub = %.2f\n", amount, resultrub)
}
