package mangopay

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// GetAllHooks - Returns a list of configured hooks
func (c *Client) GetAllHooks(ctx context.Context) ([]Hook, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("%s/%s/hooks", c.Url, c.AuthConfig.ClientID), nil)

	hooks := []Hook{}
	if err != nil {
		return hooks, err
	}

	q := req.URL.Query()
	q.Add("per_page", "100")
	req.URL.RawQuery = q.Encode()

	body, err := c.doRequest(req, nil)
	if err != nil {
		return hooks, err
	}

	err = json.Unmarshal(body, &hooks)
	if err != nil {
		return []Hook{}, err
	}

	return hooks, nil
}
