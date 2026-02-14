package membership

import (
	"context"
	"errors"
)

// Repository errors
var (
	ErrMemberNotFound = errors.New("member not found")
)

// MemberRepository defines persistence operations for MemberAggregate.
// Interface defined in domain layer; implementation in infrastructure.
type MemberRepository interface {
	// Save persists the aggregate (create or update).
	Save(ctx context.Context, member *MemberAggregate) error

	// FindByID retrieves a member by their ID.
	// Returns ErrMemberNotFound if not found.
	FindByID(ctx context.Context, id MemberID) (*MemberAggregate, error)

	// FindByCustomerID retrieves a member by their external customer ID.
	// Returns ErrMemberNotFound if not found.
	FindByCustomerID(ctx context.Context, customerID CustomerID) (*MemberAggregate, error)

	// Exists checks if a member with the given ID exists.
	Exists(ctx context.Context, id MemberID) (bool, error)

	// ExistsByCustomerID checks if a member with the given customer ID exists.
	ExistsByCustomerID(ctx context.Context, customerID CustomerID) (bool, error)

	// Delete removes a member.
	Delete(ctx context.Context, id MemberID) error

	// FindByTier retrieves all members with a specific tier.
	FindByTier(ctx context.Context, tier Tier) ([]*MemberAggregate, error)
}
