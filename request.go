package monerium

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const (
	// acceptHeaderV2 selects version 2 of the Monerium API.
	acceptHeaderV2 = "application/vnd.monerium.api-v2+json"
	// maxDrainBytes bounds how much unread response body is discarded
	// before closing, so the connection can be reused.
	maxDrainBytes = 64 << 10
)

// do sends one request and decodes a 2xx JSON response into out, unless out
// is nil. An empty 2xx body decodes to nothing and leaves out unchanged. Any
// other status returns an *APIError. path is an escaped API path starting
// with "/". The request is sent exactly once; the core never retries.
func (c *Client) do(ctx context.Context, method, path string, query url.Values, body, out any) error {
	_, err := c.doStatus(ctx, method, path, query, body, out)
	return err
}

// doStatus is do that also returns the 2xx status code of the response, for
// endpoints whose 2xx statuses mean different outcomes. When a 2xx response
// body fails to decode, the status is that 2xx code alongside the error, so
// the caller knows the request succeeded; on any other error it is 0.
func (c *Client) doStatus(ctx context.Context, method, path string, query url.Values, body, out any) (int, error) {
	req, err := c.newRequest(ctx, method, path, query, body)
	if err != nil {
		return 0, err
	}
	return c.receive(req, out)
}

// doEncoded is do for a body already encoded as contentType, such as a
// multipart form. The body is sent as given, with its Content-Length.
func (c *Client) doEncoded(ctx context.Context, method, path, contentType string, body []byte, out any) error {
	req, err := c.newBodyRequest(ctx, method, path, nil, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", contentType)
	_, err = c.receive(req, out)
	return err
}

// receive sends req once, decodes a 2xx JSON response into out, unless out
// is nil, and returns the 2xx status code. Any other status returns an
// *APIError. A decode error comes with the 2xx status code; any other error
// with status 0.
func (c *Client) receive(req *http.Request, out any) (int, error) {
	resp, err := c.send(req)
	if err != nil {
		return 0, err
	}
	defer drainAndClose(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return 0, newAPIError(req, resp)
	}
	if out == nil {
		return resp.StatusCode, nil
	}
	err = json.NewDecoder(resp.Body).Decode(out)
	if err != nil && !errors.Is(err, io.EOF) {
		return resp.StatusCode, fmt.Errorf("monerium: %s %s: decode response: %w", req.Method, req.URL.Path, err)
	}
	return resp.StatusCode, nil
}

// newRequest builds a request for path under the base URL, bound to ctx.
// A non-nil body is sent as JSON.
func (c *Client) newRequest(ctx context.Context, method, path string, query url.Values, body any) (*http.Request, error) {
	bodyReader, err := encodeBody(body)
	if err != nil {
		return nil, fmt.Errorf("monerium: %s %s: encode request: %w", method, path, err)
	}
	req, err := c.newBodyRequest(ctx, method, path, query, bodyReader)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return req, nil
}

// newBodyRequest builds a request for path under the base URL that sends
// body, bound to ctx. path must start with "/", so the request can never go
// to a host other than the base URL's.
func (c *Client) newBodyRequest(ctx context.Context, method, path string, query url.Values, body io.Reader) (*http.Request, error) {
	if !strings.HasPrefix(path, "/") {
		return nil, fmt.Errorf("monerium: %s %s: path does not start with /", method, path)
	}
	requestURL := c.baseURL + path
	if encoded := query.Encode(); encoded != "" {
		requestURL += "?" + encoded
	}
	req, err := http.NewRequestWithContext(ctx, method, requestURL, body)
	if err != nil {
		return nil, fmt.Errorf("monerium: %s %s: %w", method, path, unwrapURLError(err))
	}
	return req, nil
}

// pathSegment returns value escaped for use as one URL path segment. It
// reports false, and does no I/O, when value trimmed of whitespace is empty,
// "." or "..", which would not name a resource. Values that only contain
// dots, such as "..." or "../a", are escaped like any other value.
func pathSegment(value string) (string, bool) {
	switch strings.TrimSpace(value) {
	case "", ".", "..":
		return "", false
	}
	return url.PathEscape(value), true
}

// send sets the v2 Accept and the User-Agent headers on req and sends it
// once. A failed token request returns an *APIError for the token response.
// Transport errors carry the method and path, never the query string.
func (c *Client) send(req *http.Request) (*http.Response, error) {
	req.Header.Set("Accept", acceptHeaderV2)
	req.Header.Set("User-Agent", c.userAgent)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		cause := unwrapURLError(err)
		if apiErr := newTokenAPIError(cause); apiErr != nil {
			return nil, apiErr
		}
		return nil, fmt.Errorf("monerium: %s %s: %w", req.Method, req.URL.Path, cause)
	}
	return resp, nil
}

// encodeBody returns body encoded as JSON, or no reader when body is nil.
func encodeBody(body any) (io.Reader, error) {
	if body == nil {
		return nil, nil
	}
	encoded, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	return bytes.NewReader(encoded), nil
}

// unwrapURLError returns the cause beneath every *url.Error in err, whose
// own text repeats the full URL including the query string, and any other
// error unchanged. Token requests nest a second *url.Error, for example one
// naming the Location of a refused redirect.
func unwrapURLError(err error) error {
	var urlErr *url.Error
	for errors.As(err, &urlErr) {
		err = urlErr.Err
	}
	return err
}

// drainAndClose discards up to maxDrainBytes of unread body and closes it.
// Both errors are ignored: the response has already been handled, and they
// only affect whether the connection is reused.
func drainAndClose(body io.ReadCloser) {
	_, _ = io.Copy(io.Discard, io.LimitReader(body, maxDrainBytes))
	_ = body.Close()
}
