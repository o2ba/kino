package diff

import (
	"regexp"
	"strconv"
	"strings"
)

var hunkHeader = regexp.MustCompile(`^@@ -\d+(?:,\d+)? \+(\d+)(?:,\d+)? @@`)

type Lines map[int]bool

func NewSideLines(patch string) Lines {
	lines := Lines{}
	next := 0
	for _, l := range strings.Split(patch, "\n") {
		if m := hunkHeader.FindStringSubmatch(l); m != nil {
			next, _ = strconv.Atoi(m[1])
			continue
		}
		if next == 0 || l == "" {
			continue
		}
		switch l[0] {
		case '+', ' ':
			lines[next] = true
			next++
		}
	}
	return lines
}
