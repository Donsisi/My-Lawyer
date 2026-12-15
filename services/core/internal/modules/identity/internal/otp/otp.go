package otp

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"fmt"
	"math/big"
	"sync"
	"time"

	"github.com/Donsisi/My-Lawyer/services/core/internal/iran"
)

var (
	ErrInvalidConfig       = errors.New("identity: invalid configuration")
	ErrInvalidCode         = errors.New("identity: invalid verification code")
	ErrChallengeNotFound   = errors.New("identity: challenge not found")
	ErrChallengeExpired    = errors.New("identity: challenge expired")
	ErrTooManyAttempts     = errors.New("identity: too many verification attempts")
	ErrRateLimited         = errors.New("identity: request rate limit exceeded")
	ErrResendCooldown      = errors.New("identity: resend cooldown active")
	ErrDeliveryUnavailable = errors.New("identity: code delivery failed")
)

type CodeSender interface {
	Send(ctx context.Context, mobile string, code string) error
}

type CodeGenerator func() (string, error)

type Options struct {
	TTL            time.Duration
	ResendCooldown time.Duration
	RateWindow     time.Duration
	MaxRequests    int
	MaxAttempts    int
	Now            func() time.Time
	GenerateCode   CodeGenerator
}

type challenge struct {
	hash      []byte
	expiresAt time.Time
	attempts  int
}

// requestLimit is independent from challenge lifecycle.
// Removing or consuming a challenge must never reset request limits.
type requestLimit struct {
	windowStart time.Time
	lastSentAt  time.Time
	requests    int
}

type OTPService struct {
	mu            sync.Mutex
	secret        []byte
	sender        CodeSender
	options       Options
	challenges    map[string]challenge
	requestLimits map[string]requestLimit
}

func NewOTPService(secret []byte, sender CodeSender, options Options) (*OTPService, error) {
	if len(secret) < 32 || sender == nil {
		return nil, ErrInvalidConfig
	}

	if options.TTL == 0 {
		options.TTL = 5 * time.Minute
	}
	if options.ResendCooldown == 0 {
		options.ResendCooldown = 60 * time.Second
	}
	if options.RateWindow == 0 {
		options.RateWindow = 15 * time.Minute
	}
	if options.MaxRequests == 0 {
		options.MaxRequests = 3
	}
	if options.MaxAttempts == 0 {
		options.MaxAttempts = 5
	}
	if options.Now == nil {
		options.Now = time.Now
	}
	if options.GenerateCode == nil {
		options.GenerateCode = generateSecureCode
	}

	if options.TTL < time.Second ||
		options.ResendCooldown < 0 ||
		options.RateWindow < time.Second ||
		options.MaxRequests < 1 ||
		options.MaxAttempts < 1 {
		return nil, ErrInvalidConfig
	}

	return &OTPService{
		secret:        append([]byte(nil), secret...),
		sender:        sender,
		options:       options,
		challenges:    make(map[string]challenge),
		requestLimits: make(map[string]requestLimit),
	}, nil
}

// RequestCode creates and delivers a one-time verification code.
// The code is never returned to the caller or stored in plaintext.
func (s *OTPService) RequestCode(ctx context.Context, mobile string) error {
	normalized, err := iran.NormalizeMobile(mobile)
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.options.Now()
	limit, exists := s.requestLimits[normalized]

	if !exists || !now.Before(limit.windowStart.Add(s.options.RateWindow)) {
		limit = requestLimit{windowStart: now}
	}

	if limit.requests > 0 &&
		now.Before(limit.lastSentAt.Add(s.options.ResendCooldown)) {
		return ErrResendCooldown
	}

	if limit.requests >= s.options.MaxRequests {
		return ErrRateLimited
	}

	code, err := s.options.GenerateCode()
	if err != nil {
		return fmt.Errorf("identity: generate code: %w", err)
	}
	if len(code) != 6 {
		return ErrInvalidConfig
	}
	for _, r := range code {
		if r < '0' || r > '9' {
			return ErrInvalidConfig
		}
	}

	if err := s.sender.Send(ctx, normalized, code); err != nil {
		return ErrDeliveryUnavailable
	}

	limit.requests++
	limit.lastSentAt = now
	s.requestLimits[normalized] = limit

	s.challenges[normalized] = challenge{
		hash:      s.codeHash(normalized, code),
		expiresAt: now.Add(s.options.TTL),
		attempts:  0,
	}

	return nil
}

// VerifyCode verifies a code and consumes the challenge on success.
func (s *OTPService) VerifyCode(mobile string, code string) error {
	normalized, err := iran.NormalizeMobile(mobile)
	if err != nil {
		return err
	}

	if len(code) != 6 {
		return ErrInvalidCode
	}
	for _, r := range code {
		if r < '0' || r > '9' {
			return ErrInvalidCode
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	current, exists := s.challenges[normalized]
	if !exists {
		return ErrChallengeNotFound
	}

	now := s.options.Now()
	if !now.Before(current.expiresAt) {
		delete(s.challenges, normalized)
		return ErrChallengeExpired
	}

	if current.attempts >= s.options.MaxAttempts {
		delete(s.challenges, normalized)
		return ErrTooManyAttempts
	}

	current.attempts++
	expected := current.hash
	actual := s.codeHash(normalized, code)

	if subtle.ConstantTimeCompare(expected, actual) == 1 {
		delete(s.challenges, normalized)
		return nil
	}

	if current.attempts >= s.options.MaxAttempts {
		delete(s.challenges, normalized)
		return ErrTooManyAttempts
	}

	s.challenges[normalized] = current
	return ErrInvalidCode
}

func (s *OTPService) codeHash(mobile string, code string) []byte {
	mac := hmac.New(sha256.New, s.secret)
	_, _ = mac.Write([]byte(mobile))
	_, _ = mac.Write([]byte{0})
	_, _ = mac.Write([]byte(code))
	return mac.Sum(nil)
}

func generateSecureCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}
