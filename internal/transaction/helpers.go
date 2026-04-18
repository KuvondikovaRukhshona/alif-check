package transaction

import (
	"math/rand"
	"time"
)

func GenerateTransactionID() int {
	return rand.Intn(900000000) + 100000000
}
func GetDateTime() string {
	return time.Now().Format("02.01.2006 15:04")
}
func MaskCard(cardNumber string) string {
	last4 := cardNumber[len(cardNumber)-4:]
	return "UZCARD**" + last4
}
