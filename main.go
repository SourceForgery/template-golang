// Package main provides the template CLI.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/SourceForgery/template-golang/internal/logging"
	"github.com/alecthomas/kong"
)

type cli struct {
	Quiet     int      `short:"q" type:"counter" help:"Reduce log verbosity; repeatable."`
	Verbose   int      `short:"v" type:"counter" help:"Increase log verbosity; repeatable."`
	LogOutput string   `default:"stderr" help:"Log destination: stderr, stdout, or a file path."`
	LogFormat string   `default:"console" enum:"console,json" help:"Log format (console or json)."`
	LogColor  string   `default:"auto" enum:"auto,always,never" help:"Console color (auto, always, never). A nonempty NO_COLOR disables color."`
	Example   struct{} `cmd:"" help:"Demonstrate the configured log levels."`
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, os.Exit))
}

func run(args []string, stdout, stderr io.Writer, exit func(int)) int {
	var opts cli
	parser, err := kong.New(&opts, kong.Name("template-golang"), kong.Writers(stdout, stderr), kong.Exit(exit))
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 1
	}
	if _, err = parser.Parse(args); err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 2
	}
	opened, err := logging.New(logging.Config{
		Quiet: opts.Quiet, Verbose: opts.Verbose, Output: opts.LogOutput, Format: opts.LogFormat, Color: opts.LogColor,
		Stdout: stdout, Stderr: stderr,
	})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 1
	}
	opened.Logger.Trace().Msg("running example")
	opened.Logger.Debug().Msg("example started")
	opened.Logger.Info().Msg("example complete")
	if opened.Closer != nil {
		if err := opened.Closer.Close(); err != nil {
			_, _ = fmt.Fprintln(stderr, err)
			return 1
		}
	}
	return 0
}
