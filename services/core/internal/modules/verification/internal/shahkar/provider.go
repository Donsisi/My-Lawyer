package shahkar

import "context"

// ShahkarProvider defines the contract for mobile ownership verification.
type ShahkarProvider interface {
	VerifyMobileOwnership(
		ctx context.Context,
		nationalCode string,
		mobile string,
	) (bool, error)
}
