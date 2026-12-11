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
)

const (
	// acceptHeaderV2 selects version 2 of the Monerium API.
	acceptHeaderV2 = "application/vnd.monerium.api-v2+json"
	// maxDrainBytes bounds how much unread response body is discarded
	// before closing, so the connection can be reused.
	maxDrainBytes = 64 << 10
)

// do sends one request and decodes a 2xx JSON response into out, unless out
// is nil. path is an escaped API path starting with "/". The request is sent
// exactly once; the core never retries.
func (c *Client) do(ctx context.Context, method, path string, query url.Values, body, out any) error {
	req, err := c.newRequest(ctx, method, path, query, body)
	if err != nil {
		return err
	}
	resp, err := c.send(req)
	if err != nil {
		return err
	}
	defer drainAndClose(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("monerium: %s %s: unexpected status %d", req.Method, req.URL.Path, resp.StatusCode)
	}
	if out == nil {
		return nil
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("monerium: %s %s: decode response: %w", req.Method, req.URL.Path, err)
	}
	return nil
}

// newRequest builds a request for path under the base URL, bound to ctx.
// A non-nil body is sent as JSON.
func (c *Client) newRequest(ctx context.Context, method, path string, query url.Values, body any) (*http.Request, error) {
	requestURL := c.baseURL + path
	if encoded := query.Encode(); encoded != "" {
		requestURL += "?" + encoded
	}
	bodyReader, err := encodeBody(body)
	if err != nil {
		return nil, fmt.Errorf("monerium: %s %s: encode request: %w", method, path, err)
	}
	req, err := http.NewRequestWithContext(ctx, method, requestURL, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("monerium: %s %s: %w", method, path, unwrapURLError(err))
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return req, nil
}

// send sets the v2 Accept and the User-Agent headers on req and sends it
// once. Transport errors carry the method and path, never the query string.
func (c *Client) send(req *http.Request) (*http.Response, error) {
	req.Header.Set("Accept", acceptHeaderV2)
	req.Header.Set("User-Agent", c.userAgent)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("monerium: %s %s: %w", req.Method, req.URL.Path, unwrapURLError(err))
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

// unwrapURLError returns the cause of a *url.Error, whose own text repeats
// the full URL including the query string, and any other error unchanged.
func unwrapURLError(err error) error {
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return urlErr.Err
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
