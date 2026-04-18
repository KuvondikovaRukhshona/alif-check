package commission

const (
	minTrAmount = 500_00
	maxTrAmount = 15_000_000_00
)

func IsValid(amount int) bool {
	if amount < minTrAmount {
		return false
	}

	if amount > maxTrAmount {
		return false
	}
	return true
}
