package iran

import (
	"errors"
	"math"
)

type Rial int64
type Toman int64

var ErrMoneyOverflow = errors.New("iran: money conversion overflow")

// SplitRialToToman converts rials without losing precision.
func SplitRialToToman(amount Rial) (Toman, Rial) {
	return Toman(amount / 10), Rial(amount % 10)
}

// TomanToRial converts tomans to rials and checks overflow.
func TomanToRial(amount Toman) (Rial, error) {
	if amount > Toman(math.MaxInt64/10) ||
		amount < Toman(math.MinInt64/10) {
		return 0, ErrMoneyOverflow
	}

	return Rial(amount * 10), nil
}
