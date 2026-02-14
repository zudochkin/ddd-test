package campaigns

import (
	"context"
	"sync"

	"github.com/zudochkin/ddd-test/internal/domain/campaigns"
)

// Compile-time interface check
var _ campaigns.CampaignRepository = (*InMemoryCampaignRepository)(nil)

// InMemoryCampaignRepository is an in-memory implementation for testing.
type InMemoryCampaignRepository struct {
	mu        sync.RWMutex
	campaigns map[string]*campaigns.CampaignAggregate
}

// NewInMemoryCampaignRepository creates a new in-memory repository.
func NewInMemoryCampaignRepository() *InMemoryCampaignRepository {
	return &InMemoryCampaignRepository{
		campaigns: make(map[string]*campaigns.CampaignAggregate),
	}
}

func (r *InMemoryCampaignRepository) Save(ctx context.Context, campaign *campaigns.CampaignAggregate) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.campaigns[campaign.ID().String()] = campaign
	return nil
}

func (r *InMemoryCampaignRepository) FindByID(ctx context.Context, id campaigns.CampaignID) (*campaigns.CampaignAggregate, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	campaign, ok := r.campaigns[id.String()]
	if !ok {
		return nil, campaigns.ErrCampaignNotFound
	}
	return campaign, nil
}

func (r *InMemoryCampaignRepository) Exists(ctx context.Context, id campaigns.CampaignID) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, ok := r.campaigns[id.String()]
	return ok, nil
}

func (r *InMemoryCampaignRepository) Delete(ctx context.Context, id campaigns.CampaignID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.campaigns, id.String())
	return nil
}

func (r *InMemoryCampaignRepository) FindActive(ctx context.Context) ([]*campaigns.CampaignAggregate, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]*campaigns.CampaignAggregate, 0)
	for _, campaign := range r.campaigns {
		if campaign.IsCurrentlyActive() {
			result = append(result, campaign)
		}
	}
	return result, nil
}

func (r *InMemoryCampaignRepository) FindByStatus(ctx context.Context, status campaigns.CampaignStatus) ([]*campaigns.CampaignAggregate, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]*campaigns.CampaignAggregate, 0)
	for _, campaign := range r.campaigns {
		if campaign.Status().Equals(status) {
			result = append(result, campaign)
		}
	}
	return result, nil
}

func (r *InMemoryCampaignRepository) FindEligibleForTier(ctx context.Context, tier campaigns.Tier) ([]*campaigns.CampaignAggregate, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]*campaigns.CampaignAggregate, 0)
	for _, campaign := range r.campaigns {
		if campaign.IsEligible(tier) {
			result = append(result, campaign)
		}
	}
	return result, nil
}
