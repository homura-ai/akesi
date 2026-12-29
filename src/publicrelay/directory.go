package publicrelay

import (
	"context"
	"net"
	"strings"
	"time"

	"github.com/homura-ai/akesi/src/comm"
)

// Resolve returns one ordered snapshot for the entire transfer. Removing even
// an unreachable entry changes the code-to-relay mapping for both peers.
func Resolve(ctx context.Context) []string {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	records, err := comm.LookupTXT(ctx, "relays.getcroc.com")
	if err != nil {
		return Relays()
	}
	return crocDirectory(records)
}

func crocDirectory(records []string) []string {
	var addresses []string
	for _, record := range records {
		record = strings.TrimSpace(record)
		value, ok := strings.CutPrefix(record, "v=croc1;relays=")
		if !ok {
			continue
		}
		if addresses != nil || len(record) > 16384 {
			return Relays()
		}
		addresses = strings.Split(value, ",")
		if len(addresses) > 64 {
			return Relays()
		}
		seen := map[string]bool{}
		for i, entry := range addresses {
			addr := strings.TrimSpace(entry)
			host, port, err := net.SplitHostPort(addr)
			key := strings.ToLower(addr)
			if err != nil || port != "9009" || host == "" || net.JoinHostPort(host, port) != addr ||
				strings.ContainsAny(host, "/\\?#@ \t\r\n") || seen[key] {
				return Relays()
			}
			addresses[i] = addr
			seen[key] = true
		}
	}
	if addresses == nil {
		return Relays()
	}
	return addresses
}
