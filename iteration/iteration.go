package iteration

import "strings"

const defaultRepeatCount = 5

func Repeat(character string, repeatCount int) string {
	if repeatCount == 0 {
		repeatCount = defaultRepeatCount
	}

	var repeated strings.Builder

	for i := 0; i < repeatCount; i++ {
		repeated.WriteString(character)
	}

	return repeated.String()
}
