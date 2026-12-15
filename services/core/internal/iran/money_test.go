package iran

import (
	"errors"
	"math"
	"testing"
)

func TestSplitRialToToman(t *testing.T) {
	tests := []struct {
		name          string
		in            Rial
		wantToman     Toman
		wantRemainder Rial
	}{
		{"positive", 125, 12, 5},
		{"negative", -125, -12, -5},
		{"zero", 0, 0, 0},
		{"exact", 120, 12, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotToman, gotRemainder := SplitRialToToman(tt.in)
			if gotToman != tt.wantToman || gotRemainder != tt.wantRemainder {
				t.Fatalf("got (%d,%d), want (%d,%d)",
					gotToman, gotRemainder,
					tt.wantToman, tt.wantRemainder)
			}
		})
	}
}

func TestTomanToRial(t *testing.T) {
	got, err := TomanToRial(125)
	if err != nil || got != 1250 {
		t.Fatalf("got (%d,%v), want (1250,nil)", got, err)
	}

	got, err = TomanToRial(-125)
	if err != nil || got != -1250 {
		t.Fatalf("got (%d,%v), want (-1250,nil)", got, err)
	}

	_, err = TomanToRial(Toman(math.MaxInt64/10 + 1))
	if !errors.Is(err, ErrMoneyOverflow) {
		t.Fatalf("expected overflow error, got %v", err)
	}

	_, err = TomanToRial(Toman(math.MinInt64/10 - 1))
	if !errors.Is(err, ErrMoneyOverflow) {
		t.Fatalf("expected overflow error, got %v", err)
	}
}
