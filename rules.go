package main

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

// Route maps a prompt prefix to a named handler.
type Route struct {
	Name     string
	Prefix   string
	Handler  string
	Priority int
}

// RuleSet is a parsed routing table.
type RuleSet struct {
	Routes  []Route
	Default string
}

const defaultHandler = "unrouted"

// ParseRules reads an INI style rules file.
func ParseRules(r io.Reader) (*RuleSet, error) {
	set := &RuleSet{Default: defaultHandler}
	scanner := bufio.NewScanner(r)
	var current *Route
	for line := 1; scanner.Scan(); line++ {
		text := strings.TrimSpace(scanner.Text())
		if text == "" || strings.HasPrefix(text, "#") || strings.HasPrefix(text, ";") {
			continue
		}
		if strings.HasPrefix(text, "[") && strings.HasSuffix(text, "]") {
			name := strings.TrimSpace(text[1 : len(text)-1])
			if name == "" {
				return nil, fmt.Errorf("line %d: empty section name", line)
			}
			if current != nil {
				set.Routes = append(set.Routes, *current)
			}
			current = &Route{Name: name}
			continue
		}
		key, value, ok := strings.Cut(text, "=")
		if !ok {
			return nil, fmt.Errorf("line %d: expected key = value", line)
		}
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		if current == nil {
			if key != "default" {
				return nil, fmt.Errorf("line %d: setting outside a section", line)
			}
			set.Default = value
			continue
		}
		switch key {
		case "prefix":
			current.Prefix = value
		case "handler":
			current.Handler = value
		case "priority":
			n, err := strconv.Atoi(value)
			if err != nil {
				return nil, fmt.Errorf("line %d: priority must be a number", line)
			}
			current.Priority = n
		default:
			return nil, fmt.Errorf("line %d: unknown key %q", line, key)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if current != nil {
		set.Routes = append(set.Routes, *current)
	}
	if err := set.validate(); err != nil {
		return nil, err
	}
	sort.SliceStable(set.Routes, func(i, j int) bool {
		a, b := set.Routes[i], set.Routes[j]
		if a.Priority != b.Priority {
			return a.Priority > b.Priority
		}
		return len(a.Prefix) > len(b.Prefix)
	})
	return set, nil
}

func (s *RuleSet) validate() error {
	seen := make(map[string]bool, len(s.Routes))
	for _, route := range s.Routes {
		if route.Prefix == "" {
			return fmt.Errorf("route %q has no prefix", route.Name)
		}
		if route.Handler == "" {
			return fmt.Errorf("route %q has no handler", route.Name)
		}
		if seen[route.Name] {
			return fmt.Errorf("duplicate route %q", route.Name)
		}
		seen[route.Name] = true
	}
	return nil
}

// Match returns the first route whose prefix starts the prompt.
func (s *RuleSet) Match(prompt string) (Route, bool) {
	for _, route := range s.Routes {
		if strings.HasPrefix(prompt, route.Prefix) {
			return route, true
		}
	}
	return Route{Name: "default", Handler: s.Default}, false
}
