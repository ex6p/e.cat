package exec

import (
	"net"
	"os"
	"os/exec"
	"strconv"

	"ecat/internal/pty"
	"ecat/internal/term"
)

var ShellNames = []string{
	"sh", "bash", "dash", "zsh", "fish", "ksh", "mksh", "pdksh", "csh", "tcsh",
}

var InterpNames = []string{
	"python3", "python", "ruby", "perl", "expect", "node", "nodejs", "deno", "bun",
	"php", "lua", "luajit", "tcl", "wish", "Rscript", "R", "julia", "octave",
	"elixir", "escript", "erl", "groovy", "jruby", "jython", "nashorn", "graaljs",
	"bean-shell", "beanshell", "rexx", "regina", "squirrel", "pike", "seed7",
	"icon", "snobol", "dylan", "janet", "hy", "coconut", "starlark", "jsonnet",
	"dhall", "cue", "yq", "jq", "xsltproc", "m4", "bc", "dc", "clojure", "clj",
	"racket", "rkt", "guile", "gambit", "gsc", "chicken", "csi", "s7", "scheme",
}

func Look(name string) string {
	p, err := exec.LookPath(name)
	if err != nil {
		return ""
	}
	return p
}

func ShellCandidates(explicit string) []string {
	if explicit != "" {
		return []string{explicit}
	}
	var out []string
	if s := os.Getenv("SHELL"); s != "" {
		out = append(out, s)
	}
	for _, s := range ShellNames {
		out = append(out, "/bin/"+s, "/usr/bin/"+s)
	}
	return out
}

func FirstShell(explicit string) string {
	for _, s := range ShellCandidates(explicit) {
		if Look(s) != "" {
			return s
		}
	}
	return "/bin/sh"
}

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

func RunExec(conn net.Conn, eCmd, cCmd string, ptyFlg bool, shellPath string) {
	if ptyFlg {
		shell := FirstShell(shellPath)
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