// 1844. Replace All Digits with Characters

package main

import (
	"fmt"
	"strings"
)

func replaceDigits(s string) string {
	var ans strings.Builder
	ans.Grow(len(s))

	for x, char := range s {
		if x%2 == 0 {
			ans.WriteRune(char)
		}
		if x%2 != 0 {
			ans.WriteByte(s[x-1] + byte(char-'0'))
		}
	}
	return ans.String()
}

func main() {
	fmt.Println(replaceDigits("a1c1e1"))
	fmt.Println(replaceDigits("a1c1e1"))
	fmt.Println(replaceDigits("a1b2c3d4e"))
	fmt.Println(string(rune('a' + 1)))
}
