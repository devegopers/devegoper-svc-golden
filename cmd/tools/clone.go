package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

const usage = `usage: clone <service-name> <model-singular> <model-plural> [options]

options:
  -d, --destination <path>  destination directory (default: sibling of source named service-name)
  -s, --source <path>       source repository (default: repository containing the current directory)
  -h, --help                show this help`

func main() {
	service, singular, plural, source, destination, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(1)
	}

	if err := cloneRepository(source, destination, service, singular, plural); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("Created %s\n", destination)
}

func parseArgs(args []string) (service, singular, plural, source, destination string, err error) {
	var positional []string

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-h", "--help":
			fmt.Println(usage)
			os.Exit(0)
		case "-d", "--destination":
			i++
			if i >= len(args) {
				return "", "", "", "", "", fmt.Errorf("missing value for %s", args[i-1])
			}
			destination = args[i]
		case "-s", "--source":
			i++
			if i >= len(args) {
				return "", "", "", "", "", fmt.Errorf("missing value for %s", args[i-1])
			}
			source = args[i]
		default:
			if strings.HasPrefix(args[i], "--destination=") {
				destination = strings.TrimPrefix(args[i], "--destination=")
			} else if strings.HasPrefix(args[i], "--source=") {
				source = strings.TrimPrefix(args[i], "--source=")
			} else if strings.HasPrefix(args[i], "-d=") {
				destination = strings.TrimPrefix(args[i], "-d=")
			} else if strings.HasPrefix(args[i], "-s=") {
				source = strings.TrimPrefix(args[i], "-s=")
			} else if strings.HasPrefix(args[i], "-") {
				return "", "", "", "", "", fmt.Errorf("unknown option: %s", args[i])
			} else {
				positional = append(positional, args[i])
			}
		}
	}

	if len(positional) != 3 {
		return "", "", "", "", "", fmt.Errorf("expected 3 arguments, got %d", len(positional))
	}

	service, singular, plural = positional[0], positional[1], positional[2]
	if strings.TrimSpace(service) == "" || strings.TrimSpace(singular) == "" || strings.TrimSpace(plural) == "" {
		return "", "", "", "", "", fmt.Errorf("service name and model names cannot be empty")
	}

	if source == "" {
		source, err = findRepositoryRoot()
		if err != nil {
			return "", "", "", "", "", err
		}
	}
	source, err = filepath.Abs(source)
	if err != nil {
		return "", "", "", "", "", fmt.Errorf("resolve source: %w", err)
	}

	if destination == "" {
		destination = filepath.Join(filepath.Dir(source), service)
	}
	destination, err = filepath.Abs(destination)
	if err != nil {
		return "", "", "", "", "", fmt.Errorf("resolve destination: %w", err)
	}

	return service, singular, plural, source, destination, nil
}

func findRepositoryRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("get current directory: %w", err)
	}

	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("source repository not found; use --source")
		}
		dir = parent
	}
}

func cloneRepository(source, destination, service, singular, plural string) error {
	// #nosec G703 -- source is a user-selected CLI root and is resolved/checked before use.
	sourceInfo, err := os.Stat(source)
	if err != nil {
		return fmt.Errorf("inspect source: %w", err)
	}
	if !sourceInfo.IsDir() {
		return fmt.Errorf("source is not a directory: %s", source)
	}

	source = filepath.Clean(source)
	destination = filepath.Clean(destination)
	if isWithin(destination, source) {
		return fmt.Errorf("destination must be outside source repository")
	}
	// #nosec G703 -- destination is a user-selected CLI output path and must not already exist.
	if _, err := os.Stat(destination); err == nil {
		return fmt.Errorf("destination already exists: %s", destination)
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("inspect destination: %w", err)
	}

	singularTitle := upperFirst(singular)
	pluralTitle := upperFirst(plural)
	serviceSnake := strings.ReplaceAll(service, "-", "_")
	serviceDotted := strings.ReplaceAll(service, "-", ".")
	replacements := []replacement{
		{old: "Faqs", new: pluralTitle},
		{old: "Faq", new: singularTitle},
		{old: "faqs", new: strings.ToLower(plural)},
		{old: "faq", new: strings.ToLower(singular)},
		{old: "devegopers-svc-golden", new: service},
		{old: "devegopers_svc_golden", new: serviceSnake},
		{old: "devegopers.svc.golden", new: serviceDotted},
		{old: "devegoper-svc-golden", new: service},
		{old: "devegoper_svc_golden", new: serviceSnake},
		{old: "devegoper.svc.golden", new: serviceDotted},
	}

	// #nosec G703 -- source is validated above and every walked path is constrained to that root.
	return filepath.Walk(source, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		if rel == "." {
			// #nosec G703 -- destination is resolved outside the validated source root.
			return os.MkdirAll(destination, 0o755)
		}
		if rel == filepath.Join("cmd", "tools") && info.IsDir() {
			return filepath.SkipDir
		}
		if info.IsDir() && info.Name() == ".git" {
			return filepath.SkipDir
		}
		if rel == ".git" {
			return nil
		}

		targetRel := replaceTokens(rel, replacements)
		target := filepath.Join(destination, targetRel)
		if info.IsDir() {
			// #nosec G703 -- target is built by joining a walked relative path to the validated destination.
			return os.MkdirAll(target, info.Mode().Perm())
		}
		if info.Mode()&os.ModeSymlink != 0 {
			linkTarget, err := os.Readlink(path)
			if err != nil {
				return err
			}
			// #nosec G703 -- symlink parent is constrained to the validated destination.
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			// #nosec G122 -- intentionally recreating repository symlinks without following their targets.
			return os.Symlink(replaceTokens(linkTarget, replacements), target)
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		return copyAndReplace(path, target, info.Mode(), replacements)
	})
}

type replacement struct {
	old string
	new string
}

func upperFirst(value string) string {
	if value == "" {
		return value
	}
	runes := []rune(value)
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

func replaceTokens(value string, replacements []replacement) string {
	for _, replacement := range replacements {
		value = strings.ReplaceAll(value, replacement.old, replacement.new)
	}
	return value
}

func copyAndReplace(source, destination string, mode os.FileMode, replacements []replacement) error {
	input, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	// #nosec G703 -- parent directory is derived from the validated destination.
	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		return err
	}

	output := input
	if !containsNull(input) {
		output = []byte(replaceTokens(string(input), replacements))
	}

	// #nosec G703 -- destination is constrained to the user-selected output root.
	file, err := os.OpenFile(destination, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode.Perm())
	if err != nil {
		return err
	}
	if _, err := file.Write(output); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}

func containsNull(data []byte) bool {
	for _, value := range data {
		if value == 0 {
			return true
		}
	}
	return false
}

func isWithin(path, directory string) bool {
	relative, err := filepath.Rel(directory, path)
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}
