package main

import "fmt"

func printLogo() {
	lines := []string{
		"                       .-. ",
		"                      .' `.",
		" .--.     .--.  .--. `. .'",
		"' '_.' _ '  ..'' .; ; : : ",
		"`.__.':_;`.__.'`.__,_;:_; ",
		"                           ",
		"                           ",
	}
	colors := []int{91, 95, 135, 141, 147, 153, 117}
	for i, line := range lines {
		fmt.Printf("\x1b[38;5;%dm%s\x1b[0m\n", colors[i%len(colors)], line)
	}
}
