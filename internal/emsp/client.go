package emsp

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const defaultHTTPTimeout = 10 * time.Second

// handle outbound http communication with ocpi servers.
type Client struct {
	httpClient *http.Client
}

// creating ocpi http client
// if timeout is zero or negative, 10 seconds is default timeoutused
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

// converting a plain ocpi token into needed base64 authorization header value.
func authorizationHeader(rawToken string) string {
	encoded := base64.StdEncoding.EncodeToString([]byte(rawToken))
	return "Token " + encoded
}

// sending a get request and then decode json response into dst
func (c *Client) GetJSON(url, rawToken string, dst any) error {
	_, _, err := c.GetJSONWithHeaders(url, rawToken, dst)
	return err
}

// sent a get request and decoding its json response, soto return http status code and response headers.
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

// send post request with json body.
func (c *Client) PostJSON(url, rawToken string, body, dst any) error {
	return c.sendJSON(http.MethodPost, url, rawToken, body, dst)
}

// this puts put request with a jsom body.
func (c *Client) PutJSON(url, rawToken string, body, dst any) error {
	return c.sendJSON(http.MethodPut, url, rawToken, body, dst)
}

// shared post and put request function.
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

// doJSON function will execute one http request and decodes its json response
// i remember that:
// http error status codes are not automatically treated as errors if response contains valid json. This preserves
// existing ocpi credentials handshake behaviour, where HTTP 409 can contain expected ocpi status code 2001

// executingan http request and decoding its json response.
func (c *Client) doJSON(req *http.Request, dst any) error {
	_, _, err := c.doJSONWithHeaders(req, dst)
	return err
}

// doJSONWithHeaders execute http request and returns its status code and headers after decoding json response
func (c *Client) doJSONWithHeaders(
	req *http.Request,
	dst any,
) (int, http.Header, error) {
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
