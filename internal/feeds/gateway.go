package feeds

import (
	"context"
	"io"
	"net"
	"net/http"
	"time"
)

// BrowserGateway runs alone, without application credentials or database networks.
func BrowserGateway(w http.ResponseWriter, r *http.Request) {
	host, port, e := net.SplitHostPort(r.Host)
	if r.Method != "CONNECT" || e != nil || port != "443" || host == "" {
		w.WriteHeader(403)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	remote, e := dial(ctx, "tcp", r.Host)
	if e != nil {
		w.WriteHeader(403)
		return
	}
	defer remote.Close()
	local, rw, e := w.(http.Hijacker).Hijack()
	if e != nil {
		return
	}
	defer local.Close()
	deadline := time.Now().Add(90 * time.Second)
	local.SetDeadline(deadline)
	remote.SetDeadline(deadline)
	if _, err := io.WriteString(local, "HTTP/1.1 200 Connection Established\r\n\r\n"); err != nil {
		return
	}
	go func() { io.Copy(remote, rw.Reader); remote.Close() }()
	io.Copy(local, remote)
}
