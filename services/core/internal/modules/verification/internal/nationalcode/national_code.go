package nationalcode

import "strings"

// NormalizeNationalCode converts Persian and Arabic digits to ASCII.
func NormalizeNationalCode(code string) string {
	var result strings.Builder

	for _, r := range code {
		switch {
		case r >= '۰' && r <= '۹':
			result.WriteRune('0' + (r - '۰'))
		case r >= '٠' && r <= '٩':
			result.WriteRune('0' + (r - '٠'))
		default:
			result.WriteRune(r)
		}
	}

	return result.String()
}

// ValidateNationalCode validates the Iranian 10-digit national code checksum.
func ValidateNationalCode(code string) bool {
	code = NormalizeNationalCode(code)

	if len(code) != 10 {
		return false
	}

	for _, r := range code {
		if r < '0' || r > '9' {
			return false
		}
	}

	// Reject codes containing ten identical digits.
	allSame := true
	for i := 1; i < len(code); i++ {
		if code[i] != code[0] {
			allSame = false
			break
		}
	}
	if allSame {
		return false
	}

	sum := 0
	for i := 0; i < 9; i++ {
		sum += int(code[i]-'0') * (10 - i)
	}

	remainder := sum % 11
	checkDigit := int(code[9] - '0')

	if remainder < 2 {
		return checkDigit == remainder
	}

	return checkDigit == 11-remainder
}
