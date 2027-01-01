package logo

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed logo.txt
var logoArt string

func PrintLogo(version string) {
	art := strings.TrimRight(logoArt, "\n")
	fmt.Print(art)
	if !strings.HasSuffix(art, "\n") {
		fmt.Println()
	}
	fmt.Printf("\n  \x1b[38;5;245mfast · encrypted · transparent tunnel\x1b[0m\n")
	fmt.Printf("  \x1b[38;5;245mversion \x1b[38;5;117mv%s\x1b[0m\n\n", version)
}
