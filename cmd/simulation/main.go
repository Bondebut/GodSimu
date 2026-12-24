// Command simulation runs an EON world in the terminal.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"

	"github.com/Bondebut/GodSimu/internal/simulation"
	"github.com/Bondebut/GodSimu/internal/world"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdout); err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, "simulation:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, out io.Writer) (err error) {
	fs := flag.NewFlagSet("simulation", flag.ContinueOnError)
	seed := fs.Uint64("seed", 1, "world seed")
	years := fs.Int64("years", 50, "world years to run")
	load := fs.String("load", "", "continue from this save instead of a new world")
	save := fs.String("save", "", "write the final world here")
	events := fs.String("events", "", "write every event here, one JSON object per line")
	replay := fs.String("replay", "", "write a monthly recording for the viewer here")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *years < 0 {
		return errors.New("-years must not be negative")
	}

	var w *world.State
	if *load != "" {
		w, err = world.Load(*load)
	} else {
		w, err = world.New(*seed)
	}
	if err != nil {
		return err
	}

	var log *json.Encoder
	if *events != "" {
		f, err := os.Create(*events)
		if err != nil {
			return err
		}
		buf := bufio.NewWriter(f)
		defer func() { err = errors.Join(err, buf.Flush(), f.Close()) }()
		log = json.NewEncoder(buf)
	}
	var rec *simulation.Recorder
	if *replay != "" {
		rec = simulation.NewRecorder(w)
	}

	engine := simulation.New()
	fmt.Fprintf(out, "%s, seed %d\n", w.Settlement.Name, w.Seed)
	fmt.Fprintln(out, "year  people  born  died  starved  in  out  houses  food(days)  wood  forest%  notes")
	for range *years {
		before, year := w.Settlement.People, w.Year()
		var notes string
		for range world.MonthsPerYear {
			if err := engine.Run(ctx, w, world.DaysPerMonth*world.TicksPerDay); err != nil {
				return err
			}
			drained := w.DrainEvents()
			for _, e := range drained {
				if log != nil {
					if err := log.Encode(e); err != nil {
						return err
					}
				}
				switch e.Type {
				case "DROUGHT_STARTED":
					notes += " drought"
				case "FOOD_SHORTAGE":
					notes += " hunger"
				case "TIER_CHANGED":
					notes += " " + world.Tier(e.Payload["to"]).String()
				}
			}
			if rec != nil {
				rec.Frame(w, drained)
			}
		}
		s := &w.Settlement
		p := &s.People
		fmt.Fprintf(out, "%4d  %6d  %4d  %4d  %7d  %2d  %3d  %6d  %10d  %4d  %7d %s\n",
			year, p.Total(), p.Births-before.Births, p.Deaths-before.Deaths, p.Starved-before.Starved,
			p.Immigrants-before.Immigrants, p.Emigrants-before.Emigrants, s.Houses,
			s.Food/max(s.DailyNeed(), 1), s.Wood/world.One, simulation.ForestCover(w), notes)
	}

	if *save != "" {
		if err := w.Save(*save); err != nil {
			return err
		}
	}
	if rec != nil {
		return rec.Write(*replay)
	}
	return nil
}
