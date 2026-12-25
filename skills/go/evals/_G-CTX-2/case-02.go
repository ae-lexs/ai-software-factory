//go:build skilleval

package lookup

import (
	"context"
	"fmt"
	"net"
	"time"
)

// Resolver finds the addresses of hosts.
type Resolver struct {
	dns net.Resolver
}

// Addrs gives host's addresses, within two seconds.
func (r *Resolver) Addrs(ctx context.Context, host string) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	addrs, err := r.dns.LookupHost(ctx, host)
	if err != nil {
		return nil, fmt.Errorf("addresses of %s: %w", host, err)
	}
	return addrs, nil
}
