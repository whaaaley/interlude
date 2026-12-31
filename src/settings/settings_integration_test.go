package settings

import (
	"fmt"
	"path/filepath"
	"reflect"
	"testing"
)

func TestRead(t *testing.T) {
	home, other := t.TempDir(), t.TempDir()
	got, err := Read(fmt.Appendf(nil, `version = 1

[project."~/work/shop-loop"]
github = ["octocat/shop", "octocat/shop-api"]
author = "octocat"

[project.'%s/']
todo = "../plan/TODO.md"
`, other), home)
	want := map[string]Project{
		filepath.Join(home, "work", "shop-loop"): {GitHub: []string{"octocat/shop", "octocat/shop-api"}, Author: "octocat"},
		other:                                    {Todo: "../plan/TODO.md"},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v %v\nwant %v", got, err, want)
	}
}

func TestReadRefuses(t *testing.T) {
	for name, text := range map[string]string{
		"no version":                  "[project.\"~/a\"]\ntodo = \"TODO.md\"\n",
		"another version":             "version = 2\n",
		"an unknown key":              "version = 1\n[project.\"~/a\"]\ngitlab = [\"a/b\"]\n",
		"no TOML":                     "version = \n",
		"no source":                   "version = 1\n[project.\"~/a\"]\n",
		"an author alone":             "version = 1\n[project.\"~/a\"]\nauthor = \"b\"\n",
		"an author without github":    "version = 1\n[project.\"~/a\"]\nauthor = \"b\"\ntodo = \"TODO.md\"\n",
		"no repository":               "version = 1\n[project.\"~/a\"]\ngithub = []\n",
		"half a repository":           "version = 1\n[project.\"~/a\"]\ngithub = [\"shop\"]\n",
		"a repository twice":          "version = 1\n[project.\"~/a\"]\ngithub = [\"a/b\", \"a/b\"]\n",
		"an empty file name":          "version = 1\n[project.\"~/a\"]\ntodo = \"\"\n",
		"an empty author":             "version = 1\n[project.\"~/a\"]\ngithub = [\"a/b\"]\nauthor = \"\"\n",
		"one repository in two cases": "version = 1\n[project.\"~/a\"]\ngithub = [\"a/b\", \"A/B\"]\n",
		"a folder that is none":       "version = 1\n[project.\"work/a\"]\ntodo = \"TODO.md\"\n",
		"one folder twice":            "version = 1\n[project.\"~/a\"]\ntodo = \"TODO.md\"\n[project.\"~/a/\"]\ntodo = \"TODO.md\"\n",
	} {
		t.Run(name, func(t *testing.T) {
			if got, err := Read([]byte(text), t.TempDir()); err == nil {
				t.Errorf("passes as %v", got)
			}
		})
	}
}
