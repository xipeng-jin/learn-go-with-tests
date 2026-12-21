// 01-fundamentals/03-iteration/repeat.go
package iteration

import "strings"

const repeatCount = 5

// Repeat returns character repeated repeatCount times.
func Repeat(character string) string {
	var repeated strings.Builder
	for range repeatCount {
		repeated.WriteString(character)
	}
	return repeated.String()
}
