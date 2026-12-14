package app

import (
	"regexp"
	"strconv"
	"strings"
)

func regexpMust(pattern string) *regexp.Regexp {
	return regexp.MustCompile(pattern)
}

// parseInt64 parses a decimal int64 for parser helpers.
func parseInt64(s string) (int64, error) {
	return strconv.ParseInt(strings.TrimSpace(s), 10, 64)
}
