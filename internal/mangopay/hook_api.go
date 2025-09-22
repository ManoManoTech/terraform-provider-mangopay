package mangopay

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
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

func (c *Client) GetHook(ctx context.Context, hookID string) (Hook, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("%s/%s/hooks/%s", c.Url, c.AuthConfig.ClientID, hookID), nil)

	hook := Hook{}
	if err != nil {
		return hook, err
	}

	body, err := c.doRequest(req, nil)
	if err != nil {
		return hook, err
	}

	err = json.Unmarshal(body, &hook)
	if err != nil {
		return Hook{}, err
	}

	return hook, nil
}

func (c *Client) CreateHook(ctx context.Context, hook Hook) (*Hook, error) {
	rb, err := json.Marshal(hook)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", fmt.Sprintf("%s/%s/hooks", c.Url, c.AuthConfig.ClientID), strings.NewReader((string(rb))))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	body, err := c.doRequest(req, nil)
	if err != nil {
		if merr, ok := err.(MangopayError); ok {
			return nil, &hookApiErrorImpl{
				MangopayError: merr,
			}
		} else {
			return nil, err
		}
	}

	newHook := Hook{}
	err = json.Unmarshal(body, &newHook)
	if err != nil {
		return &newHook, err
	}

	return &newHook, nil
}

func (c *Client) UpdateHook(ctx context.Context, hookID string, hook Hook) (*Hook, error) {
	rb, err := json.Marshal(hook)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, "PUT", fmt.Sprintf("%s/%s/hooks/%s", c.Url, c.AuthConfig.ClientID, hookID), strings.NewReader((string(rb))))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	body, err := c.doRequest(req, nil)
	if err != nil {
		return nil, err
	}

	updatedHook := Hook{}
	err = json.Unmarshal(body, &updatedHook)
	if err != nil {
		return &updatedHook, err
	}

	return &updatedHook, nil
}

type HookApiError interface {
	MangopayError
	HookAlreadyRegistered() bool
}

type hookApiErrorImpl struct {
	MangopayError
}

func (e *hookApiErrorImpl) HookAlreadyRegistered() bool {
	return e.Status() == http.StatusBadRequest &&
		e.ApiError().HookAlreadyRegistered()
}
