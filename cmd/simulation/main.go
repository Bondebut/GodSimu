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
	"strings"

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
	people := fs.String("race", "human", "who settles a new world: "+strings.Join(race.Keys(), ", "))
	policy := fs.String("policy", "", "hold the council to one policy: balanced, food, industry, trade or learning; auto lets it choose again")
	element := fs.String("element", "", "the god of a new world: nature, water, fire or earth")
	others := fs.Int("others", -1, fmt.Sprintf("share the world with this many gods the world plays itself, 0 to %d; -1 gives the one god a small world alone", world.MaxStewards))
	continents := fs.Int("continents", 1, fmt.Sprintf("the size of a shared world, 1 to %d", world.MaxContinents))
	care := fs.Bool("care", false, "let the first god answer prayers by itself")
	steward := fs.Bool("steward", false, "have the world play the first god too")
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

	var g *world.Globe
	if *load != "" {
		g, err = world.Load(*load)
	} else {
		g, err = create(*seed, *people, world.Avatar{Element: *element}, *others, *continents)
	}
	if err != nil {
		return err
	}
	if len(g.Gods) == 0 {
		return errors.New("this world has no gods yet")
	}
	// The table follows the first god's first town.
	god := g.Gods[0]
	god.Steward = god.Steward || *steward
	w := g.Regions[god.Seat]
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
		rec = simulation.NewRecorder(g, god)
	}

	engine := simulation.New()
	fmt.Fprintf(out, "%s, seed %d, %s\n", w.Settlement.Name, g.Seed, w.Settlement.Traits().Key)
	fmt.Fprintln(out, "year  people  families  born  died  starved   in  out  houses  food(days)  wood  tools  forest%  crafts%  faithful%  power  policy    notes")
	for range *years {
		before, year := w.Settlement.People, w.Year()
		var notes string
		for range world.MonthsPerYear {
			for range world.DaysPerMonth {
				if *care {
					for _, town := range g.Realm(god.ID) {
						divine.Care(g, town)
					}
				}
				if err := engine.Run(ctx, g, world.TicksPerDay); err != nil {
					return err
				}
			}
			drained := g.DrainEvents()
			for _, e := range drained {
				if log != nil {
					if err := log.Encode(e); err != nil {
						return err
					}
				}
				if e.Region != w.Index {
					if e.Region < 0 {
						notes += " " + strings.ToLower(e.Type)
					}
					continue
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
				case "DISCOVERY":
					notes += " !" + world.Art(e.Payload["art"]).String()
				case "ERA_BEGAN":
					notes += " era:" + world.Era(e.Payload["era"]).String()
				case "GOVERNMENT_CHANGED":
					notes += " rule:" + world.Bloc(e.Payload["to"]).String()
				case "RIOT", "STRIKE", "BOYCOTT", "DENOUNCED", "PLOT", "STORM", "QUAKE", "WILDFIRE", "PLAGUE", "BITTER_WINTER", "WELLSPRING", "REFUGEES",
					"FLOOD", "BLIGHT", "PROPHECY", "VEIN_FOUND", "RUINS_FOUND", "UPRISING", "LAND_CHANGED_HANDS",
					"WOLVES", "HERDS_TEEMING", "HERDS_GONE", "PASTURE_BARE", "TOWN_FELL",
					"ARMY_LEFT", "ARMY_HOME", "ARMY_LOST", "SIEGE_BEGAN", "SIEGE_LIFTED", "BATTLE", "TOWN_TAKEN", "TOWN_FREED":
					notes += " " + strings.ToLower(e.Type)
				case "TIER_CHANGED":
					notes += " " + world.Tier(e.Payload["to"]).String()
				case "FIGURE_ROSE":
					notes += " " + world.Calling(e.Payload["calling"]).String() + ":" + e.Name
				case "FIGURE_DIED":
					notes += " +" + e.Name
				}
			}
			if rec != nil {
				rec.Frame(g, drained)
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
			p.Believers()*100/max(p.Total(), 1), god.Power/world.One, s.Council.Policy, notes)
	}

	if len(g.Regions) > 1 {
		summary(out, g)
	}
	if *save != "" {
		if err := g.Save(*save); err != nil {
			return err
		}
	}
	if rec != nil {
		return rec.Write(*replay)
	}
	return nil
}

// create makes a small world for one god, or a larger one to share.
func create(seed uint64, people string, god world.Avatar, others, continents int) (*world.Globe, error) {
	id, err := race.Parse(people)
	if err != nil {
		return nil, err
	}
	if others < 0 {
		return world.New(seed, id, god)
	}
	g, err := world.NewWorld(seed, continents)
	if err != nil {
		return nil, err
	}
	if _, err := g.Enter(god, id); err != nil {
		return nil, err
	}
	for range others {
		if _, err := g.Host(); err != nil {
			return nil, err
		}
	}
	return g, nil
}

// summary shows where every town and god stands at the end.
func summary(out io.Writer, g *world.Globe) {
	fmt.Fprintln(out, "\nregion  climate    town          race        ruler     holder    government  era         arts  people  food(days)  born  starved   in  out  influence/control")
	for _, w := range g.Regions {
		s := &w.Settlement
		if s.Name == "" {
			continue
		}
		p := &s.People
		var flocks []string
		for _, f := range w.Grace.Flocks {
			flocks = append(flocks, fmt.Sprintf("%s %d%%/%d%%", w.Patron(f.God).Avatar.Name, f.Influence/10, f.Control/10))
		}
		fmt.Fprintf(out, "%6d  %-9s  %-12s  %-10s  %-8s  %-8s  %-10s  %-10s  %4d  %6d  %10d  %4d  %7d  %3d  %3d  %s\n",
			w.Index, w.Zone, s.Name, s.Traits().Key, w.God.Avatar.Name, w.Patron(w.Grace.Holder).Avatar.Name, s.Politics.Rule, s.Lore.Era, s.Lore.Count(), p.Total(),
			s.Stock[world.Food]/max(s.DailyNeed(), 1), p.Births, p.Starved, p.Immigrants, p.Emigrants, strings.Join(flocks, ", "))
	}
	for _, t := range g.Ties {
		fmt.Fprintf(out, "%s and %s: %s, trust %d\n", g.God(t.A).Avatar.Name, g.God(t.B).Avatar.Name, t.Stance, t.Trust)
	}
	for _, c := range g.Contracts {
		fmt.Fprintf(out, "%s serves %s\n", g.God(c.Vassal).Avatar.Name, g.God(c.Suzerain).Avatar.Name)
	}
}
