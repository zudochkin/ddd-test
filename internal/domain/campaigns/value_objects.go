package campaigns

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Errors for value object validation
var (
	ErrInvalidCampaignID     = errors.New("invalid campaign ID")
	ErrInvalidOfferID        = errors.New("invalid offer ID")
	ErrInvalidDateRange      = errors.New("end date must be after start date")
	ErrInvalidCampaignStatus = errors.New("invalid campaign status")
	ErrInvalidDiscount       = errors.New("invalid discount value")
	ErrInvalidTier           = errors.New("invalid tier")
)

// CampaignID uniquely identifies a campaign.
type CampaignID struct {
	value uuid.UUID
}

func NewCampaignID(value uuid.UUID) CampaignID {
	return CampaignID{value: value}
}

func GenerateCampaignID() CampaignID {
	return CampaignID{value: uuid.New()}
}

func ParseCampaignID(s string) (CampaignID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return CampaignID{}, ErrInvalidCampaignID
	}
	return CampaignID{value: id}, nil
}

func MustParseCampaignID(s string) CampaignID {
	id, err := ParseCampaignID(s)
	if err != nil {
		panic(err)
	}
	return id
}

func (id CampaignID) String() string {
	return id.value.String()
}

func (id CampaignID) IsZero() bool {
	return id.value == uuid.Nil
}

func (id CampaignID) Equals(other CampaignID) bool {
	return id.value == other.value
}

// OfferID uniquely identifies an offer within a campaign.
type OfferID struct {
	value uuid.UUID
}

func NewOfferID(value uuid.UUID) OfferID {
	return OfferID{value: value}
}

func GenerateOfferID() OfferID {
	return OfferID{value: uuid.New()}
}

func ParseOfferID(s string) (OfferID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return OfferID{}, ErrInvalidOfferID
	}
	return OfferID{value: id}, nil
}

func MustParseOfferID(s string) OfferID {
	id, err := ParseOfferID(s)
	if err != nil {
		panic(err)
	}
	return id
}

func (id OfferID) String() string {
	return id.value.String()
}

func (id OfferID) IsZero() bool {
	return id.value == uuid.Nil
}

func (id OfferID) Equals(other OfferID) bool {
	return id.value == other.value
}

// DateRange represents a time period for campaign validity.
// Invariant: End date must be after start date.
type DateRange struct {
	start time.Time
	end   time.Time
}

func NewDateRange(start, end time.Time) (DateRange, error) {
	if end.Before(start) || end.Equal(start) {
		return DateRange{}, ErrInvalidDateRange
	}
	return DateRange{start: start, end: end}, nil
}

func MustDateRange(start, end time.Time) DateRange {
	r, err := NewDateRange(start, end)
	if err != nil {
		panic(err)
	}
	return r
}

func (r DateRange) Start() time.Time {
	return r.start
}

func (r DateRange) End() time.Time {
	return r.end
}

func (r DateRange) Contains(t time.Time) bool {
	return !t.Before(r.start) && !t.After(r.end)
}

func (r DateRange) IsActive() bool {
	now := time.Now()
	return r.Contains(now)
}

func (r DateRange) HasEnded() bool {
	return time.Now().After(r.end)
}

func (r DateRange) HasNotStarted() bool {
	return time.Now().Before(r.start)
}

func (r DateRange) Duration() time.Duration {
	return r.end.Sub(r.start)
}

func (r DateRange) Equals(other DateRange) bool {
	return r.start.Equal(other.start) && r.end.Equal(other.end)
}

func (r DateRange) String() string {
	return fmt.Sprintf("%s to %s", r.start.Format("2006-01-02"), r.end.Format("2006-01-02"))
}

// CampaignStatus represents the lifecycle state of a campaign.
type CampaignStatus struct {
	value string
}

var (
	CampaignStatusDraft  = CampaignStatus{value: "draft"}
	CampaignStatusActive = CampaignStatus{value: "active"}
	CampaignStatusEnded  = CampaignStatus{value: "ended"}
)

func ParseCampaignStatus(s string) (CampaignStatus, error) {
	switch s {
	case "draft":
		return CampaignStatusDraft, nil
	case "active":
		return CampaignStatusActive, nil
	case "ended":
		return CampaignStatusEnded, nil
	default:
		return CampaignStatus{}, ErrInvalidCampaignStatus
	}
}

func MustParseCampaignStatus(s string) CampaignStatus {
	s_, err := ParseCampaignStatus(s)
	if err != nil {
		panic(err)
	}
	return s_
}

func (s CampaignStatus) String() string {
	return s.value
}

func (s CampaignStatus) Equals(other CampaignStatus) bool {
	return s.value == other.value
}

func (s CampaignStatus) IsDraft() bool {
	return s.value == "draft"
}

func (s CampaignStatus) IsActive() bool {
	return s.value == "active"
}

func (s CampaignStatus) IsEnded() bool {
	return s.value == "ended"
}

// Tier represents member status level (shared with membership BC).
type Tier struct {
	value string
	rank  int
}

var (
	TierBronze   = Tier{value: "bronze", rank: 1}
	TierSilver   = Tier{value: "silver", rank: 2}
	TierGold     = Tier{value: "gold", rank: 3}
	TierPlatinum = Tier{value: "platinum", rank: 4}
)

func ParseTier(s string) (Tier, error) {
	switch s {
	case "bronze":
		return TierBronze, nil
	case "silver":
		return TierSilver, nil
	case "gold":
		return TierGold, nil
	case "platinum":
		return TierPlatinum, nil
	default:
		return Tier{}, ErrInvalidTier
	}
}

func MustParseTier(s string) Tier {
	t, err := ParseTier(s)
	if err != nil {
		panic(err)
	}
	return t
}

func (t Tier) String() string {
	return t.value
}

func (t Tier) Rank() int {
	return t.rank
}

func (t Tier) Equals(other Tier) bool {
	return t.value == other.value
}

// Discount represents a discount value (percentage or fixed amount).
type Discount struct {
	discountType string // "percentage" or "fixed"
	value        int64  // percentage (0-100) or cents
	currency     string // only for fixed discount
}

func NewPercentageDiscount(percentage int64) (Discount, error) {
	if percentage < 0 || percentage > 100 {
		return Discount{}, ErrInvalidDiscount
	}
	return Discount{discountType: "percentage", value: percentage}, nil
}

func MustPercentageDiscount(percentage int64) Discount {
	d, err := NewPercentageDiscount(percentage)
	if err != nil {
		panic(err)
	}
	return d
}

func NewFixedDiscount(amount int64, currency string) (Discount, error) {
	if amount <= 0 {
		return Discount{}, ErrInvalidDiscount
	}
	if len(currency) != 3 {
		return Discount{}, ErrInvalidDiscount
	}
	return Discount{discountType: "fixed", value: amount, currency: currency}, nil
}

func MustFixedDiscount(amount int64, currency string) Discount {
	d, err := NewFixedDiscount(amount, currency)
	if err != nil {
		panic(err)
	}
	return d
}

func (d Discount) IsPercentage() bool {
	return d.discountType == "percentage"
}

func (d Discount) IsFixed() bool {
	return d.discountType == "fixed"
}

func (d Discount) Value() int64 {
	return d.value
}

func (d Discount) Currency() string {
	return d.currency
}

func (d Discount) Equals(other Discount) bool {
	return d.discountType == other.discountType &&
		d.value == other.value &&
		d.currency == other.currency
}

func (d Discount) String() string {
	if d.IsPercentage() {
		return fmt.Sprintf("%d%%", d.value)
	}
	return fmt.Sprintf("%d.%02d %s", d.value/100, d.value%100, d.currency)
}
