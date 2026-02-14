package membership

import (
	"context"
	"time"

	"github.com/zudochkin/ddd-test/internal/domain/membership"
)

// MembershipService handles use cases for the Membership bounded context.
type MembershipService struct {
	memberRepo membership.MemberRepository
}

// NewMembershipService creates a new MembershipService.
func NewMembershipService(memberRepo membership.MemberRepository) *MembershipService {
	return &MembershipService{
		memberRepo: memberRepo,
	}
}

// EnrollMemberCommand represents the command to enroll a new member.
type EnrollMemberCommand struct {
	CustomerID string
}

// EnrollMemberResult represents the result of enrolling a member.
type EnrollMemberResult struct {
	MemberID string
	Tier     string
}

// EnrollMember creates a new member in the loyalty program.
func (s *MembershipService) EnrollMember(ctx context.Context, cmd EnrollMemberCommand) (*EnrollMemberResult, error) {
	customerID, err := membership.NewCustomerID(cmd.CustomerID)
	if err != nil {
		return nil, err
	}

	// Check if customer already enrolled
	exists, err := s.memberRepo.ExistsByCustomerID(ctx, customerID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrMemberAlreadyExists
	}

	memberID := membership.GenerateMemberID()
	member, err := membership.NewMember(memberID, customerID)
	if err != nil {
		return nil, err
	}

	if err := s.memberRepo.Save(ctx, member); err != nil {
		return nil, err
	}

	return &EnrollMemberResult{
		MemberID: member.ID().String(),
		Tier:     member.CurrentTier().String(),
	}, nil
}

// RecordActivityCommand represents the command to record a member activity.
type RecordActivityCommand struct {
	MemberID       string
	TransactionRef string
	Amount         int64
	Currency       string
	ActivityType   string
	OccurredAt     time.Time
}

// RecordActivity records a new activity for a member.
func (s *MembershipService) RecordActivity(ctx context.Context, cmd RecordActivityCommand) error {
	memberID, err := membership.ParseMemberID(cmd.MemberID)
	if err != nil {
		return err
	}

	member, err := s.memberRepo.FindByID(ctx, memberID)
	if err != nil {
		return err
	}

	transactionRef, err := membership.NewTransactionRef(cmd.TransactionRef)
	if err != nil {
		return err
	}

	amount, err := membership.NewMoney(cmd.Amount, cmd.Currency)
	if err != nil {
		return err
	}

	activityType, err := membership.ParseActivityType(cmd.ActivityType)
	if err != nil {
		return err
	}

	activityID := membership.GenerateActivityID()
	if err := member.RecordActivity(activityID, transactionRef, amount, activityType, cmd.OccurredAt); err != nil {
		return err
	}

	return s.memberRepo.Save(ctx, member)
}

// PromoteMemberCommand represents the command to promote a member to the next tier.
type PromoteMemberCommand struct {
	MemberID string
}

// PromoteMember promotes a member to the next tier level.
func (s *MembershipService) PromoteMember(ctx context.Context, cmd PromoteMemberCommand) error {
	memberID, err := membership.ParseMemberID(cmd.MemberID)
	if err != nil {
		return err
	}

	member, err := s.memberRepo.FindByID(ctx, memberID)
	if err != nil {
		return err
	}

	if err := member.PromoteToNextTier(); err != nil {
		return err
	}

	return s.memberRepo.Save(ctx, member)
}

// GetMemberQuery represents a query to get member details.
type GetMemberQuery struct {
	MemberID string
}

// MemberDTO represents member data for external use.
type MemberDTO struct {
	ID                 string
	CustomerID         string
	CurrentTier        string
	TotalActivityValue int64
	ActivityCount      int
	EnrolledAt         time.Time
}

// GetMember retrieves member details.
func (s *MembershipService) GetMember(ctx context.Context, query GetMemberQuery) (*MemberDTO, error) {
	memberID, err := membership.ParseMemberID(query.MemberID)
	if err != nil {
		return nil, err
	}

	member, err := s.memberRepo.FindByID(ctx, memberID)
	if err != nil {
		return nil, err
	}

	return &MemberDTO{
		ID:                 member.ID().String(),
		CustomerID:         member.CustomerID().String(),
		CurrentTier:        member.CurrentTier().String(),
		TotalActivityValue: member.TotalActivityValue().Amount(),
		ActivityCount:      member.ActivityCount(),
		EnrolledAt:         member.EnrolledAt(),
	}, nil
}

// GetMemberByCustomerID retrieves member details by customer ID.
func (s *MembershipService) GetMemberByCustomerID(ctx context.Context, customerID string) (*MemberDTO, error) {
	custID, err := membership.NewCustomerID(customerID)
	if err != nil {
		return nil, err
	}

	member, err := s.memberRepo.FindByCustomerID(ctx, custID)
	if err != nil {
		return nil, err
	}

	return &MemberDTO{
		ID:                 member.ID().String(),
		CustomerID:         member.CustomerID().String(),
		CurrentTier:        member.CurrentTier().String(),
		TotalActivityValue: member.TotalActivityValue().Amount(),
		ActivityCount:      member.ActivityCount(),
		EnrolledAt:         member.EnrolledAt(),
	}, nil
}
