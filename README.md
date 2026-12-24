# prompt-router

prompt-router is a small prompt router written in Go. Prompts arrive on
stdin, a rules file maps prefixes to handler names, and the router prints
the handler it picked for each prompt.

The project uses only the standard library and is meant to be read end to
end while you learn how a small CLI fits together.

## Try it

```sh
go build -o prouter .
printf 'code: reverse a string\nsum: this article\nchat: hello\n' | ./prouter serve --rules routes.ini --stats
```

Handlers are printed on stdout, one name per line:

```
code-handler
summary-handler
chat-handler
```

With --stats the router also prints a count per handler to stderr when
stdin closes:

```
chat-handler 1
code-handler 1
summary-handler 1
```

Add --verbose to see why each prompt matched.

## How routing works

1. The rules file is read once at startup and sorted by priority.
2. Ties go to the longer prefix, so code: beats co.
3. Each prompt is checked with a plain strings.HasPrefix call.
4. Prompts that match nothing go to the default handler.
5. Blank lines in the input are skipped.

Prefixes are case sensitive and there is no regex support. Prefix matching
is easy to test, which matters more here than flexibility.

## Options

| Flag | Default | Meaning |
| --- | --- | --- |
| --rules | routes.ini | Path to the rules file |
| --verbose | false | Log each decision to stderr |
| --stats | false | Print handler counts on exit |

prouter check --rules routes.ini parses the table, prints a one line
summary, and exits non-zero if the file is invalid.

If a prompt lands on the fallback handler unexpectedly, run the same input
with --verbose. The log line shows the route name that matched, which is
usually enough to spot a prefix that is too short.

## Rules file format

The file is INI style. A section starts a route and needs a prefix and a
handler. Priority is optional and defaults to zero.

```ini
default = fallback

[code]
prefix = code:
handler = code-handler
priority = 20
```

Unknown keys are an error, which catches typos such as prefx = code:.

## Project layout

- main.go - flag parsing plus the serve and check subcommands
- rules.go - rules parser and prefix matching
- router.go - decisions and per handler counters
- router_test.go - parser, matching and end to end tests
- routes.ini - sample table used above

## Development and tests

```sh
go vet ./...
go test ./...
```

## Limitations

One prompt per line, so multi line prompts are out of scope. Counts live
in memory and reset on every run.

Source: https://github.com/ralmashdetalstat/prompt-router
