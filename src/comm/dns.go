package comm

import (
	"context"
	"net"

	"github.com/homura-ai/akesi/src/models"
)

// LookupTXT carries DNS over the configured proxy without relay framing.
func LookupTXT(ctx context.Context, name string) ([]string, error) {
	if Socks5Proxy == "" && HttpProxy == "" {
		return models.LookupTXT(ctx, name, nil)
	}
	return models.LookupTXT(ctx, name, func(ctx context.Context, address string) (net.Conn, error) {
		connection, err := NewConnectionContext(ctx, address, 0)
		if err != nil {
			return nil, err
		}
		return connection.connection, nil
	})
}
