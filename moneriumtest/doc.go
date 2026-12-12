// Package moneriumtest is a fake Monerium API for testing code that uses
// a monerium.Client.
//
// [NewServer] starts the fake on a loopback HTTP server. Point a client at
// [Server.Environment] and close the server when the test ends:
//
//	srv := moneriumtest.NewServer()
//	defer srv.Close()
//	client, err := monerium.NewClient(srv.Environment(),
//		monerium.WithCredentials(monerium.Credentials{ClientID: "id", ClientSecret: "secret"}))
//
// Any non-empty client ID and secret work: the server answers every POST
// /auth/token with the same bearer token and refresh token, whatever the
// grant type, so [monerium.WithCredentials], [monerium.Client.Exchange] and
// [monerium.Client.ForUser] all work without setup. A client built with
// [monerium.WithTokenSource] sends no token request at all. The server never
// checks the bearer token on other routes; register a 401 to test one.
//
// Register the answer to each request your code makes with
// [Server.Respond], by exact method and URL path (the query string is
// ignored). The body is any value encoding/json encodes: a root model such
// as [monerium.Order], a slice of one for GET /tokens, an [Error] for a
// failure, or raw JSON as a [json.RawMessage]:
//
//	srv.Respond(http.MethodGet, "/orders/o1", http.StatusOK, monerium.Order{ID: "o1"})
//	srv.Respond(http.MethodPost, "/orders", http.StatusUnprocessableEntity,
//		moneriumtest.Error{Code: 422, Status: "Unprocessable Entity", Message: "invalid"})
//
// Monerium wraps some lists in an object, so register these endpoints with
// the matching envelope type: GET /profiles with [ProfileList], GET
// /addresses with [AddressList], GET /ibans with [IBANList], GET /orders
// with [OrderList], GET /countries with [CountryList] and GET /webhooks with
// [WebhookSubscriptionList].
//
// A request with no registered response gets a 404 [Error] naming its
// method and path, which the client returns as a [*monerium.APIError]
// matching [monerium.ErrNotFound]. Status codes that change a call's result,
// such as 202 for [monerium.Client.LinkAddress] or 304 (with a nil body) for
// [monerium.Client.RequestIBAN], are registered like any other.
//
// The server keeps no state: a POST never changes what a later GET returns,
// and the server does not echo request fields. [monerium.Client.PlaceOrder]
// flags a response whose order id differs from the id it sent in
// [monerium.PlaceOrderResult].DecodeError, so set
// [monerium.PlaceOrderRequest].ID to the ID of the order you register for
// POST /orders.
//
// The server only fakes the API. To test a webhook receiver, sign each
// delivery with [github.com/massigerardi/monerium-sdk/webhook.Sign] instead.
package moneriumtest
