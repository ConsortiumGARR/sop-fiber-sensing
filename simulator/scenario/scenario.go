// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Consortium GARR

// Package scenario turns a YAML scenario into batches of simulated L0 samples.
package scenario

import (
	"fmt"
	"hash/fnv"
	"os"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/ConsortiumGARR/sop-fiber-sensing/simulator/fiber"
)

// Scenario is the simulator configuration file.
type Scenario struct {
	Seed            int64        `yaml:"seed"`
	SampleRateHz    float64      `yaml:"sample_rate_hz"`
	UpdateIntervalS float64      `yaml:"update_interval_s"`
	Sources         []Source     `yaml:"sources"`
	Fiber           fiber.Config `yaml:"fiber"`
}

// Source is one simulated device.
type Source struct {
	ID       string    `yaml:"id"`
	Channels []Channel `yaml:"channels"`
}

// Channel is one optical channel of a source; it has its own fiber link.
type Channel struct {
	Name        string        `yaml:"name"`
	Subcarriers int           `yaml:"subcarriers"`
	Fiber       *fiber.Config `yaml:"fiber"` // overrides the scenario fiber
}

// Load reads and validates a scenario file.
func Load(path string) (*Scenario, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var s Scenario
	if err := yaml.Unmarshal(raw, &s); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if s.SampleRateHz <= 0 {
		s.SampleRateHz = 200
	}
	if s.UpdateIntervalS <= 0 {
		s.UpdateIntervalS = 0.5
	}
	if len(s.Sources) == 0 {
		return nil, fmt.Errorf("%s: no sources", path)
	}
	for _, src := range s.Sources {
		if src.ID == "" || len(src.Channels) == 0 {
			return nil, fmt.Errorf("%s: every source needs an id and channels", path)
		}
		for _, ch := range src.Channels {
			if ch.Name == "" || ch.Subcarriers < 1 {
				return nil, fmt.Errorf("%s: source %s: every channel needs a name and subcarriers >= 1", path, src.ID)
			}
		}
	}
	return &s, nil
}

// Sample is one simulated L0 row.
type Sample struct {
	TimestampNs int64
	Subcarrier  int
	J           fiber.M
}

// Batch holds the samples of one channel over one update interval.
type Batch struct {
	Source      string
	Channel     string
	Subcarriers int
	Samples     []Sample
}

type stream struct {
	source, channel string
	subcarriers     int
	link            *fiber.Link
}

// Generator produces batches on a regular sample grid starting at a given time.
type Generator struct {
	sc      *Scenario
	startNs int64
	stepNs  int64
	next    int64 // index of the next sample on the grid
	streams []*stream
}

// NewGenerator starts the sample grid at start.
func NewGenerator(sc *Scenario, start time.Time) (*Generator, error) {
	g := &Generator{sc: sc, startNs: start.UnixNano(), stepNs: int64(1e9 / sc.SampleRateHz)}
	for _, src := range sc.Sources {
		for _, ch := range src.Channels {
			cfg := sc.Fiber
			if ch.Fiber != nil {
				cfg = *ch.Fiber
			}
			h := fnv.New64a()
			fmt.Fprintf(h, "%s/%s", src.ID, ch.Name)
			link, err := fiber.NewLink(cfg, ch.Subcarriers, sc.Seed^int64(h.Sum64()))
			if err != nil {
				return nil, fmt.Errorf("%s/%s: %w", src.ID, ch.Name, err)
			}
			g.streams = append(g.streams, &stream{source: src.ID, channel: ch.Name, subcarriers: ch.Subcarriers, link: link})
		}
	}
	return g, nil
}

// StepNs is the sample period in nanoseconds.
func (g *Generator) StepNs() int64 { return g.stepNs }

// Until returns one batch per channel with every grid sample earlier than t.
func (g *Generator) Until(tNs int64) []Batch {
	end := (tNs - g.startNs + g.stepNs - 1) / g.stepNs
	out := make([]Batch, len(g.streams))
	for i, s := range g.streams {
		out[i] = Batch{Source: s.source, Channel: s.channel, Subcarriers: s.subcarriers}
	}
	for k := g.next; k < end; k++ {
		ts := g.startNs + k*g.stepNs
		t := float64(k*g.stepNs) / 1e9
		for i, s := range g.streams {
			for subcarrier, j := range s.link.Sample(t) {
				out[i].Samples = append(out[i].Samples, Sample{TimestampNs: ts, Subcarrier: subcarrier, J: j})
			}
		}
	}
	if end > g.next {
		g.next = end
	}
	return out
}
