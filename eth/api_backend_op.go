package eth

import (
	"github.com/paxosglobal/go-ethereum-optimism/core/types"
	"github.com/paxosglobal/go-ethereum-optimism/rpc"
)

func (b *EthAPIBackend) HistoricalRPCService() *rpc.Client {
	return b.eth.historicalRPCService
}

func (b *EthAPIBackend) Genesis() *types.Block {
	return b.eth.blockchain.Genesis()
}
