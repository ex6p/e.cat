package logo

import (
	"fmt"
	"strings"
)

const art = `  .###.  .....  .###.  .....  ..#..
  #...#  .....  #...#  .###.  ..#..
  #####  .....  #....  #...#  #####
  #....  .....  #...#  #####  ..#..
  #...#  .....  .###.  #...#  ..#..
  .###.  ..#..  .....  .###.  .....
`

var palette = []int{51, 87, 123, 159, 195, 221}

func PrintLogo(version string) {
	lines := strings.Split(strings.TrimRight(art, "\n"), "\n")
	for i, line := range lines {
		fmt.Printf("\x1b[38;5;%dm%s\x1b[0m\n", palette[i%len(palette)], line)
	}
	fmt.Printf("\n  \x1b[38;5;245mfast · encrypted · transparent tunnel\x1b[0m\n")
	fmt.Printf("  \x1b[38;5;245mversion \x1b[38;5;117mv%s\x1b[0m\n\n", version)
}
