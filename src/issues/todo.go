package issues

import (
	"fmt"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

// FromTodo lists the open items of a Markdown file.
func FromTodo(path string) ([]Issue, error) {
	written, err := read(path)
	if err != nil {
		return nil, fmt.Errorf("can't read %s: %w", path, err)
	}
	return Todo(path, written), nil
}

// Todo finds the open items in the text of a Markdown file, which are the list items that begin with [ ].
func Todo(path, written string) []Issue {
	file := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	source := []byte(written)
	var list []Issue
	var look func(ast.Node)
	look = func(node ast.Node) {
		if title, at, found := task(node, source); found {
			line := 1 + strings.Count(written[:at], "\n")
			list = append(list, open(fmt.Sprintf("%s:%d", file, line), title, nil, path))
		}
		for child := node.FirstChild(); child != nil; child = child.NextSibling() {
			look(child)
		}
	}
	look(goldmark.New().Parser().Parse(text.NewReader(source)))
	return list
}

// task gives the first line of an open item behind its [ ], and where in the source it stands.
func task(node ast.Node, source []byte) (title string, at int, found bool) {
	words := node.FirstChild()
	if node.Kind() != ast.KindListItem || words == nil || (words.Kind() != ast.KindTextBlock && words.Kind() != ast.KindParagraph) {
		return "", 0, false
	}
	line := words.Lines().At(0)
	title, found = strings.CutPrefix(string(line.Value(source)), "[ ]")
	if !found || strings.TrimSpace(title) == "" || !unicode.IsSpace(rune(title[0])) {
		return "", 0, false
	}
	return title, line.Start, true
}
