package cli

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestVersion(t *testing.T) {
	for _, arg := range []string{"--version", "-v"} {
		var out bytes.Buffer
		if code := Run([]string{arg}, noInput, &out, io.Discard); code != 0 || !strings.HasPrefix(out.String(), "interlude ") {
			t.Errorf("%s: exit %d, printed %q", arg, code, out.String())
		}
	}
}
