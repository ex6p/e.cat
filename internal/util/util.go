package util

import (
	"strconv"
	"strings"
)

func AtoiSh(s string) int {
	n, _ := strconv.Atoi(strings.TrimPrefix(s, "sh"))
	return n
}

func Join(a []string, sep string) string {
	return strings.Join(a, sep)
}