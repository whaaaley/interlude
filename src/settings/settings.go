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
	"unicode"

	"github.com/pelletier/go-toml/v2"
)

// Project says where one project's work is listed.
type Project struct {
	GitHub []string `toml:"github"`
	Author string   `toml:"author"`
	Todo   string   `toml:"todo"`
}

// Sources gives the project's sources, in the order they are listed.
func (project Project) Sources() []string {
	var sources []string
	if len(project.GitHub) > 0 {
		sources = append(sources, "github")
	}
	if project.Todo != "" {
		sources = append(sources, "todo")
	}
	return sources
}

type file struct {
	Version int                `toml:"version"`
	Project map[string]Project `toml:"project"`
}

// Place is where the project in the current folder stands in the settings, or would stand.
type Place struct {
	File   string
	Folder string // as the file would name it
	New    bool   // there is no such file yet, or nothing in it
	Block  bool   // the file has a block for the project
}

// Lines writes the project's block, below the version when the file is new.
func (place Place) Lines(project Project) string {
	var lines []string
	if place.New {
		lines = append(lines, "version = 1", "")
	}
	lines = append(lines, "[project."+quoted(place.Folder)+"]")
	if len(project.GitHub) > 0 {
		var names []string
		for _, repository := range project.GitHub {
			names = append(names, quoted(repository))
		}
		lines = append(lines, "github = ["+strings.Join(names, ", ")+"]")
		if project.Author != "" {
			lines = append(lines, "author = "+quoted(project.Author))
		}
	}
	if project.Todo != "" {
		lines = append(lines, "todo = "+quoted(project.Todo))
	}
	return strings.Join(lines, "\n")
}

// quoted writes a text as TOML's basic string.
func quoted(text string) string {
	var written strings.Builder
	written.WriteByte('"')
	for _, sign := range text {
		switch {
		case sign == '"' || sign == '\\':
			written.WriteString(`\` + string(sign))
		case unicode.IsControl(sign):
			fmt.Fprintf(&written, `\u%04X`, sign)
		default:
			written.WriteRune(sign)
		}
	}
	written.WriteByte('"')
	return written.String()
}

// below writes a folder from ~ on when it lies below home, with / on every system.
func below(folder, home string) string {
	rest, err := filepath.Rel(home, folder)
	if err != nil || rest == "." || rest == ".." || strings.HasPrefix(rest, ".."+string(filepath.Separator)) {
		return filepath.ToSlash(folder)
	}
	return "~/" + filepath.ToSlash(rest)
}

// Here gives what the settings say about the project in the current folder, which is nothing when they don't name it.
func Here() (Project, Place, error) {
	home, err := homeFolder()
	if err != nil {
		return Project{}, Place{}, err
	}
	path := filepath.Join(configFolder(home), "interlude", "interlude.toml")
	current, err := currentFolder()
	if err != nil {
		return Project{}, Place{}, err
	}
	place := Place{File: path, Folder: below(current, home)}
	text, err := read(path)
	if errors.Is(err, fs.ErrNotExist) {
		place.New = true
		return Project{}, place, nil
	}
	if err != nil {
		return Project{}, Place{}, err
	}
	if strings.TrimSpace(string(text)) == "" {
		place.New = true
		return Project{}, place, nil
	}
	projects, err := Read(text, home)
	if err != nil {
		return Project{}, Place{}, fmt.Errorf("%s: %w", path, err)
	}
	var names []string
	for _, folder := range slices.Sorted(maps.Keys(projects)) {
		here, err := isHere(folder)
		if err != nil {
			return Project{}, Place{}, err
		}
		if here {
			names = append(names, folder)
		}
	}
	if len(names) > 1 {
		return Project{}, Place{}, fmt.Errorf("%s: %q and %q are one folder", path, names[0], names[1])
	}
	if len(names) == 0 {
		return Project{}, place, nil
	}
	place.Block = true
	return projects[names[0]], place, nil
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
