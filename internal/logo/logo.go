package logo

import "fmt"

func PrintLogo() {
	lines := []string{
		"                _   ",
		" ___   ___ ___| |_ ",
		 "| -_|_|  _| .'|  _|",
		 "|___|_|___|__,|_|  ",
		"                    ",
	}
	colors := []int{91, 95, 135, 141, 147, 153, 117}
	for i, line := range lines {
		fmt.Printf("\x1b[38;5;%dm%s\x1b[0m\n", colors[i%len(colors)], line)
	}
}
