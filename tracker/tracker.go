// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Consortium GARR

// Package tracker implements algorithm su2-highpass/1 of the SOP Fiber Sensing
// Data Specification v0.1: it turns L0 Jones-matrix samples into L1 rows
// (quality code, PDL and high-pass rotation vector on the Poincaré sphere).
//
// A Tracker keeps one state per stream (source, channel, subcarrier). It is not safe
// for concurrent use: feed it from one goroutine, in arrival order.
package tracker

import (
	"fmt"
	"math"
	"math/cmplx"
)

const (
	SpecVersion = "0.1"
	AlgorithmID = "su2-highpass/1"

	epsilon  = 1e-12 // spec §5: singularity and zero-axis threshold
	alphaMax = 0.99  // spec §5.5: reset when the filter gain exceeds this
)

// Quality codes (spec §4.2).
const (
	QCOK                int8 = 0
	QCFilterReset       int8 = 1
	QCOutOfOrder        int8 = 2
	QCSingular          int8 = 3
	QCIncomplete        int8 = 4
	QCTimestampFallback int8 = 5
)

// StreamKey identifies one stream.
type StreamKey struct {
	Source     string
	Channel    string
	Subcarrier int32
}

// Sample is one L0 row.
type Sample struct {
	TimestampNs int64
	Fallback    bool
	Key         StreamKey
	// J holds J_xx, J_xy, J_yx, J_yy (row-major, forward channel matrix).
	J [4]complex128
	// Complete is false when any element was missing or non-finite (L0 null).
	Complete bool
}

// Result is one L1 row (without the join keys, which equal the input's).
type Result struct {
	QC int8
	// PDLdB is NaN when not defined (qc 3 and 4).
	PDLdB float64
	// Omega is the rotation vector (s1, s2, s3) in rad; valid only when QC == QCOK.
	Omega [3]float64
}

type su2 [4]complex128

type streamState struct {
	ref    su2
	lastNs int64
}

// Tracker runs su2-highpass/1 over any number of streams.
type Tracker struct {
	cutoffHz float64
	streams  map[StreamKey]*streamState
}

// New returns a Tracker with high-pass corner frequency cutoffHz (> 0).
func New(cutoffHz float64) (*Tracker, error) {
	if !(cutoffHz > 0) || math.IsInf(cutoffHz, 0) {
		return nil, fmt.Errorf("cutoff frequency must be finite and > 0, got %v", cutoffHz)
	}
	return &Tracker{cutoffHz: cutoffHz, streams: make(map[StreamKey]*streamState)}, nil
}

// CutoffHz returns the configured corner frequency.
func (t *Tracker) CutoffHz() float64 { return t.cutoffHz }

// ResetGapNs is the gap after which a stream resets (spec §5.5). A stream silent
// for longer can be forgotten without changing any output.
func (t *Tracker) ResetGapNs() int64 {
	return int64(math.Ceil(-math.Log(1-alphaMax) / (2 * math.Pi * t.cutoffHz) * 1e9))
}

// Forget drops the state of streams whose last accepted sample is older than
// nowNs minus the reset gap. Outputs are unchanged; memory is bounded.
func (t *Tracker) Forget(nowNs int64) {
	limit := nowNs - t.ResetGapNs()
	for k, s := range t.streams {
		if s.lastNs < limit {
			delete(t.streams, k)
		}
	}
}

// Streams returns the number of streams with state.
func (t *Tracker) Streams() int { return len(t.streams) }

// Process feeds one sample and returns its L1 result.
func (t *Tracker) Process(s Sample) Result {
	res := Result{PDLdB: math.NaN()}

	// §5.1
	if !s.Complete {
		res.QC = QCIncomplete
		return res
	}
	m00, m11, m01, tau, delta := gram(s.J)
	if math.IsNaN(delta) || math.IsInf(delta, 0) || delta <= epsilon*tau*tau/4 {
		res.QC = QCSingular
		return res
	}
	res.PDLdB = pdlFromGram(m00, m11, m01, tau, delta)

	// §5.2
	u, ok := polarSU2(s.J, m00, m11, m01, tau, delta)
	if !ok {
		res.QC = QCSingular
		res.PDLdB = math.NaN()
		return res
	}

	// §5.3
	if s.Fallback {
		res.QC = QCTimestampFallback
		return res
	}

	// §5.4, §5.5
	st, exists := t.streams[s.Key]
	alpha := 1.0
	if exists {
		dtNs := s.TimestampNs - st.lastNs
		if dtNs <= 0 {
			res.QC = QCOutOfOrder
			return res
		}
		alpha = -math.Expm1(-2 * math.Pi * t.cutoffHz * float64(dtNs) * 1e-9)
	}
	if !exists || alpha > alphaMax {
		t.streams[s.Key] = &streamState{ref: u, lastNs: s.TimestampNs}
		res.QC = QCFilterReset
		return res
	}

	// §5.6
	if realTraceABH(u, st.ref) < 0 {
		u = su2{-u[0], -u[1], -u[2], -u[3]}
	}
	res.Omega = RotationVector(mulABH(u, st.ref))
	res.QC = QCOK

	// §5.7
	beta := 1 - alpha
	a := complex(beta, 0)*st.ref[0] + complex(alpha, 0)*u[0]
	b := complex(beta, 0)*st.ref[1] + complex(alpha, 0)*u[1]
	n := math.Sqrt(real(a)*real(a) + imag(a)*imag(a) + real(b)*real(b) + imag(b)*imag(b))
	a /= complex(n, 0)
	b /= complex(n, 0)
	st.ref = su2{a, b, -cmplx.Conj(b), cmplx.Conj(a)}
	st.lastNs = s.TimestampNs
	return res
}

// gram returns the elements of M = J^H J, its trace and determinant.
func gram(j [4]complex128) (m00, m11 float64, m01 complex128, tau, delta float64) {
	m00 = sq(j[0]) + sq(j[2])
	m11 = sq(j[1]) + sq(j[3])
	m01 = cmplx.Conj(j[0])*j[1] + cmplx.Conj(j[2])*j[3]
	tau = m00 + m11
	delta = m00*m11 - sq(m01)
	return
}

func pdlFromGram(m00, m11 float64, m01 complex128, tau, delta float64) float64 {
	lmax := 0.5 * (tau + math.Sqrt((m00-m11)*(m00-m11)+4*sq(m01)))
	lmin := delta / lmax
	return 10 * math.Log10(lmax/lmin)
}

// PDL returns the polarization-dependent loss of J in dB, or NaN if J is singular.
func PDL(j [4]complex128) float64 {
	m00, m11, m01, tau, delta := gram(j)
	if !(delta > epsilon*tau*tau/4) {
		return math.NaN()
	}
	return pdlFromGram(m00, m11, m01, tau, delta)
}

// polarSU2 returns the unitary polar factor of J, scaled into SU(2) (§5.2).
func polarSU2(j [4]complex128, m00, m11 float64, m01 complex128, tau, delta float64) (su2, bool) {
	s := math.Sqrt(delta)
	inv := 1 / (s * math.Sqrt(tau+2*s))
	r00 := complex((m11+s)*inv, 0)
	r11 := complex((m00+s)*inv, 0)
	r01 := -m01 * complex(inv, 0)
	r10 := cmplx.Conj(r01)
	u := su2{
		j[0]*r00 + j[1]*r10, j[0]*r01 + j[1]*r11,
		j[2]*r00 + j[3]*r10, j[2]*r01 + j[3]*r11,
	}
	sd := cmplx.Sqrt(u[0]*u[3] - u[1]*u[2])
	if a := cmplx.Abs(sd); !(a > epsilon) || math.IsInf(a, 0) {
		return su2{}, false
	}
	return su2{u[0] / sd, u[1] / sd, u[2] / sd, u[3] / sd}, true
}

// RotationVector returns Omega = theta*n of an SU(2) matrix D (row-major) in the
// Stokes frame of spec §2.2 (§5.6 steps 2-4).
func RotationVector(d [4]complex128) [3]float64 {
	ux := -imag(d[1] + d[2])
	uy := -real(d[1] - d[2])
	uz := -imag(d[0] - d[3])
	r1, r2, r3 := -uz, -ux, uy
	norm := math.Sqrt(r1*r1 + r2*r2 + r3*r3)
	if !(norm > epsilon) {
		return [3]float64{}
	}
	theta := 2 * math.Atan2(norm, real(d[0]+d[3]))
	k := theta / norm
	return [3]float64{k * r1, k * r2, k * r3}
}

// mulABH returns A·B^H.
func mulABH(a, b su2) su2 {
	return su2{
		a[0]*cmplx.Conj(b[0]) + a[1]*cmplx.Conj(b[1]),
		a[0]*cmplx.Conj(b[2]) + a[1]*cmplx.Conj(b[3]),
		a[2]*cmplx.Conj(b[0]) + a[3]*cmplx.Conj(b[1]),
		a[2]*cmplx.Conj(b[2]) + a[3]*cmplx.Conj(b[3]),
	}
}

// realTraceABH returns Re Tr(A·B^H).
func realTraceABH(a, b su2) float64 {
	var t float64
	for i := range a {
		t += real(a[i])*real(b[i]) + imag(a[i])*imag(b[i])
	}
	return t
}

func sq(z complex128) float64 { return real(z)*real(z) + imag(z)*imag(z) }
