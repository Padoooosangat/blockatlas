package filecoin

import (
	"github.com/trustwallet/blockatlas/internal/errtracking"
	"github.com/trustwallet/blockatlas/platform/filecoin/explorer"
	"github.com/trustwallet/blockatlas/platform/filecoin/rpc"
	"github.com/trustwallet/golibs/client"
	"github.com/trustwallet/golibs/coin"
)

type Platform struct {
	client   rpc.Client
	explorer explorer.Client
}

func Init(api, explorerApi string) *Platform {
	p := &Platform{
		client:   rpc.Client{Request: client.InitClient(api, errtracking.HTTPErrorHandler)},
		explorer: explorer.Client{Request: client.InitClient(explorerApi, errtracking.HTTPErrorHandler)},
	}
	return p
}

func (p *Platform) Coin() coin.Coin {
	return coin.Filecoin()
}
