//go:build !linux

package term

func TermSize() (int, int) { return 24, 80 }