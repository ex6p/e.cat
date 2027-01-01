package forward

import (
	"fmt"
	"io"
	"net"
	"sync"

	"ecat/internal/log"
	"ecat/internal/metrics"
	"ecat/internal/nc"
)

func StartForward(port int, target string, verbose bool) {
	if port == 0 || target == "" {
		log.Warn("usage: e.cat -L <host:port> -l -p <port>")
		log.SetExit(2)
		return
	}
	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		log.Errp("e.cat: forward listen: %v", err)
		return
	}
	if verbose {
		log.Info("e.cat: forwarding :%d -> %s", port, target)
	}
	go func() {
		for {
			in, err := ln.Accept()
			if err != nil {
				return
			}
			if !nc.Allowed(in.RemoteAddr()) {
				metrics.IncRejected()
				nc.Audit("rejected", in.RemoteAddr().String(), in.LocalAddr().String())
				in.Close()
				continue
			}
			go func(in net.Conn) {
				nc.ApplyTCP(in)
				metrics.IncConn()
				defer metrics.DecConn()
				nc.Audit("connect", in.RemoteAddr().String(), in.LocalAddr().String())
				defer nc.Audit("disconnect", in.RemoteAddr().String(), in.LocalAddr().String())
				out, err := net.Dial("tcp", nc.ResolveHostTarget(target))
				if err != nil {
					in.Close()
					return
				}
				defer out.Close()
				nc.ApplyTCP(out)
				in = nc.WrapForward(in)
				out = nc.WrapForward(out)
				var wg sync.WaitGroup
				wg.Add(2)
				go func() { io.Copy(out, in); wg.Done() }()
				go func() { io.Copy(in, out); wg.Done() }()
				wg.Wait()
				in.Close()
				out.Close()
			}(in)
		}
	}()
	select {}
}