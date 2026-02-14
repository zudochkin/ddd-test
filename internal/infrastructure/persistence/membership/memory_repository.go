package membership

import (
	"context"
	"sync"

	"github.com/zudochkin/ddd-test/internal/domain/membership"
)

// Compile-time interface check
var _ membership.MemberRepository = (*InMemoryMemberRepository)(nil)

// InMemoryMemberRepository is an in-memory implementation for testing.
type InMemoryMemberRepository struct {
	mu      sync.RWMutex
	members map[string]*membership.MemberAggregate
}

// NewInMemoryMemberRepository creates a new in-memory repository.
func NewInMemoryMemberRepository() *InMemoryMemberRepository {
	return &InMemoryMemberRepository{
		members: make(map[string]*membership.MemberAggregate),
	}
}

func (r *InMemoryMemberRepository) Save(ctx context.Context, member *membership.MemberAggregate) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.members[member.ID().String()] = member
	return nil
}

func (r *InMemoryMemberRepository) FindByID(ctx context.Context, id membership.MemberID) (*membership.MemberAggregate, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	member, ok := r.members[id.String()]
	if !ok {
		return nil, membership.ErrMemberNotFound
	}
	return member, nil
}

func (r *InMemoryMemberRepository) FindByCustomerID(ctx context.Context, customerID membership.CustomerID) (*membership.MemberAggregate, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, member := range r.members {
		if member.CustomerID().Equals(customerID) {
			return member, nil
		}
	}
	return nil, membership.ErrMemberNotFound
}

func (r *InMemoryMemberRepository) Exists(ctx context.Context, id membership.MemberID) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, ok := r.members[id.String()]
	return ok, nil
}

func (r *InMemoryMemberRepository) ExistsByCustomerID(ctx context.Context, customerID membership.CustomerID) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, member := range r.members {
		if member.CustomerID().Equals(customerID) {
			return true, nil
		}
	}
	return false, nil
}

func (r *InMemoryMemberRepository) Delete(ctx context.Context, id membership.MemberID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.members, id.String())
	return nil
}

func (r *InMemoryMemberRepository) FindByTier(ctx context.Context, tier membership.Tier) ([]*membership.MemberAggregate, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]*membership.MemberAggregate, 0)
	for _, member := range r.members {
		if member.CurrentTier().Equals(tier) {
			result = append(result, member)
		}
	}
	return result, nil
}
