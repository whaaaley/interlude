package issues

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"strings"
)

// gh runs GitHub's own command in the current folder, and gives what it printed and what it said on stderr.
func gh(args []string) (printed []byte, said string, err error) {
	var problem bytes.Buffer
	command := exec.Command("gh", args...)
	command.Stderr = &problem
	printed, err = command.Output()
	if errors.Is(err, exec.ErrNotFound) {
		return nil, "", ErrNoGh
	}
	return printed, problem.String(), err
}

// setting reads one of the variables that gh goes by.
func setting(name string) string { return os.Getenv(name) }

// remotes gives the names of the current folder's Git remotes, and none for a folder that is no repository.
func remotes() (string, error) {
	var problem bytes.Buffer
	command := exec.Command("git", "remote")
	command.Env = append(os.Environ(), "LC_ALL=C")
	command.Stderr = &problem
	printed, err := command.Output()
	if err != nil && strings.Contains(problem.String(), "not a git repository") {
		return "", nil
	}
	if err != nil {
		return "", errors.New("git can't tell the remotes: " + reason(problem.String(), err))
	}
	return clean(string(printed)), nil
}

// read gives a file's text. Its error is the reason alone, without the path.
func read(path string) (string, error) {
	text, err := os.ReadFile(path)
	var problem *fs.PathError
	if errors.As(err, &problem) {
		return "", problem.Err
	}
	return string(text), err
}
