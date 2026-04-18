package main

import (
	"alif-check/internal/commission"
	"alif-check/internal/transaction"
	"fmt"
)

func main() {
	var (
		amount float64
	)
	var sender string
	fmt.Print("Введите ваше имя: ")
	fmt.Scanln(&sender)

	fmt.Print("Введите сумму платежа пожалуйста : ")
	fmt.Scanln(&amount)
	fmt.Print("Это Алиф-карта? (1-да/0-нет):")
	var cardType int
	fmt.Scanln(&cardType)
	isAlifCard := cardType == 1
	amountInt := int(amount * 100)
	if !commission.IsValid(amountInt) {
		fmt.Println("Сумма не соответсвует установленным лимитам")
		return
	}
	commissonAmount := commission.Calculate(amountInt, isAlifCard)
	transaction.Printer(sender, amountInt, int(commissonAmount))
	fmt.Printf("Сумма комиссии составляет %.2f", commissonAmount)
}
