package iteration

import "strings"

func Repeated(char string, times int) string {
	var repeated strings.Builder
	for range times {
		repeated.WriteString(char)
	}
	return repeated.String()
}
