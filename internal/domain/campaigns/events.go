package campaigns

import "time"

// CampaignCreatedEvent is raised when a new campaign is created.
type CampaignCreatedEvent struct {
	CampaignID    CampaignID
	Name          string
	EligibleTiers []Tier
	Period        DateRange
	occurredAt    time.Time
}

func (e CampaignCreatedEvent) OccurredAt() time.Time {
	return e.occurredAt
}

// CampaignActivatedEvent is raised when a campaign is activated.
type CampaignActivatedEvent struct {
	CampaignID CampaignID
	occurredAt time.Time
}

func (e CampaignActivatedEvent) OccurredAt() time.Time {
	return e.occurredAt
}

// CampaignEndedEvent is raised when a campaign is terminated.
type CampaignEndedEvent struct {
	CampaignID CampaignID
	occurredAt time.Time
}

func (e CampaignEndedEvent) OccurredAt() time.Time {
	return e.occurredAt
}

// OfferAddedEvent is raised when an offer is added to a campaign.
type OfferAddedEvent struct {
	CampaignID CampaignID
	OfferID    OfferID
	occurredAt time.Time
}

func (e OfferAddedEvent) OccurredAt() time.Time {
	return e.occurredAt
}
