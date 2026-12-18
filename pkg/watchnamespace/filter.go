// Package watchnamespace parses WATCH_NAMESPACE: a comma-separated list of namespace names or path.Match patterns.
// Entries prefixed with "!" exclude namespaces. Without included entries all namespaces are included.
package watchnamespace

import (
	"fmt"
	"path"
	"strings"
)

const allPattern = "*"

// Filter decides which namespaces the operator watches.
type Filter struct {
	include []string
	exclude []string
}

// Parse reads a WATCH_NAMESPACE value.
func Parse(value string) (*Filter, error) {
	f := &Filter{}

	for _, raw := range strings.Split(value, ",") {
		entry := strings.TrimSpace(raw)
		if entry == "" {
			continue
		}

		target := &f.include

		if strings.HasPrefix(entry, "!") {
			entry = strings.TrimSpace(strings.TrimPrefix(entry, "!"))
			target = &f.exclude
		}

		if entry == "" {
			return nil, fmt.Errorf("WATCH_NAMESPACE %q contains an exclusion without a namespace", value)
		}

		if _, err := path.Match(entry, ""); err != nil {
			return nil, fmt.Errorf("WATCH_NAMESPACE %q contains the invalid pattern %q: %w", value, entry, err)
		}

		*target = append(*target, entry)
	}

	if len(f.include) == 0 {
		f.include = []string{allPattern}
	}

	return f, nil
}

// Match reports whether the operator watches the namespace. Cluster-scoped objects (empty namespace) always match.
func (f *Filter) Match(namespace string) bool {
	if namespace == "" {
		return true
	}

	for _, pattern := range f.exclude {
		if matches(pattern, namespace) {
			return false
		}
	}

	for _, pattern := range f.include {
		if matches(pattern, namespace) {
			return true
		}
	}

	return false
}

// Namespaces returns the watched namespaces when the filter is a plain list of names. It returns nil when the
// filter contains a pattern or an exclusion; the operator then needs a cluster-wide cache.
func (f *Filter) Namespaces() []string {
	if len(f.exclude) > 0 {
		return nil
	}

	for _, entry := range f.include {
		if isPattern(entry) {
			return nil
		}
	}

	return append([]string(nil), f.include...)
}

// All reports whether the filter watches every namespace without restriction.
func (f *Filter) All() bool {
	if len(f.exclude) > 0 {
		return false
	}

	for _, entry := range f.include {
		if entry == allPattern {
			return true
		}
	}

	return false
}

// String returns the normalized filter for logging.
func (f *Filter) String() string {
	entries := append([]string(nil), f.include...)
	for _, entry := range f.exclude {
		entries = append(entries, "!"+entry)
	}

	return strings.Join(entries, ",")
}

func matches(pattern, namespace string) bool {
	ok, _ := path.Match(pattern, namespace)

	return ok
}

func isPattern(entry string) bool {
	return strings.ContainsAny(entry, `*?[\`)
}
