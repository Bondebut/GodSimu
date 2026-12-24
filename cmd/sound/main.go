// Command sound makes every sound and piece of music in the game out of nothing but
// arithmetic, so that they belong to the game and come out the same every time.
//
//	go run ./cmd/sound -out viewer/sound
//
// It needs ffmpeg to pack them.
package main

import (
	"bytes"
	"encoding/binary"
	"flag"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
)

func main() {
	out := flag.String("out", "viewer/sound", "the folder to write to")
	only := flag.String("only", "", "make just this one")
	flag.Parse()
	if err := run(*out, *only); err != nil {
		fmt.Fprintln(os.Stderr, "sound:", err)
		os.Exit(1)
	}
}

func run(out, only string) error {
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	var names []string
	for name := range sounds {
		if only == "" || name == only {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	for _, name := range names {
		c := sounds[name](rand.New(rand.NewPCG(7, uint64(len(name)))))
		if err := pack(c, filepath.Join(out, name+".ogg")); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		fmt.Printf("%-10s %5.1f s\n", name, float64(len(c.l))/rate)
	}
	return nil
}

// pack writes a clip as Ogg Vorbis.
func pack(c *clip, path string) error {
	pcm := make([]byte, 0, len(c.l)*4)
	for i := range c.l {
		for _, v := range [2]float64{c.l[i], c.r[i]} {
			pcm = binary.LittleEndian.AppendUint16(pcm, uint16(int16(math.Round(v*32767))))
		}
	}
	cmd := exec.Command("ffmpeg", "-loglevel", "error", "-y", "-f", "s16le", "-ar", fmt.Sprint(rate), "-ac", "2", "-i", "-",
		"-c:a", "libvorbis", "-q:a", "2", "-map_metadata", "-1", "-fflags", "+bitexact", "-flags:a", "+bitexact", path)
	cmd.Stdin, cmd.Stderr = bytes.NewReader(pcm), os.Stderr
	return cmd.Run()
}
