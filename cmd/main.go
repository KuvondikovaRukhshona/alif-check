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
	var senderName, senderSurname, receiverName, receiverSurname, cardNumber string
	fmt.Print("Введите ваше имя: ")
	fmt.Scanln(&senderName)
	fmt.Print("Фамилия отправителя: ")
	fmt.Scanln(&senderSurname)

	fmt.Print("Имя получателя: ")
	fmt.Scanln(&receiverName)
	fmt.Print("Фамилия получателя: ")
	fmt.Scanln(&receiverSurname)
	fmt.Print("Номер карты получателя: ")
	fmt.Scanln(&cardNumber)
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
	transaction.Printer(senderName, senderSurname, receiverName, receiverSurname, cardNumber, amountInt, int(commissonAmount))
}
