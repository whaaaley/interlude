package issues

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"strings"
	"sync"
)

// ErrNoGh says that gh, GitHub's own command, is not installed.
var ErrNoGh = errors.New("gh is not installed")

// FromGitHub lists the open issues of each repository, in their order.
// With an author, only the issues that account opened count.
func FromGitHub(repositories []string, author string) ([]Issue, error) {
	names := Names(repositories)
	found, problems := make([][]Issue, len(names)), make([]error, len(names))
	var all sync.WaitGroup
	for at, name := range names {
		all.Go(func() { found[at], problems[at] = fetch(repositories[at], name, author) })
	}
	all.Wait()
	var list []Issue
	for at := range names {
		if problems[at] != nil {
			return nil, problems[at]
		}
		list = append(list, found[at]...)
	}
	return list, nil
}

func fetch(repository, name, author string) ([]Issue, error) {
	args := []string{"issue", "list", "--state", "open", "--limit", "1000", "--json", "number,title,url,labels", "-R", whole(repository)}
	if author != "" {
		args = append(args, "--author", author)
	}
	printed, said, err := gh(args)
	if errors.Is(err, ErrNoGh) {
		return nil, err
	}
	if err != nil {
		return nil, fmt.Errorf("gh can't read %s: %s", repository, reason(said, err))
	}
	list, err := GitHub(name, printed)
	if err != nil {
		return nil, fmt.Errorf("gh's answer about %s can't be read: %w", repository, err)
	}
	return list, nil
}

// whole names the server too, since gh would else take the one its own settings prefer.
func whole(repository string) string {
	if strings.Count(repository, "/") == 1 {
		return "github.com/" + repository
	}
	return repository
}

// Names gives each repository the name its issues carry: none for the only one, or else the last part, or all of it when two end alike.
func Names(repositories []string) []string {
	if len(repositories) == 1 {
		return []string{""}
	}
	count := map[string]int{}
	for _, repository := range repositories {
		count[strings.ToLower(path.Base(repository))]++
	}
	names := make([]string, len(repositories))
	for at, repository := range repositories {
		names[at] = path.Base(repository)
		if count[strings.ToLower(names[at])] > 1 {
			names[at] = repository
		}
	}
	return names
}

// GitHub reads what gh printed about one repository. Without a name, the issues carry their number alone.
func GitHub(name string, printed []byte) ([]Issue, error) {
	var answer []struct {
		Number int
		Title  string
		URL    string
		Labels []struct{ Name string }
	}
	if err := json.Unmarshal(printed, &answer); err != nil {
		return nil, err
	}
	var list []Issue
	for _, issue := range answer {
		labels := []string{name}
		for _, label := range issue.Labels {
			labels = append(labels, label.Name)
		}
		list = append(list, open(fmt.Sprintf("%s#%d", name, issue.Number), issue.Title, labels, issue.URL))
	}
	return list, nil
}

// Repository gives the name of the current folder's own repository on GitHub, and none when the folder has no remote.
// An error says that there may be one, and why it can't be told.
func Repository() (string, error) {
	remotes, err := remotes()
	if err != nil || remotes == "" {
		return "", err
	}
	printed, said, err := gh([]string{"repo", "view", "--json", "url", "--jq", ".url"})
	if errors.Is(err, ErrNoGh) {
		return "", err
	}
	if err != nil {
		return "", errors.New("gh can't tell the repository: " + reason(said, err))
	}
	// gh takes a name without a server for one on github.com.
	name := strings.TrimPrefix(clean(string(printed)), "https://")
	return strings.TrimPrefix(name, "github.com/"), nil
}

// reason is gh's first line, or how it ended when it said nothing.
func reason(said string, err error) string {
	first, _, _ := strings.Cut(strings.TrimSpace(said), "\n")
	return cmp.Or(clean(first), err.Error())
}
