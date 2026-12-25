package live

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Bondebut/GodSimu/internal/divine"
	"github.com/Bondebut/GodSimu/internal/world"
)

const (
	// journalSize is where a journal starts over. The one before is kept.
	journalSize = 5 << 20
	// longestNote is the most letters of feedback taken at once.
	longestNote = 1000
)

// journal is a file with one JSON object per line. It stays on this computer.
type journal struct {
	path   string
	failed bool // complained about already
}

// beside names a journal after the world it belongs to.
func beside(world, kind string) *journal {
	return &journal{path: strings.TrimSuffix(world, filepath.Ext(world)) + "-" + kind + ".jsonl"}
}

func (j *journal) add(entry any) error {
	line, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	if info, err := os.Stat(j.path); err == nil && info.Size() > journalSize {
		if err := os.Rename(j.path, j.path+".old"); err != nil {
			return err
		}
	}
	f, err := os.OpenFile(j.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(append(line, '\n'))
	return errors.Join(err, f.Close())
}

// entry is one wish as the audit keeps it: who, when, what, and the answer.
// Secrets are left out.
type entry struct {
	At   time.Time      `json:"at"`
	From string         `json:"from"`
	God  int            `json:"god,omitempty"`
	Tick int64          `json:"tick"`
	Do   string         `json:"do"`
	With map[string]any `json:"with,omitempty"`
	Why  string         `json:"why,omitempty"` // refused
}

func (l *World) record(p *player, wish Wish, refusal error) {
	if wish.Do == "look" {
		return // changes nothing
	}
	e := entry{At: time.Now().UTC(), From: p.from, Do: clip(wish.Do, 20)}
	if p.god != nil {
		e.God = p.god.ID
	}
	if l.globe != nil {
		e.Tick = l.globe.Tick
	}
	if refusal != nil {
		e.Why = refusal.Error()
	}
	switch wish.Do {
	case "create":
		e.With = map[string]any{"seed": wish.Seed, "race": wish.Race, "others": wish.Others, "lands": wish.Lands}
	case "enter":
		e.With = map[string]any{"race": wish.Race}
	case "cast":
		e.With = map[string]any{"region": wish.Region, "power": wish.Power, "tile": wish.Tile}
	case "unlock":
		e.With = map[string]any{"power": wish.Power}
	case "offer":
		e.With = map[string]any{"faith": wish.Faith}
	case "counsel":
		e.With = map[string]any{"region": wish.Region, "policy": wish.Policy}
	case "back":
		e.With = map[string]any{"region": wish.Region, "bloc": wish.Bloc}
	case "levy":
		e.With = map[string]any{"region": wish.Region, "levy": wish.Levy}
	case "inspire":
		e.With = map[string]any{"region": wish.Region, "wonder": clip(wish.Wonder, 20)}
	case "decree":
		e.With = map[string]any{"region": wish.Region, "zealous": wish.Zealous}
	case "rouse":
		e.With = map[string]any{"region": wish.Region, "target": wish.Target}
	case "recall":
		e.With = map[string]any{"region": wish.Region}
	case "pace":
		e.With = map[string]any{"pace": wish.Pace}
	case "propose":
		e.With = map[string]any{"god": wish.God, "kind": wish.Kind, "terms": wish.Terms}
	case "answer":
		e.With = map[string]any{"offer": wish.Offer, "accept": wish.Accept}
	case "declare":
		e.With = map[string]any{"god": wish.God, "stance": wish.Stance}
	case "release":
		e.With = map[string]any{"god": wish.God, "rebel": wish.Rebel}
	}
	if err := l.audit.add(e); err != nil && !l.audit.failed {
		l.audit.failed = true
		log.Print("audit: ", err) // the game goes on without it
	}
}

// note is what a player had to say, with enough to find the moment again.
type note struct {
	At      time.Time      `json:"at"`
	Release string         `json:"release"`
	Seed    uint64         `json:"seed"`
	Tick    int64          `json:"tick"`
	God     int            `json:"god,omitempty"`
	Region  int            `json:"region"`
	Realm   world.Standing `json:"realm"`
	Text    string         `json:"text"`
}

// hear keeps a player's feedback for whoever runs the server.
func (l *World) hear(p *player, text string) error {
	text = strings.TrimSpace(text)
	if text == "" || utf8.RuneCountInString(text) > longestNote {
		return divine.Unknown
	}
	n := note{At: time.Now().UTC(), Release: Release, Region: p.region, Text: text}
	if l.globe != nil {
		n.Seed, n.Tick = l.globe.Seed, l.globe.Tick
	}
	if p.god != nil {
		n.God, n.Realm = p.god.ID, l.globe.Standing(p.god)
	}
	if err := l.notes.add(n); err != nil {
		log.Print("feedback: ", err)
		return errors.New("not_kept")
	}
	return nil
}

func clip(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}
