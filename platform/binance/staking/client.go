package staking

import (
	"net/url"

	"github.com/trustwallet/blockatlas/internal/errtracking"
	"github.com/trustwallet/golibs/client"
)

type Client struct {
	client.Request
}

func InitClient(url string) Client {
	c := Client{client.InitClient(url, errtracking.HTTPErrorHandler)}
	return c
}

func (c *Client) GetValidators() (validators Validators, err error) {
	params := url.Values{
		"limit":  {"100"},
		"offset": {"0"},
	}
	err = c.Get(&validators, "/v1/staking/chains/bsc/validators", params)
	return
}
