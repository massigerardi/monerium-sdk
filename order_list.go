package monerium

import (
	"context"
	"errors"
	"net/http"
	"net/url"
)

// ListOrdersOptions filters the orders [Client.ListOrders] returns. A
// zero-value field does not filter.
type ListOrdersOptions struct {
	// Address returns only orders for this wallet address. The sandbox has
	// been observed to return no orders for this filter, with the address
	// checksummed or lowercase, even when the address has orders; filter by
	// Profile instead.
	Address string
	// TxHash returns only orders with this on-chain transaction hash.
	TxHash string
	// Profile returns only orders of this profile ID.
	Profile string
	// Memo returns only orders with this payment reference.
	Memo string
	// State returns only orders in this state.
	State OrderState
}

// orderList is the GET /orders response.
type orderList struct {
	Orders []Order `json:"orders"`
}

// ListOrders calls GET /orders and returns the orders the client can access.
// Pass opts to filter by address, transaction hash, profile, memo and state;
// nil returns every order. The filters are sent exactly as given. A non-2xx
// response returns an [*APIError].
//
// Monerium has been reported to return no orders for the placed and pending
// state filters, so track in-flight orders by ID with [Client.GetOrder] and
// the order webhooks.
//
// The sandbox has also returned no orders for the address filter, even when
// the address has orders, and an unfiltered list may be capped and miss
// recent orders. Filter by Profile instead, and look single orders up by ID
// with [Client.GetOrder].
func (c *Client) ListOrders(ctx context.Context, opts *ListOrdersOptions) ([]Order, error) {
	var out orderList
	if err := c.do(ctx, http.MethodGet, "/orders", opts.query(), nil, &out); err != nil {
		return nil, err
	}
	return out.Orders, nil
}

// query returns the query parameters for opts, or nil when nothing filters.
func (opts *ListOrdersOptions) query() url.Values {
	if opts == nil {
		return nil
	}
	query := url.Values{}
	if opts.Address != "" {
		query.Set("address", opts.Address)
	}
	if opts.TxHash != "" {
		query.Set("txHash", opts.TxHash)
	}
	if opts.Profile != "" {
		query.Set("profile", opts.Profile)
	}
	if opts.Memo != "" {
		query.Set("memo", opts.Memo)
	}
	if opts.State != "" {
		query.Set("state", string(opts.State))
	}
	return query
}

// GetOrder calls GET /orders/{orderId} and returns the order. The ID is sent
// exactly as given. GetOrder returns an error without any network I/O when
// orderID is empty, "." or "..". A non-2xx response returns an [*APIError];
// a 404 matches [ErrNotFound].
func (c *Client) GetOrder(ctx context.Context, orderID string) (*Order, error) {
	segment, ok := pathSegment(orderID)
	if !ok {
		return nil, errors.New("monerium: GetOrder needs an order ID")
	}
	var out Order
	if err := c.do(ctx, http.MethodGet, "/orders/"+segment, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
