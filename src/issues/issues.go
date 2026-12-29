// Package issues turns what a tracker answered into the lines saga reads.
package issues

import (
	"bytes"
	"cmp"
	"encoding/json"
	"strings"
	"unicode"
)

// Issue is one line for saga's hooks.issues.
type Issue struct {
	ID     string   `json:"id"`
	Title  string   `json:"title"`
	Status string   `json:"status"`
	Labels []string `json:"labels,omitempty"`
	Link   string   `json:"link,omitempty"`
}

// open makes an open issue whose texts saga takes: it refuses an empty one, and one with a control sign.
func open(id, title string, labels []string, link string) Issue {
	issue := Issue{ID: clean(id), Status: "open", Link: clean(link)}
	issue.Title = cmp.Or(clean(title), issue.ID)
	for _, label := range labels {
		if label = clean(label); label != "" {
			issue.Labels = append(issue.Labels, label)
		}
	}
	return issue
}

// clean puts a text on one line, with one space between its words and no control sign.
func clean(text string) string {
	return strings.Join(strings.FieldsFunc(text, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }), " ")
}

// Lines writes one JSON object a line.
func Lines(list []Issue) ([]byte, error) {
	var text bytes.Buffer
	encoder := json.NewEncoder(&text)
	encoder.SetEscapeHTML(false)
	for _, issue := range list {
		if err := encoder.Encode(issue); err != nil {
			return nil, err
		}
	}
	return text.Bytes(), nil
}
