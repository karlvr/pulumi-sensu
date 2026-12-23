package provider

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

// client calls the Sensu API. It authenticates with an API key, or with a username and password, for which it gets an
// access token and gets a new one when the token expires.
type client struct {
	baseURL  *url.URL
	http     *http.Client
	apiKey   string
	username string
	password string

	mu      sync.Mutex
	token   string
	expires time.Time
}

// apiError is an error response from the Sensu API.
type apiError struct {
	Status  int
	Message string
	Method  string
	Path    string
}

func (e *apiError) Error() string {
	return fmt.Sprintf("sensu API %s %s: %d %s", e.Method, e.Path, e.Status, e.Message)
}

func isStatus(err error, status int) bool {
	var apiErr *apiError
	return errors.As(err, &apiErr) && apiErr.Status == status
}

func isNotFound(err error) bool { return isStatus(err, http.StatusNotFound) }
func isConflict(err error) bool { return isStatus(err, http.StatusConflict) }

type clientOptions struct {
	apiURL                string
	apiKey                string
	username              string
	password              string
	trustedCAFile         string
	insecureSkipTLSVerify bool
	timeout               time.Duration
}

func newClient(opts clientOptions) (*client, error) {
	base, err := url.Parse(strings.TrimSuffix(opts.apiURL, "/"))
	if err != nil || base.Scheme == "" || base.Host == "" {
		return nil, fmt.Errorf("apiUrl %q is not a valid URL, such as https://sensu.example.com:8080", opts.apiURL)
	}
	if opts.apiKey == "" && opts.username == "" {
		return nil, errors.New("set apiKey, or username and password")
	}

	tlsConfig := &tls.Config{InsecureSkipVerify: opts.insecureSkipTLSVerify} //nolint:gosec // The user chooses this
	if opts.trustedCAFile != "" {
		pem, err := os.ReadFile(opts.trustedCAFile)
		if err != nil {
			return nil, fmt.Errorf("reading trustedCaFile: %w", err)
		}
		pool, err := x509.SystemCertPool()
		if err != nil {
			pool = x509.NewCertPool()
		}
		if !pool.AppendCertsFromPEM(pem) {
			return nil, fmt.Errorf("trustedCaFile %s has no PEM certificates", opts.trustedCAFile)
		}
		tlsConfig.RootCAs = pool
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSClientConfig = tlsConfig

	timeout := opts.timeout
	if timeout == 0 {
		timeout = 60 * time.Second
	}
	return &client{
		baseURL:  base,
		http:     &http.Client{Transport: transport, Timeout: timeout},
		apiKey:   opts.apiKey,
		username: opts.username,
		password: opts.password,
	}, nil
}

// response is the status, headers and body of a successful request.
type response struct {
	status int
	header http.Header
	body   []byte
}

// do sends a request with a JSON body, if body is not nil, and returns the response. It returns an *apiError for a
// response with a status of 400 or more. When an access token is rejected, it gets a new one and tries once more.
func (c *client) do(ctx context.Context, method, path string, body any) (*response, error) {
	var payload []byte
	if body != nil {
		var err error
		if payload, err = json.Marshal(body); err != nil {
			return nil, err
		}
	}
	resp, err := c.send(ctx, method, path, payload, false)
	if isStatus(err, http.StatusUnauthorized) && c.apiKey == "" {
		resp, err = c.send(ctx, method, path, payload, true)
	}
	return resp, err
}

func (c *client) send(ctx context.Context, method, path string, payload []byte, newToken bool) (*response, error) {
	auth, err := c.authorization(ctx, newToken)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, method, c.url(path), bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", auth)
	req.Header.Set("Accept", "application/json")
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return c.roundTrip(req, method, path)
}

func (c *client) roundTrip(req *http.Request, method, path string) (*response, error) {
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("sensu API %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("sensu API %s %s: reading the response: %w", method, path, err)
	}
	if resp.StatusCode >= 400 {
		var e struct {
			Message string `json:"message"`
		}
		if json.Unmarshal(data, &e) != nil || e.Message == "" {
			e.Message = strings.TrimSpace(string(data))
		}
		return nil, &apiError{Status: resp.StatusCode, Message: e.Message, Method: method, Path: path}
	}
	return &response{status: resp.StatusCode, header: resp.Header, body: data}, nil
}

// url returns the URL of path, which is already escaped, so that a name such as karlvr/disk-checks stays one segment.
func (c *client) url(path string) string {
	return strings.TrimSuffix(c.baseURL.String(), "/") + path
}

// authorization returns the value of the Authorization header.
func (c *client) authorization(ctx context.Context, newToken bool) (string, error) {
	if c.apiKey != "" {
		return "Key " + c.apiKey, nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if !newToken && c.token != "" && time.Now().Add(30*time.Second).Before(c.expires) {
		return "Bearer " + c.token, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url("/auth"), nil)
	if err != nil {
		return "", err
	}
	req.SetBasicAuth(c.username, c.password)
	resp, err := c.roundTrip(req, http.MethodGet, "/auth")
	if err != nil {
		return "", fmt.Errorf("signing in to Sensu as %s: %w", c.username, err)
	}
	var tokens struct {
		AccessToken string `json:"access_token"`
		ExpiresAt   int64  `json:"expires_at"`
	}
	if err := json.Unmarshal(resp.body, &tokens); err != nil || tokens.AccessToken == "" {
		return "", fmt.Errorf("signing in to Sensu as %s: the response has no access token", c.username)
	}
	c.token = tokens.AccessToken
	c.expires = time.Unix(tokens.ExpiresAt, 0)
	return "Bearer " + c.token, nil
}

// getJSON gets path and decodes the response into out.
func (c *client) getJSON(ctx context.Context, path string, out any) error {
	resp, err := c.do(ctx, http.MethodGet, path, nil)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(resp.body, out); err != nil {
		return fmt.Errorf("sensu API GET %s: decoding the response: %w", path, err)
	}
	return nil
}

// getWire gets path and decodes the response into out, a struct with sensu tags.
func (c *client) getWire(ctx context.Context, path string, out any) error {
	resp, err := c.do(ctx, http.MethodGet, path, nil)
	if err != nil {
		return err
	}
	if err := fromWire(resp.body, out); err != nil {
		return fmt.Errorf("sensu API GET %s: decoding the response: %w", path, err)
	}
	return nil
}

// deleteIgnoringNotFound deletes path, and succeeds if it does not exist.
func (c *client) deleteIgnoringNotFound(ctx context.Context, path string) error {
	_, err := c.do(ctx, http.MethodDelete, path, nil)
	if isNotFound(err) {
		return nil
	}
	return err
}
