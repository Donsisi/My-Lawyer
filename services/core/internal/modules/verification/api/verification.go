package api

import (
	"context"
	"errors"
)

var (
	ErrInvalidNationalCode = errors.New("verification: invalid national code")
)

// MobileOwnershipRequest contains the data required for mobile ownership verification.
// Callers must obtain the user's consent before submitting this information.
type MobileOwnershipRequest struct {
	NationalCode string
	Mobile       string
}

// MobileOwnershipResult contains the outcome of the ownership check.
// Verified=false means the submitted identity and mobile ownership did not match.
type MobileOwnershipResult struct {
	Verified bool
}

// Service defines the public contract of the verification module.
type Service interface {
	ValidateNationalCode(code string) error

	VerifyMobileOwnership(
		ctx context.Context,
		request MobileOwnershipRequest,
	) (MobileOwnershipResult, error)
}
