package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "prouter:", err)
		os.Exit(1)
	}
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		return errors.New("expected a subcommand: serve or check")
	}
	switch args[0] {
	case "serve":
		return runServe(args[1:], stdin, stdout, stderr)
	case "check":
		return runCheck(args[1:], stdout, stderr)
	case "-h", "--help", "help":
		fmt.Fprint(stdout, usage)
		return nil
	default:
		return fmt.Errorf("unknown subcommand %q", args[0])
	}
}

const usage = `prouter routes prompts to named handlers.

Usage:
  prouter serve --rules routes.ini [--verbose] [--stats]
  prouter check --rules routes.ini

Prompts are read from stdin, one per line. The chosen handler is written
to stdout, one name per line.
`

func runServe(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.SetOutput(stderr)
	rulesPath := fs.String("rules", "routes.ini", "path to the rules file")
	verbose := fs.Bool("verbose", false, "log every routing decision to stderr")
	stats := fs.Bool("stats", false, "print handler counts when stdin closes")
	if err := fs.Parse(args); err != nil {
		return err
	}
	set, err := loadRules(*rulesPath)
	if err != nil {
		return err
	}
	router := NewRouter(set)
	scanner := bufio.NewScanner(stdin)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		prompt := strings.TrimSpace(scanner.Text())
		if prompt == "" {
			continue
		}
		decision := router.Route(prompt)
		if *verbose {
			fmt.Fprintf(stderr, "route=%s handler=%s matched=%t prompt=%q\n", decision.Route, decision.Handler, decision.Matched, prompt)
		}
		fmt.Fprintln(stdout, decision.Handler)
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	if *stats {
		for _, line := range router.Stats() {
			fmt.Fprintln(stderr, line)
		}
	}
	return nil
}

func runCheck(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	rulesPath := fs.String("rules", "routes.ini", "path to the rules file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	set, err := loadRules(*rulesPath)
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "%d routes, default handler %s\n", len(set.Routes), set.Default)
	return nil
}

func loadRules(path string) (*RuleSet, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return ParseRules(f)
}
