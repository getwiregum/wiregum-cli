package merchant

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"

	"github.com/zalando/go-keyring"
)

const service = "WireGum CLI"
const keyVariable = "WIREGUM_MERCHANT_KEY"

var errKeyring = errors.New("cannot access the system keyring. Unlock it or set WIREGUM_MERCHANT_KEY")

func FromEnv() (*Client, error) {
	client, _, err := activeClient()
	return client, err
}

var ErrCredentials = errors.New("run 'wiregum login' or set WIREGUM_MERCHANT_KEY")

func activeClient() (*Client, string, error) {
	origin, err := Origin()
	if err != nil {
		return nil, "", err
	}
	key, set := os.LookupEnv(keyVariable)
	source := "environment"
	if !set {
		source = "keyring"
		key, err = keyring.Get(service, origin)
		if errors.Is(err, keyring.ErrNotFound) {
			return nil, "", ErrCredentials
		}
		if err != nil {
			return nil, "", errKeyring
		}
	}
	key = strings.TrimSpace(key)
	if key == "" || strings.ContainsAny(key, " \t\r\n") {
		return nil, "", errors.New("set WIREGUM_MERCHANT_KEY to a Merchant API key or unset it to use the saved key")
	}
	return newClient(origin, key), source, nil
}

type Identity struct {
	Origin    string     `json:"origin"`
	Source    string     `json:"source"`
	Mode      string     `json:"mode"`
	Workspace *Workspace `json:"workspace"`
}

type Workspace struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

func Whoami(ctx context.Context) (Identity, error) {
	client, source, err := activeClient()
	if err != nil {
		return Identity{}, err
	}
	return client.identity(ctx, source)
}

func Login(ctx context.Context, key string) (Identity, error) {
	origin, err := Origin()
	if err != nil {
		return Identity{}, err
	}
	key = strings.TrimSpace(key)
	if key == "" || strings.ContainsAny(key, " \t\r\n") {
		return Identity{}, errors.New("expected a single Merchant API key")
	}
	identity, err := newClient(origin, key).identity(ctx, "keyring")
	if err != nil {
		return Identity{}, err
	}
	if err = keyring.Set(service, origin, key); err != nil {
		return Identity{}, errKeyring
	}
	return identity, nil
}

func Logout() error {
	origin, err := Origin()
	if err != nil {
		return err
	}
	if err = keyring.Delete(service, origin); err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return errors.New("cannot remove the saved key. Check that the system keyring is unlocked")
	}
	return nil
}

func (c *Client) identity(ctx context.Context, source string) (Identity, error) {
	identity := Identity{Origin: c.origin, Source: source}
	res, err := c.Get(ctx, "workspace", nil)
	if err != nil {
		// WireGum checks authentication before the workspace scope.
		var api *APIError
		if !errors.As(err, &api) || api.Status != http.StatusForbidden || api.Code != "forbidden" || !strings.Contains(api.Message, "workspace:read") {
			return Identity{}, err
		}
		switch {
		case strings.HasPrefix(c.key, "wg_mk_test_"):
			identity.Mode = "test"
		case strings.HasPrefix(c.key, "wg_mk_live_"):
			identity.Mode = "live"
		default:
			return Identity{}, err
		}
		return identity, nil
	}
	var result struct {
		Mode string
		Data Workspace
	}
	if json.Unmarshal(res.Body, &result) != nil || result.Data.ID == "" || result.Data.Name == "" {
		return Identity{}, errors.New("invalid workspace response")
	}
	identity.Mode = result.Mode
	identity.Workspace = &result.Data
	return identity, nil
}
