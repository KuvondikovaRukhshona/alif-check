package transaction

import "fmt"

func Printer(sender string, amount, commission int) {
	fmt.Printf("========= Чek =========\n")
	fmt.Printf("Отправитель:%s\n", sender)
	fmt.Printf("Сумма:%d\n", amount)
	fmt.Printf("Комиссия: %d\n", commission)
	fmt.Printf("Итого: %d\n", amount+commission)
	fmt.Printf("Статус : выполнено\n")
	fmt.Printf("========================\n")
}
