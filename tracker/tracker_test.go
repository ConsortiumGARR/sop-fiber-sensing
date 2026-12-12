// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Consortium GARR

package tracker

import (
	"math"
	"testing"
)

func TestNewRejectsBadCutoff(t *testing.T) {
	for _, fc := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		if _, err := New(fc); err == nil {
			t.Errorf("New(%v) accepted", fc)
		}
	}
}

func TestResetGapAndForget(t *testing.T) {
	tr, _ := New(0.01)
	gap := float64(tr.ResetGapNs()) / 1e9
	if math.Abs(gap-math.Log(100)/(2*math.Pi*0.01)) > 1e-6 {
		t.Fatalf("reset gap %v s", gap)
	}
	id := [4]complex128{1, 0, 0, 1}
	tr.Process(Sample{TimestampNs: 1e9, Key: StreamKey{Source: "a"}, J: id, Complete: true})
	tr.Process(Sample{TimestampNs: 200e9, Key: StreamKey{Source: "b"}, J: id, Complete: true})
	tr.Forget(200e9)
	if tr.Streams() != 1 {
		t.Fatalf("streams after Forget: %d", tr.Streams())
	}
}

func BenchmarkProcess(b *testing.B) {
	tr, _ := New(0.01)
	j := [4]complex128{complex(0.6, 0.1), complex(0.2, -0.7), complex(-0.3, 0.7), complex(0.6, -0.2)}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		tr.Process(Sample{TimestampNs: int64(i+1) * 10_000_000, Key: StreamKey{Source: "a"}, J: j, Complete: true})
	}
}
