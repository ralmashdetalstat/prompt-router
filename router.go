package main

import (
	"fmt"
	"sort"
)

// Decision records how a single prompt was routed.
type Decision struct {
	Prompt  string
	Route   string
	Handler string
	Matched bool
}

// Router applies a RuleSet and counts handler usage.
type Router struct {
	rules  *RuleSet
	counts map[string]int
}

func NewRouter(rules *RuleSet) *Router {
	return &Router{rules: rules, counts: make(map[string]int)}
}

func (r *Router) Route(prompt string) Decision {
	route, matched := r.rules.Match(prompt)
	decision := Decision{Prompt: prompt, Route: route.Name, Handler: route.Handler, Matched: matched}
	r.counts[decision.Handler]++
	return decision
}

// Stats returns one "handler count" line per handler, sorted by name.
func (r *Router) Stats() []string {
	names := make([]string, 0, len(r.counts))
	for name := range r.counts {
		names = append(names, name)
	}
	sort.Strings(names)
	lines := make([]string, 0, len(names))
	for _, name := range names {
		lines = append(lines, fmt.Sprintf("%s %d", name, r.counts[name]))
	}
	return lines
}
