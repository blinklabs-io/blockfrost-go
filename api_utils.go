package blockfrost

import (
	"context"
	"fmt"
)

// XpubAddress is an address derived from an extended public key
// (/utils/addresses/xpub/{xpub}/{role}/{index}).
type XpubAddress struct {
	Xpub    string `json:"xpub"`
	Role    int    `json:"role"`
	Index   int    `json:"index"`
	Address string `json:"address"`
}

// XpubAddress derives the address at role and index of an extended public
// key.
func (c *apiClient) XpubAddress(ctx context.Context, xpub string, role, index int) (addr XpubAddress, err error) {
	err = c.getJSON(ctx, fmt.Sprintf("utils/addresses/xpub/%s/%d/%d", xpub, role, index), nil, &addr)
	return addr, err
}
