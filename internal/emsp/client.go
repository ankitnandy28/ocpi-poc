// emsp package isimplementing the emsp ocpi client, receiver handlers, and local peer state.
// outbound discovery/registration and inbound module handlers are kept here so app composition in internal/server remain small.
package emsp

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"example.com/ocpi-poc/internal/ocpi"
)

const defaultHTTPTimeout = 10 * time.Second

// client performs outbound http calls to cpo and other ocpi peers. It keeps the http transport separate from echo so the same client is usable in tests
type Client struct {
	httpClient *http.Client
}

// newclient creates an ocpi http client. A non positive timeout selects the default timeout so a stalled peer cannot block registration indefinitely
func NewClient(timeout time.Duration) *Client {
	if timeout <= 0 {
		timeout = defaultHTTPTimeout
	}
	return &Client{
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

// this func is encoding a raw token using ocpi Token scheme.
func authorizationHeader(rawToken string) string {
	encoded := base64.StdEncoding.EncodeToString([]byte(rawToken))
	return "Token " + encoded
}

// get json sends an authenticated get request and decodes its json response
func (c *Client) GetJSON(url, rawToken string, dst any) error {
	_, _, err := c.GetJSONWithHeaders(url, rawToken, dst)
	return err
}

// with http status and response headers returned to callers that need opci pagination metadata
func (c *Client) GetJSONWithHeaders(
	url string,
	rawToken string,
	dst any,
) (int, http.Header, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Authorization", authorizationHeader(rawToken))
	return c.doJSONWithHeaders(req, dst)
}

// this func send an authenticated json post and decodes ocpi response
func (c *Client) PostJSON(url, rawToken string, body, dst any) error {
	return c.sendJSON(http.MethodPost, url, rawToken, body, dst)
}

// putjson sends authenticated json Put, commonly used for token rotation
func (c *Client) PutJSON(url, rawToken string, body, dst any) error {
	return c.sendJSON(http.MethodPut, url, rawToken, body, dst)
}

// sendjson shares body encoding and request setup for Post and Put
func (c *Client) sendJSON(
	method string,
	url string,
	rawToken string,
	body any,
	dst any,
) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("encoding request body: %w", err)
	}
	req, err := http.NewRequest(method, url, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", authorizationHeader(rawToken))
	req.Header.Set("Content-Type", "application/json")
	return c.doJSON(req, dst)
}

// dojson execute an http request and decodes response envelope
// http errors are not automatically treated as transport errors: ocpi can carry a meaningful status_code in a json body even when http status is 405
func (c *Client) doJSON(req *http.Request, dst any) error {
	_, _, err := c.doJSONWithHeaders(req, dst)
	return err
}

// this func performs the request, adds required ocpi message ids, and returns the http status and headers separately from the decoded opci body.
func (c *Client) doJSONWithHeaders(
	req *http.Request,
	dst any,
) (int, http.Header, error) {
	if err := ocpi.EnsureMessageHeaders(req); err != nil {
		return 0, nil, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	headers := resp.Header.Clone()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, headers, err
	}
	if resp.StatusCode == http.StatusNotFound &&
		len(raw) > 0 &&
		raw[0] != '{' {
		return resp.StatusCode, headers, fmt.Errorf(
			"http 404 from %s %s: is the route registered? (body: %s)",
			req.Method,
			req.URL.Path,
			truncate(string(raw), 120),
		)
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		return resp.StatusCode, headers, fmt.Errorf(
			"http %d from %s %s: not an ocpi reply: %w (body: %s)",
			resp.StatusCode,
			req.Method,
			req.URL.Path,
			err,
			truncate(string(raw), 200),
		)
	}
	return resp.StatusCode, headers, nil
}
