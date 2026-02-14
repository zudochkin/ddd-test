package campaigns

import (
	"context"
	"time"

	"github.com/zudochkin/ddd-test/internal/domain/campaigns"
)

// CampaignService handles use cases for the Campaigns bounded context.
type CampaignService struct {
	campaignRepo campaigns.CampaignRepository
}

// NewCampaignService creates a new CampaignService.
func NewCampaignService(campaignRepo campaigns.CampaignRepository) *CampaignService {
	return &CampaignService{
		campaignRepo: campaignRepo,
	}
}

// CreateCampaignCommand represents the command to create a new campaign.
type CreateCampaignCommand struct {
	Name          string
	Description   string
	StartDate     time.Time
	EndDate       time.Time
	EligibleTiers []string
}

// CreateCampaignResult represents the result of creating a campaign.
type CreateCampaignResult struct {
	CampaignID string
	Status     string
}

// CreateCampaign creates a new campaign.
func (s *CampaignService) CreateCampaign(ctx context.Context, cmd CreateCampaignCommand) (*CreateCampaignResult, error) {
	period, err := campaigns.NewDateRange(cmd.StartDate, cmd.EndDate)
	if err != nil {
		return nil, err
	}

	tiers := make([]campaigns.Tier, 0, len(cmd.EligibleTiers))
	for _, t := range cmd.EligibleTiers {
		tier, err := campaigns.ParseTier(t)
		if err != nil {
			return nil, err
		}
		tiers = append(tiers, tier)
	}

	campaignID := campaigns.GenerateCampaignID()
	campaign, err := campaigns.NewCampaign(campaignID, cmd.Name, cmd.Description, period, tiers)
	if err != nil {
		return nil, err
	}

	if err := s.campaignRepo.Save(ctx, campaign); err != nil {
		return nil, err
	}

	return &CreateCampaignResult{
		CampaignID: campaign.ID().String(),
		Status:     campaign.Status().String(),
	}, nil
}

// AddOfferCommand represents the command to add an offer to a campaign.
type AddOfferCommand struct {
	CampaignID     string
	Description    string
	DiscountType   string // "percentage" or "fixed"
	DiscountValue  int64
	Currency       string // only for fixed discount
	MaxRedemptions int
}

// AddOfferResult represents the result of adding an offer.
type AddOfferResult struct {
	OfferID string
}

// AddOffer adds an offer to a campaign.
func (s *CampaignService) AddOffer(ctx context.Context, cmd AddOfferCommand) (*AddOfferResult, error) {
	campaignID, err := campaigns.ParseCampaignID(cmd.CampaignID)
	if err != nil {
		return nil, err
	}

	campaign, err := s.campaignRepo.FindByID(ctx, campaignID)
	if err != nil {
		return nil, err
	}

	var discount campaigns.Discount
	if cmd.DiscountType == "percentage" {
		discount, err = campaigns.NewPercentageDiscount(cmd.DiscountValue)
	} else {
		discount, err = campaigns.NewFixedDiscount(cmd.DiscountValue, cmd.Currency)
	}
	if err != nil {
		return nil, err
	}

	offerID := campaigns.GenerateOfferID()
	offer, err := campaigns.NewOffer(offerID, cmd.Description, discount, cmd.MaxRedemptions)
	if err != nil {
		return nil, err
	}

	if err := campaign.AddOffer(offer); err != nil {
		return nil, err
	}

	if err := s.campaignRepo.Save(ctx, campaign); err != nil {
		return nil, err
	}

	return &AddOfferResult{
		OfferID: offer.ID().String(),
	}, nil
}

// ActivateCampaignCommand represents the command to activate a campaign.
type ActivateCampaignCommand struct {
	CampaignID string
}

// ActivateCampaign activates a draft campaign.
func (s *CampaignService) ActivateCampaign(ctx context.Context, cmd ActivateCampaignCommand) error {
	campaignID, err := campaigns.ParseCampaignID(cmd.CampaignID)
	if err != nil {
		return err
	}

	campaign, err := s.campaignRepo.FindByID(ctx, campaignID)
	if err != nil {
		return err
	}

	if err := campaign.Activate(); err != nil {
		return err
	}

	return s.campaignRepo.Save(ctx, campaign)
}

// EndCampaignCommand represents the command to end a campaign.
type EndCampaignCommand struct {
	CampaignID string
}

// EndCampaign terminates a campaign.
func (s *CampaignService) EndCampaign(ctx context.Context, cmd EndCampaignCommand) error {
	campaignID, err := campaigns.ParseCampaignID(cmd.CampaignID)
	if err != nil {
		return err
	}

	campaign, err := s.campaignRepo.FindByID(ctx, campaignID)
	if err != nil {
		return err
	}

	if err := campaign.End(); err != nil {
		return err
	}

	return s.campaignRepo.Save(ctx, campaign)
}

// CampaignDTO represents campaign data for external use.
type CampaignDTO struct {
	ID            string
	Name          string
	Description   string
	StartDate     time.Time
	EndDate       time.Time
	Status        string
	EligibleTiers []string
	OfferCount    int
}

// GetCampaign retrieves campaign details.
func (s *CampaignService) GetCampaign(ctx context.Context, campaignID string) (*CampaignDTO, error) {
	id, err := campaigns.ParseCampaignID(campaignID)
	if err != nil {
		return nil, err
	}

	campaign, err := s.campaignRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	tiers := make([]string, 0, len(campaign.EligibleTiers()))
	for _, t := range campaign.EligibleTiers() {
		tiers = append(tiers, t.String())
	}

	return &CampaignDTO{
		ID:            campaign.ID().String(),
		Name:          campaign.Name(),
		Description:   campaign.Description(),
		StartDate:     campaign.Period().Start(),
		EndDate:       campaign.Period().End(),
		Status:        campaign.Status().String(),
		EligibleTiers: tiers,
		OfferCount:    campaign.OfferCount(),
	}, nil
}

// GetEligibleCampaigns retrieves campaigns eligible for a member's tier.
func (s *CampaignService) GetEligibleCampaigns(ctx context.Context, tierName string) ([]*CampaignDTO, error) {
	tier, err := campaigns.ParseTier(tierName)
	if err != nil {
		return nil, err
	}

	campaignList, err := s.campaignRepo.FindEligibleForTier(ctx, tier)
	if err != nil {
		return nil, err
	}

	result := make([]*CampaignDTO, 0, len(campaignList))
	for _, c := range campaignList {
		tiers := make([]string, 0, len(c.EligibleTiers()))
		for _, t := range c.EligibleTiers() {
			tiers = append(tiers, t.String())
		}

		result = append(result, &CampaignDTO{
			ID:            c.ID().String(),
			Name:          c.Name(),
			Description:   c.Description(),
			StartDate:     c.Period().Start(),
			EndDate:       c.Period().End(),
			Status:        c.Status().String(),
			EligibleTiers: tiers,
			OfferCount:    c.OfferCount(),
		})
	}

	return result, nil
}
