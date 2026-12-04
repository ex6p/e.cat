package forward

import (
	"fmt"
	"io"
	"net"
	"sync"

	"ecat/internal/log"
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
			go func(in net.Conn) {
				out, err := net.Dial("tcp", target)
				if err != nil {
					in.Close()
					return
				}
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