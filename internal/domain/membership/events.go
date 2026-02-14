package membership

import "time"

// MemberEnrolledEvent is raised when a new member joins the loyalty program.
type MemberEnrolledEvent struct {
	MemberID   MemberID
	CustomerID CustomerID
	Tier       Tier
	occurredAt time.Time
}

func (e MemberEnrolledEvent) OccurredAt() time.Time {
	return e.occurredAt
}

// ActivityRecordedEvent is raised when a new activity is recorded for a member.
type ActivityRecordedEvent struct {
	MemberID       MemberID
	ActivityID     ActivityID
	TransactionRef TransactionRef
	Amount         Money
	ActivityType   ActivityType
	occurredAt     time.Time
}

func (e ActivityRecordedEvent) OccurredAt() time.Time {
	return e.occurredAt
}

// MemberPromotedEvent is raised when a member advances to a higher tier.
type MemberPromotedEvent struct {
	MemberID     MemberID
	PreviousTier Tier
	NewTier      Tier
	occurredAt   time.Time
}

func (e MemberPromotedEvent) OccurredAt() time.Time {
	return e.occurredAt
}
