package app

import (
	"net"
	"net/http"
	"net/netip"
	"strings"

	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hook"
	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hub"
	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/tools"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func Handler(h *hub.Hub, hooks *hook.Manager) http.Handler {
	server := tools.New(h, hooks)

	mux := http.NewServeMux()

	mux.Handle("/mcp", mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return server
	}, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true}))

	return local(http.NewCrossOriginProtection().Handler(mux))
}

func local(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !loopback(r.Host) {
			http.Error(w, "this app only answers requests addressed to this computer", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func loopback(host string) bool {
	name, _, err := net.SplitHostPort(host)
	if err != nil {
		name = host
	}

	if strings.EqualFold(name, "localhost") {
		return true
	}

	address, err := netip.ParseAddr(strings.Trim(name, "[]"))

	return err == nil && address.IsLoopback()
}
