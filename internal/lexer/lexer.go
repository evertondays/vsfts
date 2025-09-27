package lexer

import (
	"fmt"

	"github.com/microcosm-cc/bluemonday"
)

func ProcessText(text string) {
	text = stripHTML(text)

	for index, character := range text {
		fmt.Printf("Index: %d, Rune: %c\n", index, character)
	}
}

// TODO isso deve ser movido para outro lugar
func stripHTML(text string) string {
	p := bluemonday.StrictPolicy()
	return p.Sanitize(text)
}
