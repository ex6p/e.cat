//go:build !linux

package pty

import (
	"os/exec"
)

func PtyCmd(shell string) *exec.Cmd {
	if p := Look("script"); p != "" {
		return exec.Command(p, "-qc", shell, "/dev/null")
	}
	if p := Look("python3"); p != "" {
		return exec.Command(p, "-c", "import pty,sys; pty.spawn(sys.argv[1])", shell)
	}
	if p := Look("python"); p != "" {
		return exec.Command(p, "-c", "import pty,sys; pty.spawn(sys.argv[1])", shell)
	}
	if p := Look("ruby"); p != "" {
		return exec.Command(p, "-e", "require 'pty'; PTY.spawn(ARGV[0]) { |r,w,pid| STDOUT.write(r.read) }", shell)
	}
	if p := Look("perl"); p != "" {
		return exec.Command(p, "-e", "use IO::Pty; my $p=IO::Pty->new; my $pid=fork; if($pid==0){$p->login_tty; exec @ARGV;} $p->read(1);", shell)
	}
	if p := Look("expect"); p != "" {
		return exec.Command(p, "-c", "spawn "+shell+"; interact")
	}
	return exec.Command(shell)
}