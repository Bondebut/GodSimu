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

	"github.com/Bondebut/GodSimu/internal/divine"
	"github.com/Bondebut/GodSimu/internal/race"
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
	people := fs.String("race", "human", "who settles a new world: human, elf or dwarf")
	policy := fs.String("policy", "", "hold the council to one policy: balanced, food or industry; auto lets it choose again")
	element := fs.String("element", "", "the god of a new world: nature, water, fire or earth")
	care := fs.Bool("care", false, "let the god answer prayers by itself")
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
		var id race.ID
		if id, err = race.Parse(*people); err == nil {
			w, err = world.New(*seed, id, world.Avatar{Element: *element})
		}
	}
	if err != nil {
		return err
	}
	if *policy != "" {
		if err := w.Settlement.Council.Hold(*policy, w.Day()); err != nil {
			return err
		}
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
	fmt.Fprintf(out, "%s, seed %d, %s\n", w.Settlement.Name, w.Seed, w.Settlement.Traits().Key)
	fmt.Fprintln(out, "year  people  families  born  died  starved   in  out  houses  food(days)  wood  tools  forest%  crafts%  faithful%  power  policy    notes")
	for range *years {
		before, year := w.Settlement.People, w.Year()
		var notes string
		for range world.MonthsPerYear {
			for range world.DaysPerMonth {
				if *care {
					divine.Care(w)
				}
				if err := engine.Run(ctx, w, world.TicksPerDay); err != nil {
					return err
				}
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
				case "BUILDING_DONE":
					notes += " +" + world.BuildingKind(e.Payload["building"]).String()
				case "BUILDING_LOST":
					notes += " -" + world.BuildingKind(e.Payload["building"]).String()
				case "MIRACLE":
					notes += " *" + world.Power(e.Payload["power"]).String()
				case "SCHISM":
					notes += " schism:" + world.Tenet(e.Payload["to"]).String()
				case "STRIFE":
					notes += " strife"
				case "CIVILIZATION_EVOLVED":
					notes += " => " + w.Settlement.Traits().Paths[e.Payload["to"]-1].Key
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
		var workers, crafts int64
		for i := range p.Persons {
			switch p.Persons[i].Job {
			case world.NoJob:
				continue
			case world.Farmer, world.Forager:
			default:
				crafts++
			}
			workers++
		}
		fmt.Fprintf(out, "%4d  %6d  %8d  %4d  %4d  %7d  %3d  %3d  %6d  %10d  %4d  %5d  %7d  %7d  %9d  %5d  %-8s %s\n",
			year, p.Total(), len(p.Households), p.Births-before.Births, p.Deaths-before.Deaths, p.Starved-before.Starved,
			p.Immigrants-before.Immigrants, p.Emigrants-before.Emigrants, s.Houses,
			s.Stock[world.Food]/max(s.DailyNeed(), 1), s.Stock[world.Wood]/world.One, s.Stock[world.Tools]/world.One,
			w.ForestCover(), crafts*100/max(workers, 1),
			p.Believers()*100/max(p.Total(), 1), w.God.Power/world.One, s.Council.Policy, notes)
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
