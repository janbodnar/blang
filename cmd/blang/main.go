package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strconv"
	"strings"

	"blang/b"
)

const usage = "usage: blang {tokens|ast|dis|run} [--profile=thompson|johnson] [run options] file.b\n" +
	"run options: --max-steps=N --max-memory=N --max-depth=N --max-output=N"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	status := run(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
	stop()
	os.Exit(status)
}

func run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	config, err := parseArgs(args)
	if err != nil {
		fmt.Fprintln(stderr, err)
		fmt.Fprintln(stderr, usage)
		return 2
	}
	data, err := os.ReadFile(config.filename)
	if err != nil {
		fmt.Fprintln(stderr, &b.Diagnostic{Phase: b.PhaseHost, Code: b.CodeIO, Message: err.Error()})
		return 1
	}
	source := b.Source{Filename: config.filename, Text: string(data)}
	switch config.command {
	case "dis", "run":
		config.options.Context = ctx
		program, err := b.Compile(source, config.profile, config.options)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		for _, warning := range program.Warnings() {
			fmt.Fprintln(stderr, &warning)
		}
		if config.command == "dis" {
			err = program.Disassemble(stdout)
		} else {
			_, err = b.Run(program, stdin, stdout, config.options)
		}
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	case "ast":
		program, err := b.Parse(ctx, source, config.profile)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		encoder := json.NewEncoder(stdout)
		encoder.SetIndent("", "  ")
		encoder.SetEscapeHTML(false)
		if err := encoder.Encode(program); err != nil {
			fmt.Fprintln(stderr, &b.Diagnostic{Phase: b.PhaseHost, Code: b.CodeIO, Message: err.Error()})
			return 1
		}
		return 0
	}
	tokens, err := b.Lex(ctx, source, config.profile)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	for _, token := range tokens {
		if err := printToken(stdout, token); err != nil {
			fmt.Fprintln(stderr, &b.Diagnostic{Phase: b.PhaseHost, Code: b.CodeIO, Message: err.Error()})
			return 1
		}
	}
	return 0
}

type commandConfig struct {
	command  string
	profile  b.Profile
	options  b.Options
	filename string
}

func parseArgs(args []string) (commandConfig, error) {
	if len(args) == 0 {
		return commandConfig{}, usageError("expected a command")
	}
	switch args[0] {
	case "tokens", "ast", "dis", "run":
	default:
		return commandConfig{}, usageError("unknown command " + args[0])
	}
	config := commandConfig{command: args[0], profile: b.DefaultProfile}
	args = args[1:]
	limits := map[string]*int64{
		"--max-steps":  &config.options.MaxSteps,
		"--max-memory": &config.options.MaxMemory,
		"--max-depth":  &config.options.MaxDepth,
		"--max-output": &config.options.MaxOutput,
	}
	seen := make(map[string]bool)
	for len(args) > 0 && strings.HasPrefix(args[0], "--") {
		flag, value, inline := strings.Cut(args[0], "=")
		args = args[1:]
		limit := limits[flag]
		if flag != "--profile" && (config.command != "run" || limit == nil) {
			return commandConfig{}, usageError("unknown option " + flag)
		}
		if seen[flag] {
			return commandConfig{}, usageError("duplicate option " + flag)
		}
		seen[flag] = true
		if !inline {
			if len(args) == 0 || strings.HasPrefix(args[0], "--") {
				return commandConfig{}, usageError("missing value for " + flag)
			}
			value, args = args[0], args[1:]
		}
		if flag == "--profile" {
			profile, err := b.ParseProfile(value)
			if err != nil {
				return commandConfig{}, err
			}
			config.profile = profile
			continue
		}
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err != nil || parsed <= 0 {
			return commandConfig{}, usageError(flag + " requires a positive integer")
		}
		*limit = parsed
	}
	if len(args) != 1 || args[0] == "" || strings.HasPrefix(args[0], "-") {
		return commandConfig{}, usageError("expected one source file after the options")
	}
	if _, err := b.ResolveOptions(config.profile, config.options); err != nil {
		return commandConfig{}, err
	}
	config.filename = args[0]
	return config, nil
}

func usageError(message string) *b.Diagnostic {
	return &b.Diagnostic{Phase: b.PhaseHost, Code: b.CodeUsage, Message: message}
}

func printToken(output io.Writer, token b.Token) error {
	var value string
	switch token.Kind {
	case b.TokenInteger, b.TokenCharacter:
		value = fmt.Sprintf(" %d", token.Word)
	case b.TokenString:
		value = fmt.Sprintf(" %q", token.Characters)
	}
	_, err := fmt.Fprintf(output, "%d:%d\t%s\t%q%s\n",
		token.Position.Line, token.Position.Column, token.Kind, token.Text, value)
	return err
}
