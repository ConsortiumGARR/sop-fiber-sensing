// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Consortium GARR

package tracker

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"
)

type vectorRow map[string]any

type vector struct {
	Name     string      `json:"name"`
	CutoffHz float64     `json:"cutoff_hz"`
	Input    []vectorRow `json:"input"`
	Expected []vectorRow `json:"expected"`
}

var jonesCols = [8]string{
	"jones_xx_re", "jones_xx_im", "jones_xy_re", "jones_xy_im",
	"jones_yx_re", "jones_yx_im", "jones_yy_re", "jones_yy_im",
}

func sampleFromRow(r vectorRow) Sample {
	s := Sample{
		TimestampNs: toInt(r["timestamp_ns"]),
		Fallback:    r["timestamp_fallback"].(bool),
		Key: StreamKey{
			Source:     r["source"].(string),
			Channel:    r["channel"].(string),
			Subcarrier: int32(toInt(r["subcarrier"])),
		},
		Complete: true,
	}
	var v [8]float64
	for i, c := range jonesCols {
		n, ok := r[c].(json.Number)
		if !ok {
			s.Complete = false
			continue
		}
		v[i], _ = n.Float64()
	}
	for i := 0; i < 4; i++ {
		s.J[i] = complex(v[2*i], v[2*i+1])
	}
	return s
}

func optFloat(r vectorRow, k string) (float64, bool) {
	n, ok := r[k].(json.Number)
	if !ok {
		return 0, false
	}
	f, _ := n.Float64()
	return f, true
}

func toInt(v any) int64 {
	i, err := v.(json.Number).Int64()
	if err != nil {
		panic(err)
	}
	return i
}

func TestConformanceVectors(t *testing.T) {
	files, err := filepath.Glob("../testvectors/*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no test vectors found: %v", err)
	}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var v vector
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber()
		if err := dec.Decode(&v); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		t.Run(v.Name, func(t *testing.T) {
			tr, err := New(v.CutoffHz)
			if err != nil {
				t.Fatal(err)
			}
			for i, in := range v.Input {
				got := tr.Process(sampleFromRow(in))
				exp := v.Expected[i]
				wantQC, _ := exp["qc"].(json.Number).Int64()
				if int64(got.QC) != wantQC {
					t.Fatalf("row %d: qc = %d, want %d", i, got.QC, wantQC)
				}
				if want, ok := optFloat(exp, "pdl_db"); ok {
					if math.IsNaN(got.PDLdB) || math.Abs(got.PDLdB-want) > 1e-4 {
						t.Fatalf("row %d: pdl = %v, want %v", i, got.PDLdB, want)
					}
				} else if !math.IsNaN(got.PDLdB) {
					t.Fatalf("row %d: pdl = %v, want null", i, got.PDLdB)
				}
				for k, c := range []string{"omega_s1_rad", "omega_s2_rad", "omega_s3_rad"} {
					want, ok := optFloat(exp, c)
					if ok != (got.QC == QCOK) {
						t.Fatalf("row %d: %s presence mismatch", i, c)
					}
					if ok && math.Abs(got.Omega[k]-want) > 1e-5 {
						t.Fatalf("row %d: %s = %v, want %v", i, c, got.Omega[k], want)
					}
				}
			}
		})
	}
}
