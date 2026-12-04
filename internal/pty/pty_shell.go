package pty

import (
	"os"
	"os/exec"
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