package iran

import "testing"

func TestNormalizeMobile(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
		ok    bool
	}{
		{"local", "09123456789", "+989123456789", true},
		{"international", "+989123456789", "+989123456789", true},
		{"without plus", "989123456789", "+989123456789", true},
		{"international 00", "00989123456789", "+989123456789", true},
		{"persian digits", "۰۹۱۲۳۴۵۶۷۸۹", "+989123456789", true},
		{"arabic digits", "٠٩١٢٣٤٥٦٧٨٩", "+989123456789", true},
		{"formatted", "0912 345 6789", "+989123456789", true},
		{"invalid length", "0912345678", "", false},
		{"landline", "02112345678", "", false},
		{"letters", "0912345678a", "", false},
		{"empty", "", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NormalizeMobile(tt.input)
			if tt.ok {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if got != tt.want {
					t.Fatalf("got %q, want %q", got, tt.want)
				}
			} else if err == nil {
				t.Fatalf("expected error, got %q", got)
			}
		})
	}
}
