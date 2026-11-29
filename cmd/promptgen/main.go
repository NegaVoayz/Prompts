package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"promptgen/internal/build"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stderr)
		return 2
	}
	if args[0] != "build" {
		fmt.Fprintf(stderr, "unknown command: %s\n\n", args[0])
		printUsage(stderr)
		return 2
	}
	options, err := parseBuildFlags(args[1:], stderr)
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	results, err := build.Run(options)
	if err != nil {
		fmt.Fprintf(stderr, "build failed: %v\n", err)
		return 1
	}
	printResults(stdout, results)
	return 0
}

func parseBuildFlags(
	args []string,
	stderr io.Writer,
) (build.Options, error) {
	flags := flag.NewFlagSet("promptgen build", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		printBuildUsage(stderr)
	}
	var options build.Options
	flags.StringVar(&options.RulesDir, "rules-dir", "rules", "rule source")
	flags.StringVar(&options.BuildDir, "build-dir", "build", "output root")
	flags.StringVar(
		&options.HarnessSpec,
		"harness",
		"all",
		"comma-separated harness IDs or all",
	)
	flags.StringVar(
		&options.Include,
		"include",
		"all",
		"all, none, or comma-separated conditional IDs",
	)
	flags.IntVar(
		&options.InlineLimit,
		"inline-limit",
		0,
		"root prompt byte budget; 0 uses the harness default",
	)
	if err := flags.Parse(args); err != nil {
		return build.Options{}, err
	}
	if flags.NArg() != 0 {
		return build.Options{}, fmt.Errorf(
			"unexpected arguments: %v",
			flags.Args(),
		)
	}
	if options.InlineLimit < 0 {
		return build.Options{}, errors.New(
			"inline-limit must be greater than or equal to zero",
		)
	}
	return options, nil
}

func printResults(writer io.Writer, results []build.Result) {
	for _, result := range results {
		fmt.Fprintf(
			writer,
			"built %s (%s): %d rules, %d bytes -> %s\n",
			result.Harness,
			result.Mode,
			result.RuleCount,
			result.Bytes,
			result.RootPath,
		)
	}
}

func printUsage(writer io.Writer) {
	fmt.Fprintln(writer, "Usage: promptgen build [options]")
}

func printBuildUsage(writer io.Writer) {
	fmt.Fprintln(writer, "Usage: promptgen build [options]")
	fmt.Fprintln(writer)
	fmt.Fprintln(writer, "Options:")
	fmt.Fprintln(writer, "  --rules-dir PATH")
	fmt.Fprintln(writer, "  --build-dir PATH")
	fmt.Fprintln(writer, "  --harness IDS")
	fmt.Fprintln(writer, "  --include all|none|IDS")
	fmt.Fprintln(writer, "  --inline-limit BYTES")
}
