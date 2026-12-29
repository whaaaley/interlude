package issues

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	item = regexp.MustCompile(`^\s*(?:[-*+]|\d{1,9}[.)])\s+\[ \]\s+(\S.*)`)
	// A code block may begin behind the sign of a list item, but never ends there.
	fence = regexp.MustCompile("^\\s*((?:(?:[-*+]|\\d{1,9}[.)])\\s+)*)(```+|~~~+)(.*)")
)

// FromTodo lists the open items of a Markdown file.
func FromTodo(path string) ([]Issue, error) {
	text, err := read(path)
	if err != nil {
		return nil, fmt.Errorf("can't read %s: %w", path, err)
	}
	return Todo(path, text), nil
}

// Todo finds the open items in the text of a Markdown file, and passes over its code blocks.
func Todo(path, text string) []Issue {
	file := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	var list []Issue
	block := ""
	for at, line := range strings.Split(text, "\n") {
		if found := fence.FindStringSubmatch(line); found != nil && (block == "" || found[1] == "") {
			block = after(block, found[2], strings.TrimSpace(found[3]))
			continue
		}
		if found := item.FindStringSubmatch(line); found != nil && block == "" {
			list = append(list, open(fmt.Sprintf("%s:%d", file, at+1), found[1], nil, path))
		}
	}
	return list
}

// after gives the fence of the code block that is open after a line of marks and the words behind them, or "" for none.
func after(block, marks, words string) string {
	switch {
	case block == "" && marks[0] == '`' && strings.Contains(words, "`"):
		return "" // code within a line, such as ```a```
	case block == "":
		return marks
	case strings.HasPrefix(marks, block) && words == "":
		return ""
	}
	return block
}
