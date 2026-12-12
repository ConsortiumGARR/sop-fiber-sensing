// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Consortium GARR

package soptracker

import (
	"encoding/json"
	"math"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/influxdata/telegraf"
	"github.com/influxdata/telegraf/metric"
)

// gnmiMetric builds a metric shaped like inputs.gnmi output for the YANG model.
func gnmiMetric(source, channel string, subcarrier int, tsNs int64, j [8]float64) telegraf.Metric {
	f := map[string]any{}
	names := []string{"xx_re", "xx_im", "xy_re", "xy_im", "yx_re", "yx_im", "yy_re", "yy_im"}
	for i, n := range names {
		f["sample/jones_matrix/"+n] = j[i]
	}
	return metric.New("sop", map[string]string{
		"source": source, "name": channel, "subcarrier": strconv.Itoa(subcarrier),
		"timestamp": strconv.FormatInt(tsNs, 10), "path": "/components/component/optical-channel/state/sop-samples",
	}, f, time.Unix(0, tsNs+700_000_000))
}

func newProc(t *testing.T) *SOPTracker {
	p := &SOPTracker{CutoffHz: 0.01}
	if err := p.Init(); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestOutputsAndLive(t *testing.T) {
	p := newProc(t)
	id := [8]float64{1, 0, 0, 0, 0, 0, 1, 0}
	rot := [8]float64{math.Cos(0.1), -math.Sin(0.1), 0, 0, 0, 0, math.Cos(0.1), math.Sin(0.1)} // diag(e^-i0.1, e^i0.1)
	var out []telegraf.Metric
	for subcarrier := 0; subcarrier < 2; subcarrier++ {
		out = append(out, p.Apply(gnmiMetric("dev", "ch", subcarrier, 1e18, id))...)
	}
	for subcarrier := 0; subcarrier < 2; subcarrier++ {
		out = append(out, p.Apply(gnmiMetric("dev", "ch", subcarrier, 1e18+5e6, rot))...)
	}
	counts := map[string]int{}
	var live telegraf.Metric
	for _, m := range out {
		counts[m.Name()]++
		if m.Name() == MeasurementLive {
			live = m
		}
		if m.Name() == MeasurementL0 && m.Time().UnixNano()%int64(5e6) != 0 {
			t.Fatalf("L0 time is not the sample time: %v", m.Time())
		}
	}
	if counts[MeasurementL0] != 4 || counts[MeasurementL1] != 4 || counts[MeasurementLive] != 1 {
		t.Fatalf("unexpected outputs: %v", counts)
	}
	// diag(e^{-i a}, e^{i a}) rotates Stokes vectors by 2a about s1 (spec §5.6): Omega = (-0.2... sign per convention)
	th, _ := live.GetField("theta_rad")
	if math.Abs(th.(float64)-0.2) > 1e-12 {
		t.Fatalf("theta = %v, want 0.2", th)
	}
	if live.Time().UnixNano() != 1e18+5e6 {
		t.Fatalf("live time %v", live.Time())
	}
}

func TestFallbackAndPassThrough(t *testing.T) {
	p := newProc(t)
	m := gnmiMetric("dev", "ch", 0, 1e18, [8]float64{1, 0, 0, 0, 0, 0, 1, 0})
	m.RemoveTag("timestamp")
	out := p.Apply(m, metric.New("sop", map[string]string{"name": "ch"}, map[string]any{"subcarriers": int64(4)}, time.Now()))
	for _, o := range out {
		if o.Name() == MeasurementL1 {
			if qc, _ := o.GetField("qc"); qc.(int64) != 5 {
				t.Fatalf("qc = %v, want 5", qc)
			}
		}
		if o.Name() == "sop" {
			t.Fatalf("non-Jones metric passed through by default")
		}
	}
}

// The processor gives the conformance results when fed the vectors as metrics.
func TestConformanceThroughProcessor(t *testing.T) {
	raw, err := os.ReadFile("../../testvectors/random_walk_fc_0.01.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		CutoffHz float64          `json:"cutoff_hz"`
		Input    []map[string]any `json:"input"`
		Expected []map[string]any `json:"expected"`
	}
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatal(err)
	}
	p := &SOPTracker{CutoffHz: v.CutoffHz, Emit: []string{"l1"}}
	if err := p.Init(); err != nil {
		t.Fatal(err)
	}
	cols := []string{"jones_xx_re", "jones_xx_im", "jones_xy_re", "jones_xy_im", "jones_yx_re", "jones_yx_im", "jones_yy_re", "jones_yy_im"}
	for i, r := range v.Input {
		var j [8]float64
		for k, c := range cols {
			j[k] = r[c].(float64)
		}
		out := p.Apply(gnmiMetric(r["source"].(string), r["channel"].(string), int(r["subcarrier"].(float64)), int64(r["timestamp_ns"].(float64)), j))
		e := v.Expected[i]
		qc, _ := out[0].GetField("qc")
		if float64(qc.(int64)) != e["qc"].(float64) {
			t.Fatalf("row %d: qc %v want %v", i, qc, e["qc"])
		}
		for _, c := range []string{"omega_s1_rad", "omega_s2_rad", "omega_s3_rad"} {
			if e[c] == nil {
				continue
			}
			g, _ := out[0].GetField(c)
			if math.Abs(g.(float64)-e[c].(float64)) > 1e-5 {
				t.Fatalf("row %d %s: %v want %v", i, c, g, e[c])
			}
		}
	}
}
