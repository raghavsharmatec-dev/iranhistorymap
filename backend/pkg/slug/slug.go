package slug

import (
	"strings"
)

const symbols = "~=+%^*/()[]{}/!@#$?|-_&.,<>\"\\'"

// Generate slug from string
func Generate(str string) string {
	// to lower string
	str = strings.ToLower(str)

	// remove all symbols from string
	for _, s := range symbols {
		str = strings.ReplaceAll(str, string(s), " ")
	}

	// remove space form around string
	str = strings.TrimSpace(str)

	// remove space form betwean words
	var strArray []string
	for _, s := range strings.Split(str, " ") {
		if s == "" {
			continue
		}

		strArray = append(strArray, s)
	}

	// join all words with dash symbol
	str = strings.Join(strArray, "-")

	return str
}
