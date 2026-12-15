package otp

import (
	"context"
	"errors"
	"testing"
	"time"
)

type testSender struct {
	code   string
	mobile string
	err    error
}

func (s *testSender) Send(_ context.Context, mobile, code string) error {
	s.mobile = mobile
	s.code = code
	return s.err
}

func testService(t *testing.T) (*OTPService, *testSender, *time.Time) {
	t.Helper()

	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	sender := &testSender{}

	service, err := NewOTPService(
		[]byte("0123456789abcdef0123456789abcdef"),
		sender,
		Options{
			Now: func() time.Time { return now },
			GenerateCode: func() (string, error) {
				return "123456", nil
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	return service, sender, &now
}

func TestOTPRequestAndVerify(t *testing.T) {
	service, sender, _ := testService(t)

	if err := service.RequestCode(context.Background(), "09123456789"); err != nil {
		t.Fatal(err)
	}

	if sender.mobile != "+989123456789" {
		t.Fatalf("unexpected normalized mobile: %s", sender.mobile)
	}

	if sender.code != "123456" {
		t.Fatal("sender did not receive generated code")
	}

	if err := service.VerifyCode("09123456789", "123456"); err != nil {
		t.Fatal(err)
	}

	if err := service.VerifyCode("09123456789", "123456"); !errors.Is(err, ErrChallengeNotFound) {
		t.Fatalf("expected challenge not found, got %v", err)
	}
}

func TestOTPRejectsWrongCode(t *testing.T) {
	service, _, _ := testService(t)

	if err := service.RequestCode(context.Background(), "09123456789"); err != nil {
		t.Fatal(err)
	}

	if err := service.VerifyCode("09123456789", "000000"); !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("expected invalid code, got %v", err)
	}
}

func TestOTPResendCooldown(t *testing.T) {
	service, _, _ := testService(t)

	if err := service.RequestCode(context.Background(), "09123456789"); err != nil {
		t.Fatal(err)
	}

	if err := service.RequestCode(context.Background(), "09123456789"); !errors.Is(err, ErrResendCooldown) {
		t.Fatalf("expected cooldown, got %v", err)
	}
}

func TestOTPExpiration(t *testing.T) {
	service, _, now := testService(t)

	if err := service.RequestCode(context.Background(), "09123456789"); err != nil {
		t.Fatal(err)
	}

	*now = now.Add(6 * time.Minute)

	if err := service.VerifyCode("09123456789", "123456"); !errors.Is(err, ErrChallengeExpired) {
		t.Fatalf("expected expiration, got %v", err)
	}
}

func TestOTPMaxAttempts(t *testing.T) {
	service, _, _ := testService(t)

	if err := service.RequestCode(context.Background(), "09123456789"); err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 4; i++ {
		err := service.VerifyCode("09123456789", "000000")
		if !errors.Is(err, ErrInvalidCode) {
			t.Fatalf("attempt %d: expected invalid code, got %v", i+1, err)
		}
	}

	err := service.VerifyCode("09123456789", "000000")
	if !errors.Is(err, ErrTooManyAttempts) {
		t.Fatalf("expected too many attempts, got %v", err)
	}
}

func TestOTPDeliveryFailure(t *testing.T) {
	service, sender, _ := testService(t)
	sender.err = errors.New("provider unavailable")

	err := service.RequestCode(context.Background(), "09123456789")
	if !errors.Is(err, ErrDeliveryUnavailable) {
		t.Fatalf("expected delivery error, got %v", err)
	}

	if err := service.VerifyCode("09123456789", "123456"); !errors.Is(err, ErrChallengeNotFound) {
		t.Fatalf("expected no challenge after delivery failure, got %v", err)
	}
}
