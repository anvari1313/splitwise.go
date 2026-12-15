package splitwise

import (
	"context"
	"net/http"
)

// Currencies methods related to supported currencies
type Currencies interface {
	// Currencies returns a list of all currencies allowed by the system. These are mostly ISO 4217 codes, but we do
	//sometimes use pending codes or unofficial, colloquial codes (like BTC instead of XBT for Bitcoin)
	Currencies(ctx context.Context) ([]Currency, error)
}

type Currency struct {
	CurrencyCode string `json:"currency_code"`
	Unit         string `json:"unit"`
}

type currenciesResponse struct {
	Currencies []Currency `json:"currencies"`
}

// Currencies returns a list of all currencies allowed by the system. These are mostly ISO 4217 codes, but we do
// sometimes use pending codes or unofficial, colloquial codes (like BTC instead of XBT for Bitcoin)
func (c client) Currencies(ctx context.Context) ([]Currency, error) {
	var response currenciesResponse
	err := c.doRequest(ctx, http.MethodGet, "/get_currencies", nil, nil, &response)
	if err != nil {
		return nil, err
	}

	return response.Currencies, nil
}
