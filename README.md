# Loyalty Program - DDD Example

A Domain-Driven Design implementation of a loyalty program in Go.

## Domain Overview

```
┌─────────────────┐         ┌─────────────────┐
│   Membership    │◄───────►│    Campaigns    │
│     (Core)      │         │     (Core)      │
│                 │         │                 │
│ • Member        │         │ • Campaign      │
│ • Activity      │         │ • Offer         │
│ • Tier/Status   │         │ • Eligibility   │
└─────────────────┘         └─────────────────┘
```

## Project Structure

```
internal/
├── domain/           # Core business logic (no external dependencies)
│   ├── membership/   # Member aggregate, activities, tiers
│   └── campaigns/    # Campaign aggregate, offers
├── application/      # Use cases, orchestration
│   ├── membership/   # MembershipService
│   └── campaigns/    # CampaignService
└── infrastructure/   # Repository implementations
    └── persistence/
```

## Key Concepts

### Membership Bounded Context

- **Member** (Aggregate Root) - Loyalty program participant
- **Activity** (Entity) - Recorded transaction events
- **Tier** (Value Object) - Bronze, Silver, Gold, Platinum

### Campaigns Bounded Context

- **Campaign** (Aggregate Root) - Promotional campaign
- **Offer** (Entity) - Discount or reward within a campaign
- **DateRange** (Value Object) - Campaign validity period

## Invariants

| Aggregate | Rule |
|-----------|------|
| Member | No duplicate transactions |
| Member | Sequential tier progression only |
| Campaign | Must target at least one tier |
| Campaign | Active campaigns cannot be modified |

## Usage

```go
// Create services
memberRepo := persistence.NewInMemoryMemberRepository()
memberService := membership.NewMembershipService(memberRepo)

// Enroll a member
result, err := memberService.EnrollMember(ctx, membership.EnrollMemberCommand{
    CustomerID: "cust-123",
})

// Record activity
err = memberService.RecordActivity(ctx, membership.RecordActivityCommand{
    MemberID:       result.MemberID,
    TransactionRef: "tx-456",
    Amount:         5000, // cents
    Currency:       "USD",
    ActivityType:   "purchase",
    OccurredAt:     time.Now(),
})

// Promote member
err = memberService.PromoteMember(ctx, membership.PromoteMemberCommand{
    MemberID: result.MemberID,
})
```

## Build

```bash
go build ./...
```

## Run Tests

```bash
go test ./...
```
