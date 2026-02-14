package campaigns

import (
	"errors"
	"time"
)

// Errors for Campaign aggregate invariant violations
var (
	ErrCampaignNameEmpty        = errors.New("campaign name cannot be empty")
	ErrCampaignNoTiers          = errors.New("campaign must target at least one tier")
	ErrCampaignAlreadyActive    = errors.New("campaign is already active")
	ErrCampaignNotDraft         = errors.New("can only activate campaigns in draft status")
	ErrCampaignCannotModify     = errors.New("cannot modify active campaign")
	ErrOfferNotFound            = errors.New("offer not found")
	ErrCampaignAlreadyEnded     = errors.New("campaign has already ended")
)

// DomainEvent represents a domain event raised by aggregates.
type DomainEvent interface {
	OccurredAt() time.Time
}

// CampaignAggregate represents a promotional campaign in the loyalty program.
//
// Invariants:
// - INV-C1: Campaign must target at least one Tier - EligibleTiers cannot be empty
// - INV-C2: Campaign period must be valid - StartDate must be before EndDate
// - INV-C3: Active campaign cannot be modified - Must deactivate first
// - INV-C4: Campaign name cannot be empty
type CampaignAggregate struct {
	id            CampaignID
	name          string
	description   string
	period        DateRange
	eligibleTiers []Tier
	offers        []*Offer
	status        CampaignStatus
	createdAt     time.Time
	updatedAt     time.Time

	events []DomainEvent
}

// NewCampaign creates a new CampaignAggregate.
// Invariants enforced: INV-C1, INV-C2, INV-C4
func NewCampaign(
	id CampaignID,
	name string,
	description string,
	period DateRange,
	eligibleTiers []Tier,
) (*CampaignAggregate, error) {
	if name == "" {
		return nil, ErrCampaignNameEmpty
	}
	if len(eligibleTiers) == 0 {
		return nil, ErrCampaignNoTiers
	}

	now := time.Now()
	campaign := &CampaignAggregate{
		id:            id,
		name:          name,
		description:   description,
		period:        period,
		eligibleTiers: copyTiers(eligibleTiers),
		offers:        make([]*Offer, 0),
		status:        CampaignStatusDraft,
		createdAt:     now,
		updatedAt:     now,
		events:        make([]DomainEvent, 0),
	}

	campaign.raise(CampaignCreatedEvent{
		CampaignID:    id,
		Name:          name,
		EligibleTiers: eligibleTiers,
		Period:        period,
		occurredAt:    now,
	})

	return campaign, nil
}

// ReconstituteCampaign reconstructs a Campaign aggregate from persistence.
// Used by repository only. Skips validation as data is already valid.
func ReconstituteCampaign(
	id CampaignID,
	name string,
	description string,
	period DateRange,
	eligibleTiers []Tier,
	offers []*Offer,
	status CampaignStatus,
	createdAt time.Time,
	updatedAt time.Time,
) *CampaignAggregate {
	return &CampaignAggregate{
		id:            id,
		name:          name,
		description:   description,
		period:        period,
		eligibleTiers: eligibleTiers,
		offers:        offers,
		status:        status,
		createdAt:     createdAt,
		updatedAt:     updatedAt,
		events:        make([]DomainEvent, 0),
	}
}

func (c *CampaignAggregate) ID() CampaignID {
	return c.id
}

func (c *CampaignAggregate) Name() string {
	return c.name
}

func (c *CampaignAggregate) Description() string {
	return c.description
}

func (c *CampaignAggregate) Period() DateRange {
	return c.period
}

func (c *CampaignAggregate) Status() CampaignStatus {
	return c.status
}

func (c *CampaignAggregate) CreatedAt() time.Time {
	return c.createdAt
}

func (c *CampaignAggregate) UpdatedAt() time.Time {
	return c.updatedAt
}

// EligibleTiers returns a copy of eligible tiers.
func (c *CampaignAggregate) EligibleTiers() []Tier {
	return copyTiers(c.eligibleTiers)
}

// Offers returns a copy of all offers.
// Direct modification is not allowed; use aggregate methods.
func (c *CampaignAggregate) Offers() []*Offer {
	result := make([]*Offer, len(c.offers))
	copy(result, c.offers)
	return result
}

// AddOffer adds a new offer to the campaign.
// Invariant enforced: Active campaign cannot be modified (INV-C3)
func (c *CampaignAggregate) AddOffer(offer *Offer) error {
	if c.status.IsActive() {
		return ErrCampaignCannotModify
	}
	if c.status.IsEnded() {
		return ErrCampaignAlreadyEnded
	}

	c.offers = append(c.offers, offer)
	c.updatedAt = time.Now()

	c.raise(OfferAddedEvent{
		CampaignID: c.id,
		OfferID:    offer.ID(),
		occurredAt: time.Now(),
	})

	return nil
}

// RemoveOffer removes an offer from the campaign.
// Invariant enforced: Active campaign cannot be modified (INV-C3)
func (c *CampaignAggregate) RemoveOffer(offerID OfferID) error {
	if c.status.IsActive() {
		return ErrCampaignCannotModify
	}
	if c.status.IsEnded() {
		return ErrCampaignAlreadyEnded
	}

	for i, offer := range c.offers {
		if offer.ID().Equals(offerID) {
			c.offers = append(c.offers[:i], c.offers[i+1:]...)
			c.updatedAt = time.Now()
			return nil
		}
	}

	return ErrOfferNotFound
}

// Activate starts the campaign.
// Invariant enforced: Can only activate draft campaigns (INV-C3)
func (c *CampaignAggregate) Activate() error {
	if c.status.IsActive() {
		return ErrCampaignAlreadyActive
	}
	if !c.status.IsDraft() {
		return ErrCampaignNotDraft
	}

	c.status = CampaignStatusActive
	c.updatedAt = time.Now()

	c.raise(CampaignActivatedEvent{
		CampaignID: c.id,
		occurredAt: time.Now(),
	})

	return nil
}

// End terminates the campaign.
func (c *CampaignAggregate) End() error {
	if c.status.IsEnded() {
		return ErrCampaignAlreadyEnded
	}

	c.status = CampaignStatusEnded
	c.updatedAt = time.Now()

	c.raise(CampaignEndedEvent{
		CampaignID: c.id,
		occurredAt: time.Now(),
	})

	return nil
}

// IsEligible checks if a member with the given tier can participate.
func (c *CampaignAggregate) IsEligible(memberTier Tier) bool {
	if !c.status.IsActive() {
		return false
	}
	if !c.period.IsActive() {
		return false
	}

	for _, tier := range c.eligibleTiers {
		if tier.Equals(memberTier) {
			return true
		}
	}
	return false
}

// IsCurrentlyActive returns true if the campaign is active and within its period.
func (c *CampaignAggregate) IsCurrentlyActive() bool {
	return c.status.IsActive() && c.period.IsActive()
}

// OfferCount returns the number of offers in the campaign.
func (c *CampaignAggregate) OfferCount() int {
	return len(c.offers)
}

// FindOffer returns an offer by ID.
func (c *CampaignAggregate) FindOffer(offerID OfferID) (*Offer, error) {
	for _, offer := range c.offers {
		if offer.ID().Equals(offerID) {
			return offer, nil
		}
	}
	return nil, ErrOfferNotFound
}

// RedeemOffer records a redemption for a specific offer.
func (c *CampaignAggregate) RedeemOffer(offerID OfferID) error {
	if !c.status.IsActive() {
		return ErrCampaignCannotModify
	}

	offer, err := c.FindOffer(offerID)
	if err != nil {
		return err
	}

	if err := offer.RecordRedemption(); err != nil {
		return err
	}

	c.updatedAt = time.Now()
	return nil
}

// Events returns and clears pending domain events.
func (c *CampaignAggregate) Events() []DomainEvent {
	events := c.events
	c.events = make([]DomainEvent, 0)
	return events
}

func (c *CampaignAggregate) raise(event DomainEvent) {
	c.events = append(c.events, event)
}

func copyTiers(tiers []Tier) []Tier {
	result := make([]Tier, len(tiers))
	copy(result, tiers)
	return result
}
