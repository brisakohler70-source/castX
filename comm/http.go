package comm

import (
	"fmt"
	"net"
	"net/http"

	"github.com/dosgo/castX/static"
)

type HttpServer struct {
	server *http.Server
}

func StartWeb(port int, wsServer *WsServer) (*HttpServer, error) {
	httpServer := &HttpServer{}
	mux := http.NewServeMux()
	mux.HandleFunc("/ws", wsServer.handleWebSocket)
	mux.HandleFunc("/usbWs", wsServer.handleWebSocket)
	mux.Handle("/", http.FileServer(http.FS(static.StaticFiles)))
	httpServer.server = &http.Server{Addr: fmt.Sprintf(":%d", port), Handler: mux}
	fmt.Printf("StartWeb port:%d\r\n", port)
	go httpServer.server.ListenAndServe()
	return httpServer, nil
}

func (httpServer *HttpServer) Shutdown() {
	if httpServer.server != nil {
		httpServer.server.Shutdown(nil)
		httpServer.server.Close()
		httpServer.server = nil
	}
}

func isPrivateIPv4(ipAddr string) bool {
	ipStr, _, err := net.SplitHostPort(ipAddr)
	if err != nil {
		return false
	}
	ip := net.ParseIP(ipStr)
	if ip = ip.To4(); ip == nil {
		return false // 不是IPv4
	}

	// Check standard private ranges
	if ip.IsPrivate() || ip.IsLoopback() {
		return true
	}

	// Check Tailscale IP range (100.64.0.0/10)
	// Tailscale uses this reserved range for VPN addresses
	if len(ip) == 4 && ip[0] == 100 && (ip[1] >= 64 && ip[1] < 128) {
		return true
	}

	return false
}
