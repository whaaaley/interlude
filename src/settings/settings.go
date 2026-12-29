// Package settings reads interlude.toml.
package settings

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// Project says where one project's work is listed.
type Project struct {
	GitHub []string `toml:"github"`
	Author string   `toml:"author"`
	Todo   string   `toml:"todo"`
}

type file struct {
	Version int                `toml:"version"`
	Project map[string]Project `toml:"project"`
}

// Here gives what the settings say about the project in the current folder, which is nothing when there is no file.
func Here() (Project, error) {
	home, err := homeFolder()
	if err != nil {
		return Project{}, err
	}
	path := filepath.Join(configFolder(home), "interlude", "interlude.toml")
	text, err := read(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Project{}, nil
	}
	if err != nil {
		return Project{}, err
	}
	projects, err := Read(text, home)
	if err != nil {
		return Project{}, fmt.Errorf("%s: %w", path, err)
	}
	var names []string
	for _, folder := range slices.Sorted(maps.Keys(projects)) {
		here, err := isHere(folder)
		if err != nil {
			return Project{}, err
		}
		if here {
			names = append(names, folder)
		}
	}
	if len(names) > 1 {
		return Project{}, fmt.Errorf("%s: %q and %q are one folder", path, names[0], names[1])
	}
	if len(names) == 0 {
		return Project{}, nil
	}
	return projects[names[0]], nil
}

// Read gives what the file says about each project, by its folder. A folder that begins with ~ lies below home.
func Read(text []byte, home string) (map[string]Project, error) {
	var written file
	// The decoder takes a key in any case, so the names are looked at on their own.
	var keys map[string]any
	if err := errors.Join(toml.Unmarshal(text, &written), toml.Unmarshal(text, &keys)); err != nil {
		return nil, err
	}
	if err := known(keys, "version", "project"); err != nil {
		return nil, err
	}
	if written.Version != 1 {
		return nil, fmt.Errorf("version is %d, and interlude reads version 1", written.Version)
	}
	blocks, _ := keys["project"].(map[string]any)
	projects := map[string]Project{}
	for _, name := range slices.Sorted(maps.Keys(written.Project)) {
		folder := name
		if rest, below := strings.CutPrefix(name, "~/"); below {
			folder = filepath.Join(home, rest)
		}
		if !filepath.IsAbs(folder) {
			return nil, fmt.Errorf("project %q is no folder that begins with / or ~/", name)
		}
		folder = filepath.Clean(folder)
		if _, twice := projects[folder]; twice {
			return nil, fmt.Errorf("project %q is there twice", name)
		}
		block, _ := blocks[name].(map[string]any)
		if err := check(written.Project[name], block); err != nil {
			return nil, fmt.Errorf("project %q: %w", name, err)
		}
		projects[folder] = written.Project[name]
	}
	return projects, nil
}

func known(keys map[string]any, names ...string) error {
	for _, key := range slices.Sorted(maps.Keys(keys)) {
		if !slices.Contains(names, key) {
			return fmt.Errorf("unknown key %q, which can be %s", key, strings.Join(names, ", "))
		}
	}
	return nil
}

// check holds a project against the keys its block has, since an empty value must not pass for one left out.
func check(project Project, keys map[string]any) error {
	if err := known(keys, "github", "author", "todo"); err != nil {
		return err
	}
	empty := map[string]bool{
		"github": len(project.GitHub) == 0,
		"author": strings.TrimSpace(project.Author) == "",
		"todo":   strings.TrimSpace(project.Todo) == "",
	}
	for _, key := range slices.Sorted(maps.Keys(keys)) {
		if empty[key] {
			return fmt.Errorf("%s is empty", key)
		}
	}
	seen := map[string]bool{}
	for _, repository := range project.GitHub {
		if !isRepository(repository) {
			return fmt.Errorf("github holds %q, which is not written as owner/name", repository)
		}
		// GitHub takes a repository's name in any case.
		name := strings.ToLower(repository)
		if seen[name] {
			return fmt.Errorf("github holds %q twice", repository)
		}
		seen[name] = true
	}
	return nil
}

// isRepository takes owner/name, or host/owner/name for a server other than github.com, as gh does.
func isRepository(text string) bool {
	parts := strings.Split(text, "/")
	return (len(parts) == 2 || len(parts) == 3) && !slices.Contains(parts, "") && !strings.ContainsAny(text, " \t\r\n")
}
