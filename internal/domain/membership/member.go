package membership

import (
	"errors"
	"time"
)

// Errors for Member aggregate invariant violations
var (
	ErrDuplicateTransaction = errors.New("transaction already recorded")
	ErrTierSkipNotAllowed   = errors.New("can only advance one tier at a time")
	ErrInvalidCustomer      = errors.New("member must have valid customer ID")
)

// DomainEvent represents a domain event raised by aggregates.
type DomainEvent interface {
	OccurredAt() time.Time
}

// MemberAggregate represents a participant in the loyalty program.
//
// Invariants:
// - INV-M1: No duplicate transactions - Same TransactionRef cannot be recorded twice
// - INV-M2: Tier progression is sequential - Member can only advance one tier at a time
// - INV-M3: Member must have valid CustomerID - Cannot be empty
// - INV-M4: EnrolledAt is immutable - Cannot change after creation
type MemberAggregate struct {
	id          MemberID
	customerID  CustomerID
	currentTier Tier
	activities  []*Activity
	enrolledAt  time.Time
	updatedAt   time.Time

	events []DomainEvent
}

// NewMember creates a new MemberAggregate.
// All new members start at Bronze tier.
func NewMember(id MemberID, customerID CustomerID) (*MemberAggregate, error) {
	if customerID.IsZero() {
		return nil, ErrInvalidCustomer
	}

	now := time.Now()
	member := &MemberAggregate{
		id:          id,
		customerID:  customerID,
		currentTier: TierBronze,
		activities:  make([]*Activity, 0),
		enrolledAt:  now,
		updatedAt:   now,
		events:      make([]DomainEvent, 0),
	}

	member.raise(MemberEnrolledEvent{
		MemberID:   id,
		CustomerID: customerID,
		Tier:       TierBronze,
		occurredAt: now,
	})

	return member, nil
}

// ReconstituteMember reconstructs a Member aggregate from persistence.
// Used by repository only. Skips validation as data is already valid.
func ReconstituteMember(
	id MemberID,
	customerID CustomerID,
	currentTier Tier,
	activities []*Activity,
	enrolledAt time.Time,
	updatedAt time.Time,
) *MemberAggregate {
	return &MemberAggregate{
		id:          id,
		customerID:  customerID,
		currentTier: currentTier,
		activities:  activities,
		enrolledAt:  enrolledAt,
		updatedAt:   updatedAt,
		events:      make([]DomainEvent, 0),
	}
}

func (m *MemberAggregate) ID() MemberID {
	return m.id
}

func (m *MemberAggregate) CustomerID() CustomerID {
	return m.customerID
}

func (m *MemberAggregate) CurrentTier() Tier {
	return m.currentTier
}

func (m *MemberAggregate) EnrolledAt() time.Time {
	return m.enrolledAt
}

func (m *MemberAggregate) UpdatedAt() time.Time {
	return m.updatedAt
}

// Activities returns a copy of all activities.
// Direct modification is not allowed; use aggregate methods.
func (m *MemberAggregate) Activities() []*Activity {
	result := make([]*Activity, len(m.activities))
	copy(result, m.activities)
	return result
}

// RecordActivity adds a new activity for this member.
// Invariant enforced: No duplicate transactions (INV-M1)
func (m *MemberAggregate) RecordActivity(
	activityID ActivityID,
	transactionRef TransactionRef,
	amount Money,
	activityType ActivityType,
	occurredAt time.Time,
) error {
	// Check for duplicate transaction
	for _, existing := range m.activities {
		if existing.TransactionRef().Equals(transactionRef) {
			return ErrDuplicateTransaction
		}
	}

	activity, err := NewActivity(activityID, transactionRef, amount, activityType, occurredAt)
	if err != nil {
		return err
	}

	m.activities = append(m.activities, activity)
	m.updatedAt = time.Now()

	m.raise(ActivityRecordedEvent{
		MemberID:       m.id,
		ActivityID:     activityID,
		TransactionRef: transactionRef,
		Amount:         amount,
		ActivityType:   activityType,
		occurredAt:     time.Now(),
	})

	return nil
}

// TotalActivityValue calculates the sum of all purchase activities.
func (m *MemberAggregate) TotalActivityValue() Money {
	var total int64
	currency := "USD"

	for _, activity := range m.activities {
		if activity.ActivityType().IsPurchase() {
			total += activity.Amount().Amount()
			currency = activity.Amount().Currency()
		}
	}

	return MustMoney(total, currency)
}

// PromoteToNextTier advances the member to the next tier level.
// Invariant enforced: Tier progression is sequential (INV-M2)
func (m *MemberAggregate) PromoteToNextTier() error {
	if m.currentTier.Equals(TierPlatinum) {
		return nil // Already at highest tier
	}

	previousTier := m.currentTier
	m.currentTier = m.currentTier.NextTier()
	m.updatedAt = time.Now()

	m.raise(MemberPromotedEvent{
		MemberID:     m.id,
		PreviousTier: previousTier,
		NewTier:      m.currentTier,
		occurredAt:   time.Now(),
	})

	return nil
}

// SetTier directly sets a tier (used for admin operations or reconstitution).
// Invariant enforced: Can only advance one tier at a time (INV-M2)
func (m *MemberAggregate) SetTier(newTier Tier) error {
	if newTier.Rank()-m.currentTier.Rank() > 1 {
		return ErrTierSkipNotAllowed
	}

	if !m.currentTier.Equals(newTier) {
		previousTier := m.currentTier
		m.currentTier = newTier
		m.updatedAt = time.Now()

		if newTier.IsHigherThan(previousTier) {
			m.raise(MemberPromotedEvent{
				MemberID:     m.id,
				PreviousTier: previousTier,
				NewTier:      newTier,
				occurredAt:   time.Now(),
			})
		}
	}

	return nil
}

// ActivityCount returns the number of recorded activities.
func (m *MemberAggregate) ActivityCount() int {
	return len(m.activities)
}

// Events returns and clears pending domain events.
// Call after aggregate is persisted.
func (m *MemberAggregate) Events() []DomainEvent {
	events := m.events
	m.events = make([]DomainEvent, 0)
	return events
}

func (m *MemberAggregate) raise(event DomainEvent) {
	m.events = append(m.events, event)
}
