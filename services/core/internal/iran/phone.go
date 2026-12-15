package iran

import (
	"errors"
	"strings"
	"unicode"
)

var ErrInvalidMobile = errors.New("iran: invalid mobile number")

// NormalizeMobile validates an Iranian mobile number and returns +989XXXXXXXXX.
// Persian and Arabic digits are accepted.
func NormalizeMobile(input string) (string, error) {
	var b strings.Builder

	for _, r := range input {
		switch {
		case r >= '۰' && r <= '۹':
			b.WriteRune('0' + (r - '۰'))
		case r >= '٠' && r <= '٩':
			b.WriteRune('0' + (r - '٠'))
		case unicode.IsDigit(r):
			b.WriteRune(r)
		case r == '+' || r == ' ' || r == '-' || r == '(' || r == ')' || r == '\t':
			b.WriteRune(r)
		default:
			return "", ErrInvalidMobile
		}
	}

	s := strings.ReplaceAll(b.String(), " ", "")
	s = strings.ReplaceAll(s, "-", "")
	s = strings.ReplaceAll(s, "(", "")
	s = strings.ReplaceAll(s, ")", "")
	s = strings.ReplaceAll(s, "\t", "")

	switch {
	case strings.HasPrefix(s, "0098"):
		s = s[2:]
	case strings.HasPrefix(s, "+98"):
		s = s[1:]
	case strings.HasPrefix(s, "98"):
		// Already has the country code.
	case strings.HasPrefix(s, "09"):
		s = "98" + s[1:]
	default:
		return "", ErrInvalidMobile
	}

	if len(s) != 12 || !strings.HasPrefix(s, "989") {
		return "", ErrInvalidMobile
	}

	for _, r := range s {
		if r < '0' || r > '9' {
			return "", ErrInvalidMobile
		}
	}

	return "+" + s, nil
}
