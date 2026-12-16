package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type inputSet struct {
	Entries  []registration
	Portal   bool
	Advanced bool
}

func isControlCommand(s string) bool {
	switch s {
	case "status", "reload", "restart", "stop":
		return true
	}
	return false
}
func previewFile(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".html", ".htm", ".md", ".markdown", ".json", ".csv":
		return true
	}
	return false
}
func relativeWithin(root, name string) (string, bool) {
	rel, err := filepath.Rel(root, name)
	return rel, err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

func collectInputs(args []string) (inputSet, error) { return collectFilteredInputs(args, fileFilter{}) }
func collectFilteredInputs(args []string, filter fileFilter) (inputSet, error) {
	result := inputSet{}
	prefix := ""
	explicit := false
	sourcesOnly := false
	var sources []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			sourcesOnly = true
			sources = append(sources, args[i+1:]...)
			break
		}
		if arg == "--as" || strings.HasPrefix(arg, "--as=") {
			if explicit {
				return result, fmt.Errorf("--as は1回だけ指定してください")
			}
			explicit = true
			value := strings.TrimPrefix(arg, "--as=")
			if arg == "--as" {
				i++
				if i == len(args) {
					return result, fmt.Errorf("--as に公開先を指定してください")
				}
				value = args[i]
			}
			var err error
			prefix, err = normalizeFolder(value)
			if err != nil {
				return result, err
			}
		} else {
			sources = append(sources, arg)
		}
	}
	args = sources
	if !explicit && !sourcesOnly && len(args) >= 2 {
		last := strings.TrimRight(args[len(args)-1], "/")
		info, err := os.Stat(last)
		if err == nil && info.IsDir() {
			return result, fmt.Errorf("末尾の %q は実在するフォルダのため入力と公開先が曖昧です。公開先なら --as %q、入力なら serve -- <入力...> を指定してください", args[len(args)-1], last)
		}
		if os.IsNotExist(err) && filepath.Ext(last) == "" {
			prefix, err = normalizeFolder(last)
			if err != nil {
				return result, err
			}
			args = args[:len(args)-1]
		}
	}
	result.Portal = len(args) > 1
	result.Advanced = len(args) > 1 || prefix != ""
	var roots []string
	var paths []string
	var directories []bool
	for _, arg := range args {
		abs, err := filepath.Abs(arg)
		if err != nil {
			return result, err
		}
		abs, err = filepath.EvalSymlinks(abs)
		if err != nil {
			return result, err
		}
		info, err := os.Stat(abs)
		if err != nil {
			return result, err
		}
		if !info.IsDir() && !info.Mode().IsRegular() {
			return result, fmt.Errorf("通常ファイルまたはディレクトリを指定してください: %s", arg)
		}
		paths = append(paths, abs)
		directories = append(directories, info.IsDir())
		root := filepath.Dir(abs)
		if info.IsDir() {
			root = abs
			result.Portal = true
			result.Advanced = true
		}
		roots = append(roots, root)
	}
	seen := map[string]bool{}
	add := func(name, root string) {
		if seen[name] {
			return
		}
		seen[name] = true
		result.Entries = append(result.Entries, registration{Path: name, Root: root, Prefix: prefix})
	}
	for i, name := range paths {
		if directories[i] {
			err := filepath.WalkDir(name, func(p string, entry fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if entry.IsDir() {
					return nil
				}
				if entry.Type()&os.ModeSymlink != 0 || !previewFile(p) || !filter.Allows(p) {
					return nil
				}
				info, err := entry.Info()
				if err != nil {
					return err
				}
				if info.Mode().IsRegular() {
					add(p, name)
				}
				return nil
			})
			if err != nil {
				return result, err
			}
		} else if previewFile(name) {
			if filter.Allows(name) {
				add(name, filepath.Dir(name))
			}
		} else if len(args) == 1 {
			return result, fmt.Errorf("HTML / Markdown / JSON / CSV を指定してください: %s", name)
		}
	}
	if len(result.Entries) == 0 {
		return result, fmt.Errorf("指定条件に一致する HTML / Markdown / JSON / CSV が見つかりませんでした")
	}
	// Parent source roots absorb their descendants, keeping expanded docs/* paths together.
	for i := range result.Entries {
		entry := &result.Entries[i]
		for _, root := range roots {
			if _, ok := relativeWithin(root, entry.Root); ok {
				entry.Root = root
			}
		}
	}
	if prefix != "" && len(args) > 1 {
		// A shared destination needs one source root, including globs of sibling folders.
		common := roots[0]
		for _, root := range roots[1:] {
			for {
				if _, ok := relativeWithin(common, root); ok {
					break
				}
				common = filepath.Dir(common)
			}
		}
		if common == string(filepath.Separator) {
			return result, fmt.Errorf("共通の公開先には同じディレクトリ配下の入力を指定してください")
		}
		for i := range result.Entries {
			result.Entries[i].Root = common
		}
	}
	return result, nil
}
