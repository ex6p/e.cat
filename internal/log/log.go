package log

import (
	"fmt"
	"os"
	"sync"
)

const (
	CReset = "\033[0m"
	CBold  = "\033[1m"
	CDim   = "\033[2m"
	CRed   = "\033[31m"
	CGreen = "\033[32m"
	CYel   = "\033[33m"
	CCyan  = "\033[36m"
)

var (
	Logging bool
	LogFile *os.File
	LogMu   sync.Mutex
)

func Info(format string, a ...any) {
	fmt.Printf(CCyan+format+CReset+"\n", a...)
}

func Warn(format string, a ...any) {
	fmt.Fprintf(os.Stderr, CYel+format+CReset+"\n", a...)
}

func Errp(format string, a ...any) {
	fmt.Fprintf(os.Stderr, CRed+format+CReset+"\n", a...)
	SetExit(1)
}

func LogLine(format string, a ...any) {
	if !Logging || LogFile == nil {
		return
	}
	LogMu.Lock()
	defer LogMu.Unlock()
	fmt.Fprintf(LogFile, format+"\n", a...)
}

func SetExit(code int) {
	if code != 0 {
		ExitCode = code
	}
}

var ExitCode int

var Version = "unknown"