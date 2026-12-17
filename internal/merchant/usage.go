package merchant

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
)

type Quota struct {
	Limit             int `json:"limit"`
	Remaining         int `json:"remaining"`
	ResetAfterSeconds int `json:"resetAfterSeconds"`
}

type Usage struct {
	Minute      Quota `json:"minute"`
	Day         Quota `json:"day"`
	WaitSeconds int   `json:"waitSeconds"`
}

// Usage reads only the quota headers. A scoped key can receive them even
// when it cannot read the workspace or the project is already rate limited.
func (c *Client) Usage(ctx context.Context) (Usage, error) {
	res, err := c.get(ctx, "workspace", nil)
	if err != nil {
		return Usage{}, err
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK, http.StatusForbidden, http.StatusTooManyRequests:
	default:
		return Usage{}, c.apiError(res)
	}
	minute, err := readQuota(res.Header, "Minute", 60)
	if err != nil {
		return Usage{}, err
	}
	day, err := readQuota(res.Header, "Day", 86400)
	if err != nil {
		return Usage{}, err
	}
	result := Usage{Minute: minute, Day: day}
	for _, q := range []Quota{minute, day} {
		if q.Remaining == 0 {
			result.WaitSeconds = max(result.WaitSeconds, q.ResetAfterSeconds)
		}
	}
	if res.StatusCode == http.StatusTooManyRequests {
		retry, err := strconv.ParseUint(res.Header.Get("Retry-After"), 10, 31)
		if err == nil {
			result.WaitSeconds = max(result.WaitSeconds, int(retry))
		}
		if result.WaitSeconds == 0 {
			return Usage{}, c.apiError(res)
		}
	}
	return result, nil
}

func readQuota(headers http.Header, window string, maxSeconds int) (Quota, error) {
	var q Quota
	for field, target := range map[string]*int{"Limit": &q.Limit, "Remaining": &q.Remaining, "Reset": &q.ResetAfterSeconds} {
		name := "X-RateLimit-" + window + "-" + field
		values := headers.Values(name)
		if len(values) != 1 {
			return Quota{}, fmt.Errorf("expected one %s header", name)
		}
		n, err := strconv.ParseUint(values[0], 10, 31)
		if err != nil {
			return Quota{}, fmt.Errorf("invalid %s header", name)
		}
		*target = int(n)
	}
	if q.Limit == 0 || q.Remaining > q.Limit || q.ResetAfterSeconds == 0 || q.ResetAfterSeconds > maxSeconds {
		return Quota{}, fmt.Errorf("invalid %s quota headers", window)
	}
	return q, nil
}
