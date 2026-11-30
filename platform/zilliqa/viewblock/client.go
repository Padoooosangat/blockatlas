package viewblock

import (
	"fmt"

	"github.com/trustwallet/blockatlas/internal/errtracking"
	"github.com/trustwallet/golibs/client"
)

type Client struct {
	client.Request
}

func InitClient(api, apiKey string) Client {
	c := Client{client.InitClient(api, errtracking.HTTPErrorHandler)}
	c.Headers["X-APIKEY"] = apiKey
	return c
}

func (c *Client) GetTxsOfAddress(address string) (tx []Tx, err error) {
	path := fmt.Sprintf("addresses/%s/txs", address)
	err = c.Get(&tx, path, nil)
	return
}
