package mangopay

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httputil"
	"time"

	"github.com/hashicorp/terraform-plugin-log/tflog"
)

type Client struct {
	Url                 string
	HTTPClient          *http.Client
	AuthConfig          *OAuth2Config
	MangopayEnvironment string
	Token               string
}

type OAuth2Config struct {
	ClientID     string
	ClientSecret string
}

type ClientBuilder struct {
	client  *Client
	sandbox bool
	version string
}

func NewClientBuilder() *ClientBuilder {
	return &ClientBuilder{
		client:  &Client{},
		sandbox: true,
		version: "v2.01",
	}
}

func (cb *ClientBuilder) WithURL(url string) *ClientBuilder {
	cb.client.Url = url
	return cb
}

func (cb *ClientBuilder) WithHTTPClient(client *http.Client) *ClientBuilder {
	cb.client.HTTPClient = client
	return cb
}

func (cb *ClientBuilder) WithAuthConfig(authConfig *OAuth2Config) *ClientBuilder {
	cb.client.AuthConfig = authConfig
	return cb
}

func (cb *ClientBuilder) WithSandbox(sandbox bool) *ClientBuilder {
	cb.sandbox = sandbox
	return cb
}

func (cb *ClientBuilder) build() *Client {
	if cb.client.Url == "" {
		var subdomain = "api"
		if cb.sandbox {
			subdomain = "api.sandbox"
		}

		cb.client.Url = fmt.Sprintf("https://%s.mangopay.com/%s", subdomain, cb.version)
	}

	if cb.client.HTTPClient == nil {
		cb.client.HTTPClient = &http.Client{Timeout: 10 * time.Second, Transport: &LoggingTransport{}}
	}

	return cb.client
}

func New(clientID *string, clientSecret *string, sandbox bool) (*Client, error) {
	cb := NewClientBuilder()

	cb = cb.WithSandbox(sandbox)

	// If username or password not provided, return empty client
	if clientID == nil || clientSecret == nil {
		return nil, fmt.Errorf("credentials must be provided (clientID/clientSecret)")
	}

	cb = cb.WithAuthConfig(
		&OAuth2Config{
			ClientID:     *clientID,
			ClientSecret: *clientSecret,
		})

	return cb.build().authenticate()
}

func FromBuilder(cb *ClientBuilder) (*Client, error) {
	return cb.build().authenticate()
}

func (c *Client) authenticate() (*Client, error) {
	if c.AuthConfig == nil {
		return c, nil
	}

	ar, err := c.GetToken()
	if err != nil {
		return nil, err
	}

	c.Token = "Bearer " + ar.AccessToken

	return c, nil
}

type Response struct {
	Message string `json:"message"`
}

func (c *Client) doRequest(req *http.Request, authToken *string) ([]byte, error) {
	token := c.Token

	if authToken != nil {
		token = *authToken
	}

	if req.Header["Authorization"] == nil {
		req.Header.Set("Authorization", token)
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	// Manage API errors
	if len(body) > 0 &&
		res.StatusCode >= http.StatusBadRequest && res.StatusCode < http.StatusInternalServerError {
		var apiError ApiError
		err = json.Unmarshal(body, &apiError)
		if err != nil {
			return nil, fmt.Errorf("failed to unmarshal error response (status=%d, body=%q): %w", res.StatusCode, body, err)
		}
		return nil, &mangopayErrorImpl{
			status:   res.StatusCode,
			apiError: apiError,
		}
	}

	return body, err
}

func (s *LoggingTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	rBytes, _ := httputil.DumpRequestOut(r, true)

	resp, err := http.DefaultTransport.RoundTrip(r)
	// err is returned after dumping the response

	if (err != nil) || (resp == nil) {
		tflog.Debug(r.Context(), fmt.Sprintf("===>\n%s\n", rBytes))
		return resp, err
	}

	respBytes, _ := httputil.DumpResponse(resp, true)

	tflog.Debug(r.Context(), fmt.Sprintf("===>\n%s\n<===\n%s\n", rBytes, respBytes))

	return resp, err
}

type LoggingTransport struct{}

func (e *mangopayErrorImpl) Error() string {
	return e.apiError.Message
}

func (e *mangopayErrorImpl) Status() int {
	return e.status
}

func (e *mangopayErrorImpl) ApiError() ApiError {
	return e.apiError
}
