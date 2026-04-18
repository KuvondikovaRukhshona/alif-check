package commission

const (
	alifCommissionPercent = 29
	divideCommission      = 10_000_00
	limitAlifHolders      = 100_000_000_00
)

func Calculate(amount int, isAlifcard bool) float64 {
	commission := 0.0
	if isAlifcard == false {
		commission = float64(amount*alifCommissionPercent) / divideCommission
	}
	if isAlifcard == true {
		if amount < limitAlifHolders {
			commission = 0
		}
		if amount > limitAlifHolders {
			commission = float64((amount-limitAlifHolders)*alifCommissionPercent) / divideCommission
		}
	}
	return commission
}
