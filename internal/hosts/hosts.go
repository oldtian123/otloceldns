package hosts

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"otlocaldns/internal/config"
)

const (
	blockBegin = "# BEGIN LOCALDNS MANAGED BLOCK"
	blockEnd   = "# END LOCALDNS MANAGED BLOCK"
)

type Entry struct {
	IP     string
	Domain string
}

type Result struct {
	Path    string
	Entries []Entry
	Skipped []string
	Changed bool
	Content string
}

func DefaultPath() string {
	if runtime.GOOS == "windows" {
		if systemRoot := os.Getenv("SystemRoot"); systemRoot != "" {
			return filepath.Join(systemRoot, "System32", "drivers", "etc", "hosts")
		}
		return `C:\Windows\System32\drivers\etc\hosts`
	}
	return "/etc/hosts"
}

func Apply(cfg config.Config, hostsPath string, dryRun bool) (Result, error) {
	path := resolvePath(hostsPath)
	current, newline, err := readHosts(path)
	if err != nil {
		return Result{}, err
	}

	entries, skipped := EntriesFromRules(cfg.Rules)
	next := removeManagedBlock(current)
	if len(entries) > 0 {
		next = appendBlock(next, renderBlock(entries))
	}
	next = restoreNewlines(next, newline)

	result := Result{
		Path:    path,
		Entries: entries,
		Skipped: skipped,
		Changed: next != current,
		Content: next,
	}
	if dryRun || !result.Changed {
		return result, nil
	}

	if err := os.WriteFile(path, []byte(next), 0644); err != nil {
		return Result{}, fmt.Errorf("write hosts file %q: %w", path, err)
	}
	return result, nil
}

func Remove(hostsPath string, dryRun bool) (Result, error) {
	path := resolvePath(hostsPath)
	current, newline, err := readHosts(path)
	if err != nil {
		return Result{}, err
	}

	next := restoreNewlines(removeManagedBlock(current), newline)
	result := Result{
		Path:    path,
		Changed: next != current,
		Content: next,
	}
	if dryRun || !result.Changed {
		return result, nil
	}

	if err := os.WriteFile(path, []byte(next), 0644); err != nil {
		return Result{}, fmt.Errorf("write hosts file %q: %w", path, err)
	}
	return result, nil
}

func EntriesFromRules(rules []config.Rule) ([]Entry, []string) {
	entries := []Entry{}
	skipped := []string{}
	positions := map[string]int{}

	for _, rule := range rules {
		domain := config.NormalizeDomain(rule.Domain)
		if strings.HasPrefix(domain, "*.") {
			skipped = append(skipped, domain)
			continue
		}

		entry := Entry{IP: rule.IP, Domain: domain}
		if pos, ok := positions[domain]; ok {
			entries[pos] = entry
			continue
		}
		positions[domain] = len(entries)
		entries = append(entries, entry)
	}

	return entries, skipped
}

func renderBlock(entries []Entry) string {
	lines := []string{
		blockBegin,
		"# Managed by localdns. Manual edits inside this block may be overwritten.",
		"# hosts files do not support wildcard domains; use system DNS 127.0.0.1 for wildcard rules.",
	}
	for _, entry := range entries {
		lines = append(lines, fmt.Sprintf("%s %s", entry.IP, entry.Domain))
	}
	lines = append(lines, blockEnd)
	return strings.Join(lines, "\n")
}

func removeManagedBlock(content string) string {
	normalized := normalizeNewlines(content)
	lines := strings.Split(normalized, "\n")
	out := make([]string, 0, len(lines))
	inBlock := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == blockBegin {
			inBlock = true
			continue
		}
		if trimmed == blockEnd {
			inBlock = false
			continue
		}
		if !inBlock {
			out = append(out, line)
		}
	}

	return strings.TrimRight(strings.Join(out, "\n"), "\n")
}

func appendBlock(content, block string) string {
	content = strings.TrimRight(normalizeNewlines(content), "\n")
	if content == "" {
		return block + "\n"
	}
	return content + "\n\n" + block + "\n"
}

func readHosts(path string) (string, string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", "\n", nil
		}
		return "", "", fmt.Errorf("read hosts file %q: %w", path, err)
	}
	content := string(data)
	newline := "\n"
	if strings.Contains(content, "\r\n") {
		newline = "\r\n"
	}
	return content, newline, nil
}

func resolvePath(path string) string {
	if strings.TrimSpace(path) == "" {
		return DefaultPath()
	}
	return path
}

func normalizeNewlines(content string) string {
	content = strings.ReplaceAll(content, "\r\n", "\n")
	return strings.ReplaceAll(content, "\r", "\n")
}

func restoreNewlines(content, newline string) string {
	if newline == "\r\n" {
		return strings.ReplaceAll(content, "\n", "\r\n")
	}
	return content
}
