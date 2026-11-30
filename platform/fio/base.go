package fio

import (
	"github.com/trustwallet/blockatlas/internal/errtracking"
	"github.com/trustwallet/golibs/client"
	"github.com/trustwallet/golibs/coin"
)

type Platform struct {
	client Client
}

func Init(api string) *Platform {
	return &Platform{
		client: Client{client.InitJSONClient(api, errtracking.HTTPErrorHandler)},
	}
}

func (p *Platform) Coin() coin.Coin {
	return coin.Coins[coin.FIO]
}
