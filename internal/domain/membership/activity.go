package membership

import (
	"errors"
	"time"
)

// Errors for Activity entity
var (
	ErrActivityAmountNotPositive = errors.New("activity amount must be positive")
	ErrActivityInFuture          = errors.New("activity cannot occur in the future")
)

// Activity represents a recorded transaction event within the Member aggregate.
// This is a child entity, accessed only through the aggregate root.
//
// Invariants:
// - Amount must be positive
// - OccurredAt cannot be in the future
// - TransactionRef is immutable after creation
type Activity struct {
	id             ActivityID
	transactionRef TransactionRef
	amount         Money
	activityType   ActivityType
	occurredAt     time.Time
	createdAt      time.Time
}

// NewActivity creates a new Activity entity.
// Called internally by the Member aggregate root.
func NewActivity(
	id ActivityID,
	transactionRef TransactionRef,
	amount Money,
	activityType ActivityType,
	occurredAt time.Time,
) (*Activity, error) {
	if !amount.IsPositive() {
		return nil, ErrActivityAmountNotPositive
	}
	if occurredAt.After(time.Now()) {
		return nil, ErrActivityInFuture
	}

	return &Activity{
		id:             id,
		transactionRef: transactionRef,
		amount:         amount,
		activityType:   activityType,
		occurredAt:     occurredAt,
		createdAt:      time.Now(),
	}, nil
}

// ReconstituteActivity reconstructs an Activity from persistence.
func ReconstituteActivity(
	id ActivityID,
	transactionRef TransactionRef,
	amount Money,
	activityType ActivityType,
	occurredAt time.Time,
	createdAt time.Time,
) *Activity {
	return &Activity{
		id:             id,
		transactionRef: transactionRef,
		amount:         amount,
		activityType:   activityType,
		occurredAt:     occurredAt,
		createdAt:      createdAt,
	}
}

func (a *Activity) ID() ActivityID {
	return a.id
}

func (a *Activity) TransactionRef() TransactionRef {
	return a.transactionRef
}

func (a *Activity) Amount() Money {
	return a.amount
}

func (a *Activity) ActivityType() ActivityType {
	return a.activityType
}

func (a *Activity) OccurredAt() time.Time {
	return a.occurredAt
}

func (a *Activity) CreatedAt() time.Time {
	return a.createdAt
}

// Equals checks if two activities have the same identity.
func (a *Activity) Equals(other *Activity) bool {
	if other == nil {
		return false
	}
	return a.id.Equals(other.id)
}
