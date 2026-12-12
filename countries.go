package monerium

import (
	"context"
	"net/http"
)

// CountryRisk is the KYC/KYB risk category Monerium gives a country, for
// people of that nationality or people living there. The set is open:
// categories Monerium adds later decode unchanged, so keep a default branch
// when switching on a CountryRisk. The constants reflect the values observed
// on 2026-12-12.
type CountryRisk string

const (
	// CountryRiskLow is the low risk category.
	CountryRiskLow CountryRisk = "low"
	// CountryRiskMedium is the medium risk category.
	CountryRiskMedium CountryRisk = "medium"
	// CountryRiskHigh is the high risk category.
	CountryRiskHigh CountryRisk = "high"
	// CountryRiskRestricted means Monerium restricts the country.
	CountryRiskRestricted CountryRisk = "restricted"
	// CountryRiskProhibited means Monerium prohibits the country.
	CountryRiskProhibited CountryRisk = "prohibited"
)

// Country is a country Monerium supports, with its risk categories.
type Country struct {
	// Name is the country's name, such as "France".
	Name string `json:"name"`
	// Code is the ISO 3166-1 alpha-2 country code, such as "FR".
	Code string `json:"code"`
	// Nationality is the risk category for people of this nationality.
	Nationality CountryRisk `json:"nationality"`
	// Residency is the risk category for people living in this country.
	Residency CountryRisk `json:"residency"`
}

// countryList is the GET /countries response.
type countryList struct {
	Countries []Country `json:"countries"`
}

// ListCountries calls GET /countries and returns the countries Monerium
// supports with their KYC/KYB risk categories for nationality and residency.
// The endpoint is public, so the client needs no credentials. A non-2xx
// response returns an [*APIError].
func (c *Client) ListCountries(ctx context.Context) ([]Country, error) {
	var out countryList
	if err := c.do(ctx, http.MethodGet, "/countries", nil, nil, &out); err != nil {
		return nil, err
	}
	return out.Countries, nil
}
