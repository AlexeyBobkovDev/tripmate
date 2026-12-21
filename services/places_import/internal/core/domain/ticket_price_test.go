package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/errors"
)

func TestTicketPrice_Validate(t *testing.T) {
	t.Parallel()

	amount := func(value int64) *int64 { return &value }
	currency := func(value string) *string { return &value }
	verified := time.Date(2026, time.December, 17, 12, 0, 0, 0, time.UTC)
	validFrom := time.Date(2026, time.December, 17, 0, 0, 0, 0, time.UTC)

	paid := func() TicketPrice {
		return TicketPrice{
			VisitorCategory: VisitorCategoryAdult,
			PriceStatus:     PriceStatusPaid,
			PriceMinorUnits: amount(30000),
			Currency:        currency("RUB"),
			ValidFrom:       validFrom,
			VerifiedAt:      verified,
		}
	}

	tests := []struct {
		mutate  func(price *TicketPrice)
		wantErr error
		name    string
	}{
		{name: "paid price", mutate: func(*TicketPrice) {}},
		{
			name: "free price",
			mutate: func(p *TicketPrice) {
				p.PriceStatus = PriceStatusFree
				*p.PriceMinorUnits = 0
			},
		},
		{
			name: "unknown price",
			mutate: func(p *TicketPrice) {
				p.PriceStatus = PriceStatusUnknown
				p.PriceMinorUnits = nil
				p.Currency = nil
			},
		},
		{
			name: "paid without an amount",
			mutate: func(p *TicketPrice) {
				p.PriceMinorUnits = nil
			},
			wantErr: core_errors.ErrInvalidPrice,
		},
		{
			name: "paid zero",
			mutate: func(p *TicketPrice) {
				*p.PriceMinorUnits = 0
			},
			wantErr: core_errors.ErrInvalidPrice,
		},
		{
			name: "paid without a currency",
			mutate: func(p *TicketPrice) {
				p.Currency = nil
			},
			wantErr: core_errors.ErrInvalidPrice,
		},
		{
			name: "free with a non-zero amount",
			mutate: func(p *TicketPrice) {
				p.PriceStatus = PriceStatusFree
			},
			wantErr: core_errors.ErrInvalidPrice,
		},
		{
			name: "unknown with an amount",
			mutate: func(p *TicketPrice) {
				p.PriceStatus = PriceStatusUnknown
			},
			wantErr: core_errors.ErrInvalidPrice,
		},
		{
			name: "lowercase currency",
			mutate: func(p *TicketPrice) {
				*p.Currency = "rub"
			},
			wantErr: core_errors.ErrInvalidCurrency,
		},
		{
			name: "unsupported visitor category",
			mutate: func(p *TicketPrice) {
				p.VisitorCategory = "veteran"
			},
			wantErr: core_errors.ErrInvalidVisitorCategory,
		},
		{
			name: "unsupported price status",
			mutate: func(p *TicketPrice) {
				p.PriceStatus = "maybe"
			},
			wantErr: core_errors.ErrInvalidPriceStatus,
		},
		{
			name: "valid until before valid from",
			mutate: func(p *TicketPrice) {
				until := p.ValidFrom.AddDate(0, 0, -1)
				p.ValidTo = &until
			},
			wantErr: core_errors.ErrInvalidValidUntil,
		},
		{
			name: "bad source",
			mutate: func(p *TicketPrice) {
				bad := "osm node 42"
				p.SourceURL = &bad
			},
			wantErr: core_errors.ErrInvalidWebsiteURL,
		},
		{
			name: "missing verified at",
			mutate: func(p *TicketPrice) {
				p.VerifiedAt = time.Time{}
			},
			wantErr: core_errors.ErrInvalidVerifiedAt,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			price := paid()
			tt.mutate(&price)

			err := price.Validate()

			if tt.wantErr == nil {
				require.NoError(t, err)
				return
			}
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}
