package conn

import (
	"io"
	"net"
	"os"
	"sync"
	"time"

	"ecat/internal/log"
	"ecat/internal/term"
)

const DetachKey = 0x1d

type NetShell struct {
	ID       int
	Conn     net.Conn
	Remote   string
	Created  time.Time
	Buf      *LockedBuf
	Alive    bool
	ExecMode bool
	ListenID int
	Done     chan struct{}
	Mu       sync.Mutex
}

var (
	shells   []*NetShell
	shSeq    int
	shellsMu sync.Mutex
)

func ShellsList() []*NetShell {
	shellsMu.Lock()
	defer shellsMu.Unlock()
	out := make([]*NetShell, len(shells))
	copy(out, shells)
	return out
}

func FindShell(id int) *NetShell {
	shellsMu.Lock()
	defer shellsMu.Unlock()
	for _, s := range shells {
		if s.ID == id {
			return s
		}
	}
	return nil
}

func RemoveShell(s *NetShell) {
	shellsMu.Lock()
	defer shellsMu.Unlock()
	for i, x := range shells {
		if x == s {
			shells = append(shells[:i], shells[i+1:]...)
			return
		}
	}
}

func (s *NetShell) Running() bool {
	select {
	case <-s.Done:
		return false
	default:
		return true
	}
}

func (s *NetShell) Close() {
	s.Mu.Lock()
	if s.Alive {
		s.Alive = false
		s.Conn.Close()
		close(s.Done)
	}
	s.Mu.Unlock()
}

func AddShell(conn net.Conn, listenID int, execMode bool, tty, broker bool, iFile, oFile string) *NetShell {
	shellsMu.Lock()
	shSeq++
	id := shSeq
	s := &NetShell{
		ID: id, Conn: conn, Remote: conn.RemoteAddr().String(),
		Created: time.Now(), Buf: &LockedBuf{}, Alive: true,
		ExecMode: execMode, ListenID: listenID, Done: make(chan struct{}),
	}
	shells = append(shells, s)
	shellsMu.Unlock()

	log.Info("shell sh%d from %s (interactive: Ctrl+O, detach: Ctrl+])", id, s.Remote)

	if tty {
		term.SendBootstrap(conn)
	}
	if iFile != "" {
		if f, ferr := os.Open(iFile); ferr == nil {
			go func() {
				io.Copy(conn, f)
				f.Close()
				if tc, ok := conn.(*net.TCPConn); ok {
					tc.CloseWrite()
				}
			}()
		} else {
			log.Errp("e.cat: -i: %v", ferr)
		}
	}

	if !execMode {
		var of *os.File
		if oFile != "" {
			of, _ = os.Create(oFile)
		}
		go func() {
			tmp := make([]byte, 32*1024)
			for {
				n, rerr := conn.Read(tmp)
				if n > 0 {
					s.Buf.Write(tmp[:n])
					if of != nil {
						of.Write(tmp[:n])
					}
					if log.Logging && log.LogFile != nil {
						log.LogFile.Write(tmp[:n])
					}
					if broker {
						BroadcastShell(listenID, s, tmp[:n])
					}
				}
				if rerr != nil {
					if of != nil {
						of.Close()
					}
					s.Close()
					return
				}
			}
		}()
	}
	return s
}

func BroadcastShell(listenID int, from *NetShell, data []byte) {
	for _, o := range ShellsList() {
		if o.ListenID != listenID || o == from || !o.Running() {
			continue
		}
		o.Mu.Lock()
		if o.Alive {
			o.Conn.Write(data)
		}
		o.Mu.Unlock()
	}
}

type LockedBuf struct {
	Mu sync.Mutex
	B  []byte
}

func (l *LockedBuf) Write(p []byte) (int, error) {
	l.Mu.Lock()
	defer l.Mu.Unlock()
	l.B = append(l.B, p...)
	return len(p), nil
}

func (l *LockedBuf) String() string {
	l.Mu.Lock()
	defer l.Mu.Unlock()
	return string(l.B)
}

func SendBootstrap(c net.Conn) {
	term.SendBootstrap(c)
}