package transaction

import (
	"fmt"
	"strings"
)

func Printer(senderName, senderSurname, receiverName, receiverSurname, cardNumber string, amount, commission int) {
	total := amount + commission

	fmt.Println("========= Электронный чек =========")
	fmt.Printf("Отправитель:      %s %s\n", strings.ToUpper(senderSurname), strings.ToUpper(senderName))
	fmt.Printf("Получатель:       %s %s\n", strings.ToUpper(receiverSurname), strings.ToUpper(receiverName))
	fmt.Printf("Номер транзакции: %d\n", GenerateTransactionID())
	fmt.Printf("Счёт зачисления:  %s\n", MaskCard(cardNumber))
	fmt.Printf("Дата и время:     %s\n", GetDateTime())
	fmt.Printf("Сумма:            %d сум\n", amount)
	fmt.Printf("Комиссия:         %d сум\n", commission)
	fmt.Printf("Итого:            %d сум\n", total)
	fmt.Println("АО ALIF TECH · Лицензия ЦБ РУз № 000010")
	fmt.Printf("Статус:           Исполнено\n")
	fmt.Println("===================================")
}
