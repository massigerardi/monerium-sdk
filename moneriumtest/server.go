package moneriumtest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"

	"github.com/massigerardi/monerium-sdk"
)

// tokenPath is the path of Monerium's OAuth token endpoint.
const tokenPath = "/auth/token"

// defaultTokenBody is the token the server answers POST /auth/token with
// when no response is registered for it, whatever the grant type.
const defaultTokenBody = `{"access_token":"moneriumtest-access-token","token_type":"Bearer","expires_in":3600,"refresh_token":"moneriumtest-refresh-token"}`

// Server is a fake Monerium API on a loopback HTTP server. It answers each
// request with the response registered for its method and path, a token for
// POST /auth/token by default, and a 404 [Error] otherwise.
type Server struct {
	// URL is the server's base URL, such as http://127.0.0.1:50000.
	URL string

	server *httptest.Server

	mu        sync.RWMutex
	responses map[route]response
}

// route is the method and path a response is registered for.
type route struct {
	method string
	path   string
}

// response is a registered status and body. A nil body means no body.
type response struct {
	status int
	body   []byte
}

// NewServer starts and returns a fake Monerium API. Point a client at it
// with [Server.Environment] and call [Server.Close] when done.
func NewServer() *Server {
	s := &Server{responses: map[route]response{}}
	s.server = httptest.NewServer(http.HandlerFunc(s.serveHTTP))
	s.URL = s.server.URL
	return s
}

// Environment returns the server's URL as a [monerium.Environment], ready
// to pass to [monerium.NewClient].
func (s *Server) Environment() monerium.Environment {
	return monerium.Environment(s.URL)
}

// Close shuts the server down and blocks until its requests have finished.
func (s *Server) Close() {
	s.server.Close()
}

// Respond registers the response to requests with method and a URL path of
// exactly path; the query string is ignored. A later call for the same
// method and path replaces the earlier one, and a response for POST
// /auth/token replaces the default token.
//
// A nil body sends no body and no Content-Type. Any other body is encoded
// with encoding/json now and sent as application/json with status; a
// [json.RawMessage] is sent exactly as given. Respond panics when body
// cannot be encoded, as [httptest.NewServer] panics on setup errors. It is
// safe to call while the server answers requests.
func (s *Server) Respond(method, path string, status int, body any) {
	encoded, err := encodeBody(body)
	if err != nil {
		panic(fmt.Sprintf("moneriumtest: Respond %s %s: encode body: %v", method, path, err))
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.responses[route{method: method, path: path}] = response{status: status, body: encoded}
}

// encodeBody returns body encoded as JSON, the bytes of a json.RawMessage
// as given, or nil for a nil body.
func encodeBody(body any) ([]byte, error) {
	if body == nil {
		return nil, nil
	}
	encoded, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	if raw, ok := body.(json.RawMessage); ok && raw != nil {
		return bytes.Clone(raw), nil
	}
	return encoded, nil
}

// serveHTTP answers r with its registered response, the default token or a
// 404 Error.
func (s *Server) serveHTTP(w http.ResponseWriter, r *http.Request) {
	resp, ok := s.lookup(r.Method, r.URL.Path)
	if !ok {
		var err error
		resp, err = notFound(r.Method, r.URL.Path)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
	writeResponse(w, resp)
}

// lookup returns the response registered for method and path, or the
// default token for POST /auth/token. ok is false when there is neither.
func (s *Server) lookup(method, path string) (resp response, ok bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if resp, ok := s.responses[route{method: method, path: path}]; ok {
		return resp, true
	}
	if method == http.MethodPost && path == tokenPath {
		return response{status: http.StatusOK, body: []byte(defaultTokenBody)}, true
	}
	return response{}, false
}

// notFound returns the 404 response for a request with method and path
// that has no registered response.
func notFound(method, path string) (response, error) {
	body, err := json.Marshal(Error{
		Code:    http.StatusNotFound,
		Status:  http.StatusText(http.StatusNotFound),
		Message: fmt.Sprintf("moneriumtest: no response registered for %s %s", method, path),
	})
	if err != nil {
		return response{}, fmt.Errorf("moneriumtest: encode 404 body: %w", err)
	}
	return response{status: http.StatusNotFound, body: body}, nil
}

// writeResponse writes resp's status and, when it has one, its JSON body.
func writeResponse(w http.ResponseWriter, resp response) {
	if resp.body == nil {
		w.WriteHeader(resp.status)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.status)
	_, _ = w.Write(resp.body)
}
