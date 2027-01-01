package metrics

import (
	"fmt"
	"net/http"
	"sync/atomic"
	"time"
)

var (
	ConnectionsTotal atomic.Int64
	ConnectionsActive atomic.Int64
	BytesRx atomic.Int64
	BytesTx atomic.Int64
	Rejected atomic.Int64
)

func IncConn()      { ConnectionsTotal.Add(1); ConnectionsActive.Add(1) }
func DecConn()      { ConnectionsActive.Add(-1) }
func IncRejected()  { Rejected.Add(1) }
func AddRx(n int)   { if n > 0 { BytesRx.Add(int64(n)) } }
func AddTx(n int)   { if n > 0 { BytesTx.Add(int64(n)) } }

func Snapshot() string {
	return fmt.Sprintf("rx=%d tx=%d conns_total=%d conns_active=%d rejected=%d",
		BytesRx.Load(), BytesTx.Load(), ConnectionsTotal.Load(), ConnectionsActive.Load(), Rejected.Load())
}

func Handler(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/healthz":
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "ok")
	case "/metrics":
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		fmt.Fprintf(w, "# HELP ecat_connections_total Total connections\n# TYPE ecat_connections_total counter\necat_connections_total %d\n", ConnectionsTotal.Load())
		fmt.Fprintf(w, "# HELP ecat_connections_active Active connections\n# TYPE ecat_connections_active gauge\necat_connections_active %d\n", ConnectionsActive.Load())
		fmt.Fprintf(w, "# HELP ecat_bytes_rx Bytes received\n# TYPE ecat_bytes_rx counter\necat_bytes_rx %d\n", BytesRx.Load())
		fmt.Fprintf(w, "# HELP ecat_bytes_tx Bytes sent\n# TYPE ecat_bytes_tx counter\necat_bytes_tx %d\n", BytesTx.Load())
		fmt.Fprintf(w, "# HELP ecat_rejected Rejected connections (ACL)\n# TYPE ecat_rejected counter\necat_rejected %d\n", Rejected.Load())
	default:
		http.NotFound(w, r)
	}
}

func Start(addr string) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", Handler)
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go srv.ListenAndServe()
}
