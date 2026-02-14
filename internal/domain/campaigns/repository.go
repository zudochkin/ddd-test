package campaigns

import (
	"context"
	"errors"
)

// Repository errors
var (
	ErrCampaignNotFound = errors.New("campaign not found")
)

// CampaignRepository defines persistence operations for CampaignAggregate.
// Interface defined in domain layer; implementation in infrastructure.
type CampaignRepository interface {
	// Save persists the aggregate (create or update).
	Save(ctx context.Context, campaign *CampaignAggregate) error

	// FindByID retrieves a campaign by its ID.
	// Returns ErrCampaignNotFound if not found.
	FindByID(ctx context.Context, id CampaignID) (*CampaignAggregate, error)

	// Exists checks if a campaign with the given ID exists.
	Exists(ctx context.Context, id CampaignID) (bool, error)

	// Delete removes a campaign.
	Delete(ctx context.Context, id CampaignID) error

	// FindActive retrieves all currently active campaigns.
	FindActive(ctx context.Context) ([]*CampaignAggregate, error)

	// FindByStatus retrieves campaigns with a specific status.
	FindByStatus(ctx context.Context, status CampaignStatus) ([]*CampaignAggregate, error)

	// FindEligibleForTier retrieves active campaigns that include the given tier.
	FindEligibleForTier(ctx context.Context, tier Tier) ([]*CampaignAggregate, error)
}
