package membership

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
)

// Errors for value object validation
var (
	ErrInvalidMemberID     = errors.New("invalid member ID")
	ErrInvalidCustomerID   = errors.New("customer ID cannot be empty")
	ErrInvalidTier         = errors.New("invalid tier")
	ErrInvalidMoney        = errors.New("invalid money amount")
	ErrInvalidActivityType = errors.New("invalid activity type")
	ErrCurrencyMismatch    = errors.New("cannot operate on different currencies")
)

// MemberID uniquely identifies a member in the loyalty program.
type MemberID struct {
	value uuid.UUID
}

func NewMemberID(value uuid.UUID) MemberID {
	return MemberID{value: value}
}

func GenerateMemberID() MemberID {
	return MemberID{value: uuid.New()}
}

func ParseMemberID(s string) (MemberID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return MemberID{}, ErrInvalidMemberID
	}
	return MemberID{value: id}, nil
}

func MustParseMemberID(s string) MemberID {
	id, err := ParseMemberID(s)
	if err != nil {
		panic(err)
	}
	return id
}

func (id MemberID) String() string {
	return id.value.String()
}

func (id MemberID) IsZero() bool {
	return id.value == uuid.Nil
}

func (id MemberID) Equals(other MemberID) bool {
	return id.value == other.value
}

// CustomerID references the external customer system.
type CustomerID struct {
	value string
}

func NewCustomerID(value string) (CustomerID, error) {
	if value == "" {
		return CustomerID{}, ErrInvalidCustomerID
	}
	return CustomerID{value: value}, nil
}

func MustCustomerID(value string) CustomerID {
	id, err := NewCustomerID(value)
	if err != nil {
		panic(err)
	}
	return id
}

func (id CustomerID) String() string {
	return id.value
}

func (id CustomerID) IsZero() bool {
	return id.value == ""
}

func (id CustomerID) Equals(other CustomerID) bool {
	return id.value == other.value
}

// Tier represents member status level in the loyalty program.
// Invariant: Tier must be one of Bronze, Silver, Gold, Platinum
// Invariant: Tier order is fixed: Bronze < Silver < Gold < Platinum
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

func (t Tier) IsHigherThan(other Tier) bool {
	return t.rank > other.rank
}

func (t Tier) IsLowerThan(other Tier) bool {
	return t.rank < other.rank
}

// NextTier returns the next tier in progression.
// Returns the same tier if already at Platinum.
func (t Tier) NextTier() Tier {
	switch t.value {
	case "bronze":
		return TierSilver
	case "silver":
		return TierGold
	case "gold":
		return TierPlatinum
	default:
		return TierPlatinum
	}
}

// PreviousTier returns the previous tier.
// Returns the same tier if already at Bronze.
func (t Tier) PreviousTier() Tier {
	switch t.value {
	case "platinum":
		return TierGold
	case "gold":
		return TierSilver
	case "silver":
		return TierBronze
	default:
		return TierBronze
	}
}

// Money represents a monetary amount with currency.
type Money struct {
	amount   int64
	currency string
}

func NewMoney(amount int64, currency string) (Money, error) {
	if currency == "" {
		return Money{}, ErrInvalidMoney
	}
	if len(currency) != 3 {
		return Money{}, ErrInvalidMoney
	}
	return Money{amount: amount, currency: currency}, nil
}

func MustMoney(amount int64, currency string) Money {
	m, err := NewMoney(amount, currency)
	if err != nil {
		panic(err)
	}
	return m
}

func USD(amount int64) Money {
	return MustMoney(amount, "USD")
}

func (m Money) Amount() int64 {
	return m.amount
}

func (m Money) Currency() string {
	return m.currency
}

func (m Money) Add(other Money) (Money, error) {
	if m.currency != other.currency {
		return Money{}, ErrCurrencyMismatch
	}
	return Money{amount: m.amount + other.amount, currency: m.currency}, nil
}

func (m Money) IsPositive() bool {
	return m.amount > 0
}

func (m Money) IsZero() bool {
	return m.amount == 0
}

func (m Money) Equals(other Money) bool {
	return m.amount == other.amount && m.currency == other.currency
}

func (m Money) String() string {
	dollars := m.amount / 100
	cents := m.amount % 100
	if cents < 0 {
		cents = -cents
	}
	sign := ""
	if m.amount < 0 {
		sign = "-"
	}
	return fmt.Sprintf("%s%d.%02d %s", sign, abs(dollars), cents, m.currency)
}

func abs(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}

// ActivityID uniquely identifies an activity.
type ActivityID struct {
	value uuid.UUID
}

func NewActivityID(value uuid.UUID) ActivityID {
	return ActivityID{value: value}
}

func GenerateActivityID() ActivityID {
	return ActivityID{value: uuid.New()}
}

func ParseActivityID(s string) (ActivityID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return ActivityID{}, errors.New("invalid activity ID")
	}
	return ActivityID{value: id}, nil
}

func MustParseActivityID(s string) ActivityID {
	id, err := ParseActivityID(s)
	if err != nil {
		panic(err)
	}
	return id
}

func (id ActivityID) String() string {
	return id.value.String()
}

func (id ActivityID) IsZero() bool {
	return id.value == uuid.Nil
}

func (id ActivityID) Equals(other ActivityID) bool {
	return id.value == other.value
}

// TransactionRef references an external transaction.
type TransactionRef struct {
	value string
}

func NewTransactionRef(value string) (TransactionRef, error) {
	if value == "" {
		return TransactionRef{}, errors.New("transaction reference cannot be empty")
	}
	return TransactionRef{value: value}, nil
}

func MustTransactionRef(value string) TransactionRef {
	ref, err := NewTransactionRef(value)
	if err != nil {
		panic(err)
	}
	return ref
}

func (ref TransactionRef) String() string {
	return ref.value
}

func (ref TransactionRef) Equals(other TransactionRef) bool {
	return ref.value == other.value
}

// ActivityType categorizes the type of activity.
type ActivityType struct {
	value string
}

var (
	ActivityTypePurchase = ActivityType{value: "purchase"}
	ActivityTypeRefund   = ActivityType{value: "refund"}
	ActivityTypeBonus    = ActivityType{value: "bonus"}
)

func ParseActivityType(s string) (ActivityType, error) {
	switch s {
	case "purchase":
		return ActivityTypePurchase, nil
	case "refund":
		return ActivityTypeRefund, nil
	case "bonus":
		return ActivityTypeBonus, nil
	default:
		return ActivityType{}, ErrInvalidActivityType
	}
}

func MustParseActivityType(s string) ActivityType {
	t, err := ParseActivityType(s)
	if err != nil {
		panic(err)
	}
	return t
}

func (t ActivityType) String() string {
	return t.value
}

func (t ActivityType) Equals(other ActivityType) bool {
	return t.value == other.value
}

func (t ActivityType) IsPurchase() bool {
	return t.value == "purchase"
}
