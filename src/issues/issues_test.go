package issues

import (
	"reflect"
	"testing"
)

func TestLinesHoldOneObjectEach(t *testing.T) {
	got, err := Lines([]Issue{
		{ID: "#7", Title: "Read <a> & b", Status: "open", Labels: []string{"bug"}, Link: "https://github.com/octocat/shop/issues/7"},
		{ID: "TODO:3", Title: "Say hello", Status: "open", Link: "TODO.md"},
	})
	want := `{"id":"#7","title":"Read <a> & b","status":"open","labels":["bug"],"link":"https://github.com/octocat/shop/issues/7"}
{"id":"TODO:3","title":"Say hello","status":"open","link":"TODO.md"}
`
	if err != nil || string(got) != want {
		t.Errorf("got %s %v\nwant %s", got, err, want)
	}
}

func TestGitHub(t *testing.T) {
	printed := []byte(`[{"number":12,"title":"Two\nlines\u0007","url":"https://github.com/octocat/shop/issues/12","labels":[{"name":"bug"},{"name":"P1"}]},{"number":7,"title":"Plain","url":"https://github.com/octocat/shop/issues/7","labels":[]}]`)
	for _, test := range []struct {
		title, name string
		want        []Issue
	}{
		{"the project's own", "", []Issue{
			{"#12", "Two lines", "open", []string{"bug", "P1"}, "https://github.com/octocat/shop/issues/12"},
			{"#7", "Plain", "open", nil, "https://github.com/octocat/shop/issues/7"},
		}},
		{"one of several", "shop", []Issue{
			{"shop#12", "Two lines", "open", []string{"shop", "bug", "P1"}, "https://github.com/octocat/shop/issues/12"},
			{"shop#7", "Plain", "open", []string{"shop"}, "https://github.com/octocat/shop/issues/7"},
		}},
	} {
		t.Run(test.title, func(t *testing.T) {
			got, err := GitHub(test.name, printed)
			if err != nil || !reflect.DeepEqual(got, test.want) {
				t.Errorf("got %q %v\nwant %q", got, err, test.want)
			}
		})
	}
	if _, err := GitHub("", []byte("no JSON")); err == nil {
		t.Error("an answer that is no JSON passes")
	}
}

func TestTodo(t *testing.T) {
	text := "# Work\r\n\r\n- [ ] Say hello\r\n- [x] Done\r\n  * [ ] Below another\r\n3. [ ] Numbered\t twice\r\n- [ ]\r\n- [ ]no space\r\n\r\n```md\r\n- [ ] An example\r\n```\r\n+ [ ] Last\r\n"
	want := []Issue{
		{"TODO:3", "Say hello", "open", nil, "../shop/TODO.md"},
		{"TODO:5", "Below another", "open", nil, "../shop/TODO.md"},
		{"TODO:6", "Numbered twice", "open", nil, "../shop/TODO.md"},
		{"TODO:13", "Last", "open", nil, "../shop/TODO.md"},
	}
	if got := Todo("../shop/TODO.md", text); !reflect.DeepEqual(got, want) {
		t.Errorf("got %q\nwant %q", got, want)
	}
}

func TestNames(t *testing.T) {
	got := Names([]string{"octocat/shop", "octocat/api", "mona/shop", "github.example.com/mona/site"})
	want := []string{"octocat/shop", "api", "mona/shop", "site"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestTodoPassesOverCode(t *testing.T) {
	text := "````md\n```\n- [ ] Inside\n````\n```- [ ] a``` is code within a line\n- [ ] After\n~~~\n```\n- [ ] Inside\n~~~\n- [ ] Last\n"
	want := []Issue{
		{"TODO:6", "After", "open", nil, "TODO.md"},
		{"TODO:11", "Last", "open", nil, "TODO.md"},
	}
	if got := Todo("TODO.md", text); !reflect.DeepEqual(got, want) {
		t.Errorf("got %q\nwant %q", got, want)
	}
}

// Saga refuses a whole list for one empty text, so an issue without a title carries its number.
func TestGitHubWithoutATitle(t *testing.T) {
	got, err := GitHub("", []byte(`[{"number":3,"title":"\u0000 \n","url":"https://github.com/octocat/shop/issues/3","labels":[{"name":" "}]}]`))
	want := []Issue{{"#3", "#3", "open", nil, "https://github.com/octocat/shop/issues/3"}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %q %v\nwant %q", got, err, want)
	}
}

func TestTodoPassesOverCodeInAList(t *testing.T) {
	text := "- ```md\n  - [ ] Inside\n  - ```\n  - [ ] Still inside\n  ```\n1. - ~~~\n     - [ ] Inside\n     ~~~\n- [ ] Last\n"
	want := []Issue{{"TODO:9", "Last", "open", nil, "TODO.md"}}
	if got := Todo("TODO.md", text); !reflect.DeepEqual(got, want) {
		t.Errorf("got %q\nwant %q", got, want)
	}
}

func TestTodoGoesOnAfterAnItemsCode(t *testing.T) {
	text := "- ```md\n  example\n- [ ] Real\n- Steps\n\n  ```\n  - [ ] Inside\n- [ ] Next\n\n> - [ ] Quoted\n\n<!--\n- [ ] Hidden\n-->\n"
	want := []Issue{
		{"TODO:3", "Real", "open", nil, "TODO.md"},
		{"TODO:8", "Next", "open", nil, "TODO.md"},
		{"TODO:10", "Quoted", "open", nil, "TODO.md"},
	}
	if got := Todo("TODO.md", text); !reflect.DeepEqual(got, want) {
		t.Errorf("got %q\nwant %q", got, want)
	}
}
