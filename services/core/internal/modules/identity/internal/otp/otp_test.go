package otp

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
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

func TestOTPRateLimitSurvivesChallengeDeletion(t *testing.T) {
	service, _, now := testService(t)

	for i := 0; i < 3; i++ {
		if err := service.RequestCode(context.Background(), "09123456789"); err != nil {
			t.Fatalf("request %d: %v", i+1, err)
		}

		*now = now.Add(61 * time.Second)

		if i == 0 {
			for attempt := 0; attempt < 5; attempt++ {
				service.VerifyCode("09123456789", "000000")
			}
		}
	}

	if err := service.RequestCode(context.Background(), "09123456789"); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("expected rate limit after challenge deletion, got %v", err)
	}
}

func TestOTPExpirationDoesNotResetRateLimit(t *testing.T) {
	service, _, now := testService(t)

	if err := service.RequestCode(context.Background(), "09123456789"); err != nil {
		t.Fatal(err)
	}

	*now = now.Add(6 * time.Minute)

	if err := service.VerifyCode("09123456789", "123456"); !errors.Is(err, ErrChallengeExpired) {
		t.Fatalf("expected expired challenge, got %v", err)
	}

	for i := 0; i < 2; i++ {
		if err := service.RequestCode(context.Background(), "09123456789"); err != nil {
			t.Fatalf("request %d after expiry: %v", i+2, err)
		}
		*now = now.Add(61 * time.Second)
	}

	if err := service.RequestCode(context.Background(), "09123456789"); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("expected rate limit after expiry, got %v", err)
	}
}

func TestOTPCooldownSurvivesChallengeDeletion(t *testing.T) {
	service, _, _ := testService(t)

	if err := service.RequestCode(context.Background(), "09123456789"); err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 5; i++ {
		service.VerifyCode("09123456789", "000000")
	}

	if err := service.RequestCode(context.Background(), "09123456789"); !errors.Is(err, ErrResendCooldown) {
		t.Fatalf("expected cooldown after challenge deletion, got %v", err)
	}
}

func TestOTPRateLimitSurvivesSuccessfulVerification(t *testing.T) {
	service, _, now := testService(t)

	if err := service.RequestCode(context.Background(), "09123456789"); err != nil {
		t.Fatal(err)
	}
	if err := service.VerifyCode("09123456789", "123456"); err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 2; i++ {
		*now = now.Add(61 * time.Second)
		if err := service.RequestCode(context.Background(), "09123456789"); err != nil {
			t.Fatalf("request %d: %v", i+2, err)
		}
	}

	*now = now.Add(61 * time.Second)
	if err := service.RequestCode(context.Background(), "09123456789"); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("expected rate limit after successful verification, got %v", err)
	}
}

func TestOTPRateLimitWindowResets(t *testing.T) {
	service, _, now := testService(t)

	for i := 0; i < 3; i++ {
		if err := service.RequestCode(context.Background(), "09123456789"); err != nil {
			t.Fatalf("request %d: %v", i+1, err)
		}
		*now = now.Add(61 * time.Second)
	}

	if err := service.RequestCode(context.Background(), "09123456789"); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("expected rate limit, got %v", err)
	}

	*now = now.Add(15 * time.Minute)

	if err := service.RequestCode(context.Background(), "09123456789"); err != nil {
		t.Fatalf("expected request after window reset, got %v", err)
	}
}

func TestOTPRateLimitsAreIndependentPerMobile(t *testing.T) {
	service, _, now := testService(t)

	for i := 0; i < 3; i++ {
		for _, mobile := range []string{"09123456789", "09123456780"} {
			if err := service.RequestCode(context.Background(), mobile); err != nil {
				t.Fatalf("request %d for %s: %v", i+1, mobile, err)
			}
		}
		*now = now.Add(61 * time.Second)
	}

	for _, mobile := range []string{"09123456789", "09123456780"} {
		if err := service.RequestCode(context.Background(), mobile); !errors.Is(err, ErrRateLimited) {
			t.Fatalf("expected rate limit for %s, got %v", mobile, err)
		}
	}

	if err := service.RequestCode(context.Background(), "09123456781"); err != nil {
		t.Fatalf("new mobile should have an independent limit: %v", err)
	}
}

func TestOTPConcurrentRequestsRespectRateLimit(t *testing.T) {
	var clockTicks int64
	base := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)

	sender := &testSender{}
	service, err := NewOTPService(
		[]byte("0123456789abcdef0123456789abcdef"),
		sender,
		Options{
			Now: func() time.Time {
				tick := atomic.AddInt64(&clockTicks, 1)
				return base.Add(time.Duration(tick-1) * time.Minute)
			},
			ResendCooldown: time.Second,
			RateWindow:     15 * time.Minute,
			MaxRequests:    3,
			GenerateCode: func() (string, error) {
				return "123456", nil
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	const workers = 10
	var wg sync.WaitGroup
	var successes int64
	var rateLimited int64

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			err := service.RequestCode(context.Background(), "09123456789")
			switch {
			case err == nil:
				atomic.AddInt64(&successes, 1)
			case errors.Is(err, ErrRateLimited):
				atomic.AddInt64(&rateLimited, 1)
			default:
				t.Errorf("unexpected concurrent request error: %v", err)
			}
		}()
	}

	wg.Wait()

	if got := atomic.LoadInt64(&successes); got != 3 {
		t.Fatalf("expected exactly 3 successful requests, got %d", got)
	}
	if got := atomic.LoadInt64(&rateLimited); got != 7 {
		t.Fatalf("expected 7 rate-limited requests, got %d", got)
	}
}
