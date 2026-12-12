// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Consortium GARR

// Package soptracker is a Telegraf processor that turns Jones-matrix metrics
// collected by inputs.gnmi into L0, L1 and live metrics of the SOP Fiber Sensing
// Data Specification, using algorithm su2-highpass/1.
package soptracker

import (
	_ "embed"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/influxdata/telegraf"
	"github.com/influxdata/telegraf/metric"
	"github.com/influxdata/telegraf/plugins/processors"

	"github.com/ConsortiumGARR/sop-fiber-sensing/tracker"
)

//go:embed sample.conf
var sampleConfig string

// Implementation identifies this processor in L1 provenance.
var Implementation = "sop-fiber-sensing telegraf processor dev"

// Field and measurement names of the outputs (spec §3, §4).
const (
	MeasurementL0   = "sop_l0"
	MeasurementL1   = "sop_l1"
	MeasurementLive = "sop_live"
)

var jonesOut = [8]string{
	"jones_xx_re", "jones_xx_im", "jones_xy_re", "jones_xy_im",
	"jones_yx_re", "jones_yx_im", "jones_yy_re", "jones_yy_im",
}

// SOPTracker is the processor configuration and state.
type SOPTracker struct {
	CutoffHz float64  `toml:"cutoff_hz"`
	Emit     []string `toml:"emit"`

	// Input mapping (defaults match the sop-fiber-sensing YANG model).
	Measurements  []string `toml:"measurements"`
	SourceTag     string   `toml:"source_tag"`
	ChannelTag    string   `toml:"channel_tag"`
	SubcarrierTag string   `toml:"subcarrier_tag"`
	TimestampTag  string   `toml:"timestamp_tag"`
	// JonesFields: suffixes of the 8 input fields, in the order
	// xx_re, xx_im, xy_re, xy_im, yx_re, yx_im, yy_re, yy_im.
	JonesFields []string `toml:"jones_fields"`
	// PassThrough keeps input metrics that are not Jones samples.
	PassThrough bool `toml:"pass_through"`

	Log telegraf.Logger `toml:"-"`

	tr            *tracker.Tracker
	emitL0        bool
	emitL1        bool
	emitLive      bool
	measSet       map[string]bool
	live          map[string]*liveAcc
	maxSubcarrier map[string]int
	lastForget    int64
}

type liveAcc struct {
	source, channel string
	ts              int64
	sum             [3]float64
	seen, valid     int
}

func (*SOPTracker) SampleConfig() string { return sampleConfig }

// Init validates the configuration.
func (p *SOPTracker) Init() error {
	var err error
	if p.tr, err = tracker.New(p.CutoffHz); err != nil {
		return fmt.Errorf("cutoff_hz: %w", err)
	}
	if len(p.Emit) == 0 {
		p.Emit = []string{"l0", "l1", "live"}
	}
	for _, e := range p.Emit {
		switch strings.ToLower(e) {
		case "l0":
			p.emitL0 = true
		case "l1":
			p.emitL1 = true
		case "live":
			p.emitLive = true
		default:
			return fmt.Errorf("emit: unknown level %q (want l0, l1, live)", e)
		}
	}
	if len(p.Measurements) == 0 {
		p.Measurements = []string{"sop"}
	}
	p.measSet = make(map[string]bool)
	for _, m := range p.Measurements {
		p.measSet[m] = true
	}
	def := func(s *string, v string) {
		if *s == "" {
			*s = v
		}
	}
	def(&p.SourceTag, "source")
	def(&p.ChannelTag, "name")
	def(&p.SubcarrierTag, "subcarrier")
	def(&p.TimestampTag, "timestamp")
	if len(p.JonesFields) == 0 {
		p.JonesFields = []string{
			"jones_matrix/xx_re", "jones_matrix/xx_im", "jones_matrix/xy_re", "jones_matrix/xy_im",
			"jones_matrix/yx_re", "jones_matrix/yx_im", "jones_matrix/yy_re", "jones_matrix/yy_im",
		}
	}
	if len(p.JonesFields) != 8 {
		return fmt.Errorf("jones_fields must list 8 field names, got %d", len(p.JonesFields))
	}
	p.live = make(map[string]*liveAcc)
	p.maxSubcarrier = make(map[string]int)
	return nil
}

// Apply processes metrics in order. Jones samples are replaced by L0/L1 metrics;
// live metrics are emitted once every subcarrier of an instant has arrived.
func (p *SOPTracker) Apply(in ...telegraf.Metric) []telegraf.Metric {
	out := make([]telegraf.Metric, 0, 2*len(in))
	for _, m := range in {
		s, vals, present, ok := p.sample(m)
		if !ok {
			if p.PassThrough {
				out = append(out, m)
			} else {
				m.Drop()
			}
			continue
		}
		res := p.tr.Process(s)
		tags := map[string]string{"source": s.Key.Source, "channel": s.Key.Channel, "subcarrier": strconv.Itoa(int(s.Key.Subcarrier))}
		t := time.Unix(0, s.TimestampNs)
		if p.emitL0 {
			f := make(map[string]any, 9)
			for i, name := range jonesOut {
				if present&(1<<i) != 0 {
					f[name] = vals[i]
				}
			}
			f["timestamp_fallback"] = s.Fallback
			out = append(out, metric.New(MeasurementL0, tags, f, t))
		}
		if p.emitL1 {
			f := map[string]any{"qc": int64(res.QC)}
			if !math.IsNaN(res.PDLdB) {
				f["pdl_db"] = res.PDLdB
			}
			if res.QC == tracker.QCOK {
				f["omega_s1_rad"] = res.Omega[0]
				f["omega_s2_rad"] = res.Omega[1]
				f["omega_s3_rad"] = res.Omega[2]
			}
			out = append(out, metric.New(MeasurementL1, tags, f, t))
		}
		if p.emitLive {
			out = p.addLive(out, s, res)
		}
		m.Drop()
		if s.TimestampNs-p.lastForget > 60e9 {
			p.tr.Forget(s.TimestampNs)
			p.lastForget = s.TimestampNs
		}
	}
	return out
}

func (p *SOPTracker) sample(m telegraf.Metric) (tracker.Sample, [8]float64, int, bool) {
	var s tracker.Sample
	if !p.measSet[m.Name()] {
		return s, [8]float64{}, 0, false
	}
	var v [8]float64
	found := 0
	for _, f := range m.FieldList() {
		for i, suffix := range p.JonesFields {
			if f.Key == suffix || strings.HasSuffix(f.Key, "/"+suffix) {
				if x, ok := toFloat(f.Value); ok {
					v[i] = x
					found |= 1 << i
				}
			}
		}
	}
	if found == 0 {
		return s, v, 0, false // not a Jones sample (e.g. the "subcarriers" leaf)
	}
	s.Complete = found == 0xff
	for i := 0; i < 4; i++ {
		s.J[i] = complex(v[2*i], v[2*i+1])
	}
	s.Key.Source, _ = m.GetTag(p.SourceTag)
	s.Key.Channel, _ = m.GetTag(p.ChannelTag)
	if l, ok := m.GetTag(p.SubcarrierTag); ok {
		n, err := strconv.ParseInt(l, 10, 32)
		if err == nil {
			s.Key.Subcarrier = int32(n)
		}
	}
	s.TimestampNs = m.Time().UnixNano()
	s.Fallback = true
	if ts, ok := m.GetTag(p.TimestampTag); ok {
		if n, err := strconv.ParseInt(ts, 10, 64); err == nil && n > 0 {
			s.TimestampNs, s.Fallback = n, false
		}
	} else if f, ok := m.GetField(p.TimestampTag); ok {
		if x, ok := toFloat(f); ok && x > 0 {
			s.TimestampNs, s.Fallback = int64(x), false
		}
	}
	return s, v, found, true
}

// addLive accumulates the subcarrier mean of Omega for one (source, channel, instant).
func (p *SOPTracker) addLive(out []telegraf.Metric, s tracker.Sample, res tracker.Result) []telegraf.Metric {
	key := s.Key.Source + "\x00" + s.Key.Channel
	if int(s.Key.Subcarrier) > p.maxSubcarrier[key] {
		p.maxSubcarrier[key] = int(s.Key.Subcarrier)
	}
	acc := p.live[key]
	if acc != nil && acc.ts != s.TimestampNs {
		out = p.flushLive(out, key)
		acc = nil
	}
	if acc == nil {
		acc = &liveAcc{source: s.Key.Source, channel: s.Key.Channel, ts: s.TimestampNs}
		p.live[key] = acc
	}
	acc.seen++
	if res.QC == tracker.QCOK {
		for i := range acc.sum {
			acc.sum[i] += res.Omega[i]
		}
		acc.valid++
	}
	if acc.seen > p.maxSubcarrier[key] {
		out = p.flushLive(out, key)
	}
	return out
}

func (p *SOPTracker) flushLive(out []telegraf.Metric, key string) []telegraf.Metric {
	acc := p.live[key]
	delete(p.live, key)
	if acc == nil || acc.valid == 0 {
		return out
	}
	n := float64(acc.valid)
	o := [3]float64{acc.sum[0] / n, acc.sum[1] / n, acc.sum[2] / n}
	return append(out, metric.New(MeasurementLive,
		map[string]string{"source": acc.source, "channel": acc.channel},
		map[string]any{
			"omega_s1_rad": o[0], "omega_s2_rad": o[1], "omega_s3_rad": o[2],
			"theta_rad":   math.Sqrt(o[0]*o[0] + o[1]*o[1] + o[2]*o[2]),
			"subcarriers": int64(acc.valid),
		},
		time.Unix(0, acc.ts)))
}

func toFloat(v any) (float64, bool) {
	var f float64
	switch x := v.(type) {
	case float64:
		f = x
	case float32:
		f = float64(x)
	case int64:
		f = float64(x)
	case uint64:
		f = float64(x)
	case string:
		var err error
		if f, err = strconv.ParseFloat(x, 64); err != nil {
			return 0, false
		}
	default:
		return 0, false
	}
	return f, !math.IsNaN(f) && !math.IsInf(f, 0)
}

func init() {
	processors.Add("sop_tracker", func() telegraf.Processor { return &SOPTracker{} })
}
