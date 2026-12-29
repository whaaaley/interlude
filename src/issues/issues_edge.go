package issues

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"os/exec"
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

// read gives a file's text. Its error is the reason alone, without the path.
func read(path string) (string, error) {
	text, err := os.ReadFile(path)
	var problem *fs.PathError
	if errors.As(err, &problem) {
		return "", problem.Err
	}
	return string(text), err
}
