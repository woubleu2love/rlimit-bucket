package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

type config struct {
	rate  int
	burst int
	json  bool
}

func parseConfig(args []string, errOut io.Writer) (config, error) {
	fs := flag.NewFlagSet("rlimit", flag.ContinueOnError)
	fs.SetOutput(errOut)
	rate := fs.Int("rate", 0, "tokens added per second")
	burst := fs.Int("burst", 0, "maximum tokens per key")
	jsonOut := fs.Bool("json", false, "emit per-key JSON counters")
	if err := fs.Parse(args); err != nil {
		return config{}, err
	}
	if *rate <= 0 {
		return config{}, fmt.Errorf("--rate must be positive")
	}
	if *burst <= 0 {
		return config{}, fmt.Errorf("--burst must be positive")
	}
	return config{rate: *rate, burst: *burst, json: *jsonOut}, nil
}

func run(args []string, in io.Reader, out, errOut io.Writer) error {
	cfg, err := parseConfig(args, errOut)
	if err != nil {
		return err
	}
	lim := NewLimiter(cfg.rate, cfg.burst)
	scanner := bufio.NewScanner(in)
	for scanner.Scan() {
		key := strings.TrimSpace(scanner.Text())
		if key == "" {
			continue
		}
		lim.Allow(key)
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	snap := lim.Snapshot()
	if cfg.json {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		return enc.Encode(snap)
	}
	_, err = fmt.Fprintf(out, "allowed=%d rejected=%d keys=%d\n", snap.Allowed, snap.Rejected, len(snap.Keys))
	return err
}

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "rlimit:", err)
		os.Exit(1)
	}
}
