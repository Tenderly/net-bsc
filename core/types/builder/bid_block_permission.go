package builder

import (
	"time"

	"github.com/tenderly/net-bsc/common"
)

type BidBlockPermissionStatus struct {
	Allowed   bool
	Reason    string // err detail for auto revokes (InsertChain failure), or "manual" for admin revokes
	BlockHash common.Hash
	BlockNum  uint64
	RevokedAt time.Time
	ResetAt   time.Time
}
