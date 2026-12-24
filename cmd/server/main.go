// Command server keeps an EON world running on this computer for the viewer to
// play. It only listens to programs on the same computer.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strconv"

	"github.com/Bondebut/GodSimu/internal/live"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, "server:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("server", flag.ContinueOnError)
	port := fs.Int("port", 7777, "port on this computer")
	path := fs.String("world", "eon-world.json", "the saved world to continue or create")
	if err := fs.Parse(args); err != nil {
		return err
	}
	// Taking the port first keeps two servers from writing the same world.
	in, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(*port)))
	if err != nil {
		return err
	}
	defer in.Close()
	w, err := live.Open(*path)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	go func() {
		if err := w.Serve(ctx, in); err != nil {
			cancel(err)
		}
	}()
	fmt.Printf("EON is running on %s, saving to %s. Open the viewer to play, press Ctrl+C to stop.\n", in.Addr(), *path)
	err = w.Run(ctx)
	if cause := context.Cause(ctx); err == nil && !errors.Is(cause, context.Canceled) {
		err = cause
	}
	return err
}
