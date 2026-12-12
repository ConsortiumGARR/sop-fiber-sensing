// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Consortium GARR

package fiber

import (
	"math"
	"math/cmplx"
	"testing"
)

// rotationAngle returns the Poincaré rotation angle between two unitary matrices.
func rotationAngle(a, b M) float64 {
	// D = a b^H, normalized into SU(2); angle = 2 acos(|Re Tr D| / 2).
	d := M{
		a[0]*cmplx.Conj(b[0]) + a[1]*cmplx.Conj(b[1]), a[0]*cmplx.Conj(b[2]) + a[1]*cmplx.Conj(b[3]),
		a[2]*cmplx.Conj(b[0]) + a[3]*cmplx.Conj(b[1]), a[2]*cmplx.Conj(b[2]) + a[3]*cmplx.Conj(b[3]),
	}
	sd := cmplx.Sqrt(d[0]*d[3] - d[1]*d[2])
	tr := real((d[0] + d[3]) / sd)
	return 2 * math.Acos(math.Min(1, math.Abs(tr)/2))
}

// A single localized perturbation rotates the SOP by its retardance, wherever it is.
func TestTapAngleEqualsRetardance(t *testing.T) {
	for _, pos := range []float64{0, 0.3, 1} {
		cfg := Config{Sections: 30, DriftRadPerSqrtS: 1e-300, NoiseSigma: 1e-300, Perturbations: []Perturbation{
			{Type: "tap", AtS: 1, Position: pos, AmplitudeRad: 1.2, WidthS: 0.1, AngleDeg: 25},
		}}
		l, err := NewLink(cfg, 1, 3)
		if err != nil {
			t.Fatal(err)
		}
		ref := l.Sample(0)[0]
		peak := l.Sample(1)[0]
		if got := rotationAngle(peak, ref); math.Abs(got-1.2) > 1e-9 {
			t.Fatalf("position %v: angle %v, want 1.2", pos, got)
		}
	}
}

func TestValidate(t *testing.T) {
	bad := []Perturbation{{Type: "tap"}, {Type: "vibration", DurationS: 1}, {Type: "nope"}, {Type: "bend", DurationS: 1, Position: 2}}
	for _, p := range bad {
		c := Config{Perturbations: []Perturbation{p}}
		if c.Validate() == nil {
			t.Errorf("accepted %+v", p)
		}
	}
}
