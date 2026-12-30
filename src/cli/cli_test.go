package cli

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

func TestHelpIsTheReadmesPage(t *testing.T) {
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, arg := range []string{"help", "--help"} {
		var out bytes.Buffer
		if code := Run([]string{arg}, noInput, &out, io.Discard); code != 0 || !strings.Contains(string(readme), "```\n"+out.String()+"```\n") {
			t.Errorf("%s: exit %d, and the README shows another page than\n%s", arg, code, out.String())
		}
	}
}

func TestVersion(t *testing.T) {
	for _, arg := range []string{"--version", "-v"} {
		var out bytes.Buffer
		if code := Run([]string{arg}, noInput, &out, io.Discard); code != 0 || !strings.HasPrefix(out.String(), "interlude ") {
			t.Errorf("%s: exit %d, printed %q", arg, code, out.String())
		}
	}
}
