package campaigns

import (
	"errors"
	"time"
)

// Errors for Offer entity
var (
	ErrOfferDescriptionEmpty    = errors.New("offer description cannot be empty")
	ErrOfferMaxRedemptionsInvalid = errors.New("max redemptions must be positive or zero for unlimited")
)

// Offer represents a specific promotional offer within a Campaign aggregate.
// This is a child entity, accessed only through the aggregate root.
type Offer struct {
	id             OfferID
	description    string
	discount       Discount
	maxRedemptions int // 0 = unlimited
	redemptionCount int
	createdAt      time.Time
	updatedAt      time.Time
}

// NewOffer creates a new Offer entity.
// Called internally by the Campaign aggregate root.
func NewOffer(
	id OfferID,
	description string,
	discount Discount,
	maxRedemptions int,
) (*Offer, error) {
	if description == "" {
		return nil, ErrOfferDescriptionEmpty
	}
	if maxRedemptions < 0 {
		return nil, ErrOfferMaxRedemptionsInvalid
	}

	now := time.Now()
	return &Offer{
		id:             id,
		description:    description,
		discount:       discount,
		maxRedemptions: maxRedemptions,
		redemptionCount: 0,
		createdAt:      now,
		updatedAt:      now,
	}, nil
}

// ReconstituteOffer reconstructs an Offer from persistence.
func ReconstituteOffer(
	id OfferID,
	description string,
	discount Discount,
	maxRedemptions int,
	redemptionCount int,
	createdAt time.Time,
	updatedAt time.Time,
) *Offer {
	return &Offer{
		id:             id,
		description:    description,
		discount:       discount,
		maxRedemptions: maxRedemptions,
		redemptionCount: redemptionCount,
		createdAt:      createdAt,
		updatedAt:      updatedAt,
	}
}

func (o *Offer) ID() OfferID {
	return o.id
}

func (o *Offer) Description() string {
	return o.description
}

func (o *Offer) Discount() Discount {
	return o.discount
}

func (o *Offer) MaxRedemptions() int {
	return o.maxRedemptions
}

func (o *Offer) RedemptionCount() int {
	return o.redemptionCount
}

func (o *Offer) CreatedAt() time.Time {
	return o.createdAt
}

func (o *Offer) UpdatedAt() time.Time {
	return o.updatedAt
}

// IsUnlimited returns true if the offer has no redemption limit.
func (o *Offer) IsUnlimited() bool {
	return o.maxRedemptions == 0
}

// HasRedemptionsAvailable returns true if more redemptions are possible.
func (o *Offer) HasRedemptionsAvailable() bool {
	if o.IsUnlimited() {
		return true
	}
	return o.redemptionCount < o.maxRedemptions
}

// RemainingRedemptions returns the number of redemptions left.
// Returns -1 for unlimited offers.
func (o *Offer) RemainingRedemptions() int {
	if o.IsUnlimited() {
		return -1
	}
	return o.maxRedemptions - o.redemptionCount
}

// RecordRedemption increments the redemption count.
// Should be called through CampaignAggregate methods.
func (o *Offer) RecordRedemption() error {
	if !o.HasRedemptionsAvailable() {
		return errors.New("no redemptions available")
	}
	o.redemptionCount++
	o.updatedAt = time.Now()
	return nil
}

// Equals checks if two offers have the same identity.
func (o *Offer) Equals(other *Offer) bool {
	if other == nil {
		return false
	}
	return o.id.Equals(other.id)
}
