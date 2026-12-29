package places_osm_provider

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/domain"
)

func TestParseCharge(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		raw          string
		wantCurrency string
		wantAmount   int64
		wantOK       bool
	}{
		{name: "rubles", raw: "300 RUB", wantAmount: 30000, wantCurrency: "RUB", wantOK: true},
		{name: "attached code", raw: "300руб", wantAmount: 30000, wantCurrency: "RUB", wantOK: true},
		{name: "euro symbol", raw: "10.50 €", wantAmount: 1050, wantCurrency: "EUR", wantOK: true},
		{name: "comma decimals", raw: "10,5 eur", wantAmount: 1050, wantCurrency: "EUR", wantOK: true},
		{name: "dollar", raw: "5$", wantAmount: 500, wantCurrency: "USD", wantOK: true},
		{name: "amount only", raw: "300", wantAmount: 30000, wantOK: true},
		{name: "unknown currency token", raw: "300 zł", wantAmount: 30000, wantOK: true},
		{name: "leading currency", raw: "$5", wantOK: false},
		{name: "words first", raw: "adult 300 RUB", wantOK: false},
		{name: "not a number", raw: "free", wantOK: false},
		{name: "empty", raw: "", wantOK: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			amount, currency, ok := parseCharge(tt.raw)

			require.Equal(t, tt.wantOK, ok)
			if !tt.wantOK {
				return
			}
			assert.Equal(t, tt.wantAmount, amount)
			assert.Equal(t, tt.wantCurrency, currency)
		})
	}
}

func TestTicketPricesFor(t *testing.T) {
	t.Parallel()

	verifiedAt := time.Date(2026, time.May, 1, 10, 0, 0, 0, time.UTC)
	const sourceURL = "https://www.openstreetmap.org/node/42"

	tests := []struct {
		want    *domain.TicketPrice
		tags    map[string]string
		name    string
		wantLen int
	}{
		{
			name:    "free place",
			tags:    map[string]string{"fee": "no"},
			wantLen: 1,
			want: &domain.TicketPrice{
				VisitorCategory: domain.VisitorCategoryAdult,
				PriceStatus:     domain.PriceStatusFree,
				Currency:        new("RUB"),
				ValidFrom:       dateOf(verifiedAt),
				VerifiedAt:      verifiedAt,
				SourceURL:       new(sourceURL),
			},
		},
		{
			name:    "free place with a charge currency",
			tags:    map[string]string{"fee": "no", "charge": "0 EUR"},
			wantLen: 1,
			want: &domain.TicketPrice{
				VisitorCategory: domain.VisitorCategoryAdult,
				PriceStatus:     domain.PriceStatusFree,
				Currency:        new("EUR"),
				ValidFrom:       dateOf(verifiedAt),
				VerifiedAt:      verifiedAt,
				SourceURL:       new(sourceURL),
			},
		},
		{
			name:    "paid place with a charge",
			tags:    map[string]string{"fee": "yes", "charge": "300 RUB"},
			wantLen: 1,
			want: &domain.TicketPrice{
				VisitorCategory: domain.VisitorCategoryAdult,
				PriceStatus:     domain.PriceStatusPaid,
				PriceMinorUnits: new(int64(30000)),
				Currency:        new("RUB"),
				ValidFrom:       dateOf(verifiedAt),
				VerifiedAt:      verifiedAt,
				SourceURL:       new(sourceURL),
			},
		},
		{
			name:    "charge without a fee tag implies paid",
			tags:    map[string]string{"charge": "10 EUR"},
			wantLen: 1,
			want: &domain.TicketPrice{
				VisitorCategory: domain.VisitorCategoryAdult,
				PriceStatus:     domain.PriceStatusPaid,
				PriceMinorUnits: new(int64(1000)),
				Currency:        new("EUR"),
				ValidFrom:       dateOf(verifiedAt),
				VerifiedAt:      verifiedAt,
				SourceURL:       new(sourceURL),
			},
		},
		{
			name:    "paid place without a charge has no faithful row",
			tags:    map[string]string{"fee": "yes"},
			wantLen: 0,
		},
		{
			name:    "charge without a known currency has no row",
			tags:    map[string]string{"fee": "yes", "charge": "300 zł"},
			wantLen: 0,
		},
		{
			name:    "no fee tags",
			tags:    map[string]string{},
			wantLen: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			prices := ticketPricesFor(tt.tags, sourceURL, verifiedAt, "")

			require.Len(t, prices, tt.wantLen)
			if tt.wantLen == 0 {
				return
			}
			price := prices[0]
			want := *tt.want
			if want.PriceMinorUnits == nil {
				want.PriceMinorUnits = new(int64(0))
			}
			assert.Equal(t, want.VisitorCategory, price.VisitorCategory)
			assert.Equal(t, want.PriceStatus, price.PriceStatus)
			assert.Equal(t, *want.PriceMinorUnits, *price.PriceMinorUnits)
			assert.Equal(t, *want.Currency, *price.Currency)
			assert.Equal(t, want.ValidFrom, price.ValidFrom)
			assert.Equal(t, want.VerifiedAt, price.VerifiedAt)
			assert.Equal(t, *want.SourceURL, *price.SourceURL)
			require.NoError(t, price.Validate())
		})
	}
}

// FuzzTicketPricesFor checks that every generated row satisfies the database
// price contract and that at most one row is ever produced.
func FuzzTicketPricesFor(f *testing.F) {
	f.Add("no", "")
	f.Add("yes", "300 RUB")
	f.Add("", "10,50 €")
	f.Add("yes", "free")
	f.Add("", "")

	verifiedAt := time.Date(2026, time.May, 1, 10, 0, 0, 0, time.UTC)
	f.Fuzz(func(t *testing.T, fee, charge string) {
		tags := map[string]string{"fee": fee, "charge": charge}
		prices := ticketPricesFor(tags, "https://osm.example/node/1", verifiedAt, "")
		require.LessOrEqual(t, len(prices), 1)
		for _, price := range prices {
			require.NoError(t, price.Validate())
		}
	})
}

func BenchmarkTicketPricesFor(b *testing.B) {
	tags := map[string]string{"fee": "yes", "charge": "300 RUB"}
	verifiedAt := time.Date(2026, time.May, 1, 10, 0, 0, 0, time.UTC)
	b.ReportAllocs()
	for b.Loop() {
		ticketPricesFor(tags, "https://osm.example/node/1", verifiedAt, "")
	}
}
