package nationalcode

import "testing"

func TestValidateNationalCode(t *testing.T) {
	tests := []struct {
		name  string
		code  string
		valid bool
	}{
		{"valid ASCII", "0084575948", true},
		{"valid Persian digits", "۰۰۸۴۵۷۵۹۴۸", true},
		{"valid Arabic digits", "٠٠٨٤٥٧٥٩٤٨", true},
		{"invalid checksum", "0084575949", false},
		{"too short", "123456789", false},
		{"too long", "12345678901", false},
		{"repeated digits", "1111111111", false},
		{"non digit", "12345ABCDE", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ValidateNationalCode(tt.code)
			if got != tt.valid {
				t.Errorf(
					"ValidateNationalCode(%q) = %v, want %v",
					tt.code,
					got,
					tt.valid,
				)
			}
		})
	}
}
