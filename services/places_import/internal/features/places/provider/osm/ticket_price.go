package places_osm_provider

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/domain"
)

// defaultTicketCurrency is assumed for a free place whose charge tag carries
// no usable currency, because place_ticket_prices requires a currency even for
// free prices.
const defaultTicketCurrency = "RUB"

// chargePattern splits an OSM charge value into a decimal amount and the
// remaining currency token, for example "300 RUB", "10.50€" or "300".
var chargePattern = regexp.MustCompile(`^([0-9]+(?:[.,][0-9]{1,2})?)(.*)$`)

// currencyCodes maps the tokens contributors write to ISO 4217 codes.
var currencyCodes = map[string]string{
	"rub": defaultTicketCurrency, "rur": defaultTicketCurrency, "руб": defaultTicketCurrency, "руб.": defaultTicketCurrency, "₽": defaultTicketCurrency,
	"eur": "EUR", "€": "EUR",
	"usd": "USD", "$": "USD",
}

// ticketPricesFor maps the OSM fee and charge tags onto an adult ticket price
// row. The amount is converted to minor units (hundredths), and the row is
// verified at the upstream timestamp. fallbackCurrency is used for a free
// place whose charge tag carries no currency; empty means RUB. It returns
// nothing when the price cannot be represented faithfully: a paid place
// without a parseable amount or currency, or a malformed amount.
func ticketPricesFor(tags map[string]string, sourceURL string, verifiedAt time.Time, fallbackCurrency string) []domain.TicketPrice {
	if fallbackCurrency == "" {
		fallbackCurrency = defaultTicketCurrency
	}
	fee := strings.ToLower(strings.TrimSpace(tags["fee"]))
	amount, currency, chargeOK := parseCharge(tags["charge"])

	price := domain.TicketPrice{
		VisitorCategory: domain.VisitorCategoryAdult,
		ValidFrom:       dateOf(verifiedAt),
		VerifiedAt:      verifiedAt,
		SourceURL:       &sourceURL,
	}

	switch {
	case fee == "no":
		if currency == "" {
			currency = fallbackCurrency
		}
		zero := int64(0)
		price.PriceStatus = domain.PriceStatusFree
		price.PriceMinorUnits = &zero
		price.Currency = &currency
	case chargeOK && currency != "":
		price.PriceStatus = domain.PriceStatusPaid
		price.PriceMinorUnits = &amount
		price.Currency = &currency
	default:
		return nil
	}

	if err := price.Validate(); err != nil {
		return nil
	}
	return []domain.TicketPrice{price}
}

// parseCharge parses an OSM charge value into minor units and an ISO currency
// code. The currency is empty when the token is missing or unknown.
func parseCharge(raw string) (int64, string, bool) {
	raw = strings.ToLower(strings.TrimSpace(raw))
	if raw == "" {
		return 0, "", false
	}
	match := chargePattern.FindStringSubmatch(raw)
	if match == nil {
		return 0, "", false
	}
	amount, ok := parseMinorUnits(match[1])
	if !ok {
		return 0, "", false
	}
	return amount, currencyCodes[strings.TrimSpace(match[2])], true
}

// parseMinorUnits converts a decimal amount such as "300" or "10.5" into
// hundredths, rejecting values that overflow int64.
func parseMinorUnits(value string) (int64, bool) {
	value = strings.ReplaceAll(value, ",", ".")
	whole, fraction, found := strings.Cut(value, ".")
	units, err := strconv.ParseInt(whole, 10, 64)
	if err != nil || units > math.MaxInt64/100 {
		return 0, false
	}
	if !found {
		return units * 100, true
	}
	fraction = (fraction + "00")[:2]
	minor, err := strconv.ParseInt(fraction, 10, 64)
	if err != nil {
		return 0, false
	}
	return units*100 + minor, true
}

// dateOf returns the UTC midnight of the timestamp.
func dateOf(value time.Time) time.Time {
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC)
}
