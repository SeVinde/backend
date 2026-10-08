package search

import (
	"strings"

	"sevinde/internal/models"
	"sevinde/internal/serialize"
)

// ConditionLabels are the Romanian labels of listing conditions.
var ConditionLabels = map[string]string{
	models.ConditionNew:     "Nou",
	models.ConditionLikeNew: "Ca nou",
	models.ConditionUsed:    "Utilizat",
}

// PriceRangeLabel: "Sub 1 500 lei", "Peste 500 lei", "500 – 1 500 lei", "orice preț".
func PriceRangeLabel(minP, maxP *float64) string {
	switch {
	case minP != nil && maxP != nil:
		return serialize.FormatNumber(*minP) + " – " + serialize.PriceLabel(*maxP, models.CurrencyRON)
	case maxP != nil:
		return "Sub " + serialize.PriceLabel(*maxP, models.CurrencyRON)
	case minP != nil:
		return "Peste " + serialize.PriceLabel(*minP, models.CurrencyRON)
	}
	return "orice preț"
}

// Label describes the filters in Romanian, e.g.
// "Sub 1 500 lei · până la 5 km · Cluj-Napoca" or "Toată țara · orice preț".
// categoryName is appended when not empty.
func Label(f Filters, categoryName string) string {
	var parts []string
	price := PriceRangeLabel(f.MinPrice, f.MaxPrice)
	hasRadius := f.RadiusKm != nil && *f.RadiusKm > 0 && (f.City != "" || (f.Lat != nil && f.Lng != nil))
	if !hasRadius && f.City == "" {
		parts = append(parts, "Toată țara", price)
	} else {
		parts = append(parts, price)
		if hasRadius {
			parts = append(parts, "până la "+serialize.FormatNumber(*f.RadiusKm)+" km")
		}
		if f.City != "" {
			parts = append(parts, CanonicalCity(f.City))
		}
	}
	if categoryName != "" {
		parts = append(parts, categoryName)
	}
	if l, ok := ConditionLabels[f.Condition]; ok {
		parts = append(parts, l)
	}
	if f.AcceptsOffers != nil && *f.AcceptsOffers {
		parts = append(parts, "Acceptă oferte")
	}
	return strings.Join(parts, " · ")
}
