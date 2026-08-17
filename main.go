package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"cron-next/internal/cron"
	"cron-next/internal/describe"
	"cron-next/internal/schedule"
)

// reorderFlags moves flags (with their values) before positional arguments so
// flag.FlagSet.Parse still sees them in forms like "runs -n 5 SPEC".
func reorderFlags(args []string) []string {
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") && a != "-" && a != "--" {
			flags = append(flags, a)
			if !strings.Contains(a, "=") && i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				flags = append(flags, args[i+1])
				i++
			}
			continue
		}
		pos = append(pos, a)
	}
	return append(flags, pos...)
}

func fail(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func baseTime(from string) (time.Time, error) {
	if from == "" {
		return time.Now().UTC(), nil
	}
	t, err := time.Parse(time.RFC3339, from)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid -from time %q (want RFC3339)", from)
	}
	return t.UTC(), nil
}

func cmdNext(args []string) {
	fs := flag.NewFlagSet("next", flag.ExitOnError)
	from := fs.String("from", "", "base time, RFC3339 (default: now UTC)")
	fail(fs.Parse(args))
	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: cron-next next [-from TIME] SPEC")
		os.Exit(2)
	}
	t, err := baseTime(*from)
	fail(err)
	expr, err := cron.Parse(fs.Arg(0))
	fail(err)
	nxt, err := expr.Next(t)
	fail(err)
	fmt.Println(nxt.Format(time.RFC3339))
}

func cmdRuns(args []string) {
	fs := flag.NewFlagSet("runs", flag.ExitOnError)
	n := fs.Int("n", 5, "number of runs to print")
	from := fs.String("from", "", "base time, RFC3339 (default: now UTC)")
	fail(fs.Parse(args))
	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: cron-next runs [-n N] [-from TIME] SPEC")
		os.Exit(2)
	}
	t, err := baseTime(*from)
	fail(err)
	runs, err := schedule.Runs(fs.Arg(0), t, *n)
	fail(err)
	for _, r := range runs {
		fmt.Println(r.Format(time.RFC3339))
	}
}

func cmdDescribe(args []string) {
	fs := flag.NewFlagSet("describe", flag.ExitOnError)
	fail(fs.Parse(args))
	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: cron-next describe SPEC")
		os.Exit(2)
	}
	out, err := describe.Describe(fs.Arg(0))
	fail(err)
	fmt.Println(out)
}

func usage() {
	fmt.Fprintln(os.Stderr, `usage: cron-next <command> [flags] [args]

commands:
  next      SPEC           first run after base time
  runs      SPEC           print next N runs (-n, default 5)
  describe  SPEC           plain English summary

common flags:
  -from TIME               RFC3339 base time (default now UTC)`)
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	cmd := os.Args[1]
	args := reorderFlags(os.Args[2:])
	switch cmd {
	case "next":
		cmdNext(args)
	case "runs":
		cmdRuns(args)
	case "describe":
		cmdDescribe(args)
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", cmd)
		usage()
		os.Exit(2)
	}
}
