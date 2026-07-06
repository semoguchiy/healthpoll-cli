package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "healthpoll:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("healthpoll", flag.ContinueOnError)
	interval := fs.Duration("interval", 5*time.Second, "delay between polling rounds")
	once := fs.Bool("once", false, "run a single round and exit")
	quiet := fs.Bool("quiet", false, "suppress the table, use the exit code only")
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "usage: healthpoll [flags] endpoints.ini")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("expected exactly one config path")
	}
	if *interval <= 0 {
		return fmt.Errorf("interval must be positive")
	}
	endpoints, err := LoadConfig(fs.Arg(0))
	if err != nil {
		return err
	}
	if len(endpoints) == 0 {
		return fmt.Errorf("config %s has no endpoints", fs.Arg(0))
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	poller := NewPoller()
	for {
		results := poller.ProbeAll(ctx, endpoints)
		if !*quiet {
			fmt.Print(FormatTable(results))
		}
		if *once {
			if AnyFailed(results) {
				return fmt.Errorf("one or more endpoints failed")
			}
			return nil
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(*interval):
		}
	}
}
