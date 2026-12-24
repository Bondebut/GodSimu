// Command server keeps an EON world running on this computer for the viewer to
// play. It only listens to programs on the same computer, unless it is started with
// -lan: then players on the same network can join with a code.
package main

import (
	"context"
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/Bondebut/GodSimu/internal/live"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM) // Windows sends the latter when the window is closed
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, "server:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("server", flag.ContinueOnError)
	port := fs.Int("port", 7777, "port on this computer")
	lan := fs.Bool("lan", false, "let other computers on this network join, with the code shown at the start")
	path := fs.String("world", "eon-world.json", "the saved world to continue or create")
	if err := fs.Parse(args); err != nil {
		return err
	}
	// Taking the port first keeps two servers from writing the same world.
	address, code := "127.0.0.1", ""
	if *lan {
		address, code = "", rand.Text()[:10]
	}
	in, err := net.Listen("tcp", net.JoinHostPort(address, strconv.Itoa(*port)))
	if err != nil {
		return err
	}
	defer in.Close()
	w, err := live.Open(*path, code)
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
	fmt.Printf("EON %s is running on port %d, saving to %s. Open the viewer to play, press Ctrl+C to stop.\n", live.Release, *port, *path)
	if *lan {
		fmt.Printf("Players on this network can join with the code %s at:\n", code)
		for _, ip := range addresses() {
			fmt.Println("  " + net.JoinHostPort(ip, strconv.Itoa(*port)))
		}
		fmt.Println("What passes between you is not encrypted, so only use this on a network you trust.")
	}
	err = w.Run(ctx)
	if cause := context.Cause(ctx); err == nil && !errors.Is(cause, context.Canceled) {
		err = cause
	}
	return err
}

// addresses lists where other computers may find this one.
func addresses() []string {
	var out []string
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return nil
	}
	for _, a := range addrs {
		if ip, ok := a.(*net.IPNet); ok && !ip.IP.IsLoopback() && ip.IP.To4() != nil {
			out = append(out, ip.IP.String())
		}
	}
	return out
}
