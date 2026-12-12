// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Consortium GARR

// Package fiber simulates the forward Jones matrix of a fiber link seen by a
// coherent receiver: a chain of randomly oriented birefringent sections whose
// orientation drifts slowly (temperature), localized perturbations at a chosen
// point (tap, vibration, bend, twist), receiver PDL, a random common phase and
// additive estimation noise.
package fiber

import (
	"fmt"
	"math"
	"math/cmplx"
	"math/rand"
)

// M is a 2x2 complex matrix, row-major.
type M [4]complex128

var identity = M{1, 0, 0, 1}

func mul(a, b M) M {
	return M{
		a[0]*b[0] + a[1]*b[2], a[0]*b[1] + a[1]*b[3],
		a[2]*b[0] + a[3]*b[2], a[2]*b[1] + a[3]*b[3],
	}
}

// rotPauli returns exp(-i angle/2 (nx sx + ny sy + nz sz)) for a unit Pauli axis.
func rotPauli(nx, ny, nz, angle float64) M {
	c, s := math.Cos(angle/2), math.Sin(angle/2)
	return M{
		complex(c, -s*nz), complex(-s*ny, -s*nx),
		complex(s*ny, -s*nx), complex(c, s*nz),
	}
}

func randomUnitAxis(r *rand.Rand) (float64, float64, float64) {
	for {
		x, y, z := r.NormFloat64(), r.NormFloat64(), r.NormFloat64()
		if n := math.Sqrt(x*x + y*y + z*z); n > 1e-9 {
			return x / n, y / n, z / n
		}
	}
}

func randomSU2(r *rand.Rand) M {
	x, y, z := randomUnitAxis(r)
	return rotPauli(x, y, z, math.Acos(1-2*r.Float64())*2)
}

// Config describes one simulated link.
type Config struct {
	Sections             int            `yaml:"sections"`               // number of birefringent sections
	DGDps                float64        `yaml:"dgd_ps"`                 // mean differential group delay of the link, ps
	SubcarrierSpacingGHz float64        `yaml:"subcarrier_spacing_ghz"` // frequency spacing of the subcarriers
	DriftRadPerSqrtS     float64        `yaml:"drift_rad_per_sqrt_s"`   // thermal random walk of each section
	RxPDLdB              float64        `yaml:"rx_pdl_db"`              // receiver polarization-dependent loss
	NoiseSigma           float64        `yaml:"noise_sigma"`            // std. dev. of the estimation noise per real component
	PhaseNoiseRad        float64        `yaml:"phase_noise_rad"`        // std. dev. of the random common phase step per sample
	Perturbations        []Perturbation `yaml:"perturbations"`
}

// Perturbation is a localized stress applied at a fraction of the link length.
type Perturbation struct {
	Type         string  `yaml:"type"`          // tap | vibration | bend | twist
	AtS          float64 `yaml:"at_s"`          // start (tap: center) time, s from simulation start
	PeriodS      float64 `yaml:"period_s"`      // repeat every period_s seconds (0: once)
	Position     float64 `yaml:"position"`      // 0 = transmitter, 1 = receiver
	AmplitudeRad float64 `yaml:"amplitude_rad"` // peak retardance
	DurationS    float64 `yaml:"duration_s"`    // vibration, bend, twist
	WidthS       float64 `yaml:"width_s"`       // tap: Gaussian width
	FrequencyHz  float64 `yaml:"frequency_hz"`  // vibration
	AngleDeg     float64 `yaml:"angle_deg"`     // direction of the transverse stress in the fiber cross-section
}

// Defaults fills zero fields with generic values.
func (c *Config) Defaults() {
	if c.Sections <= 0 {
		c.Sections = 60
	}
	if c.DGDps == 0 {
		c.DGDps = 2
	}
	if c.SubcarrierSpacingGHz == 0 {
		c.SubcarrierSpacingGHz = 15
	}
	if c.DriftRadPerSqrtS == 0 {
		c.DriftRadPerSqrtS = 0.002
	}
	if c.NoiseSigma == 0 {
		c.NoiseSigma = 0.005
	}
}

// Validate reports configuration errors.
func (c *Config) Validate() error {
	for i, p := range c.Perturbations {
		switch p.Type {
		case "tap":
			if p.WidthS <= 0 {
				return fmt.Errorf("perturbation %d: tap needs width_s > 0", i)
			}
		case "vibration":
			if p.DurationS <= 0 || p.FrequencyHz <= 0 {
				return fmt.Errorf("perturbation %d: vibration needs duration_s and frequency_hz > 0", i)
			}
		case "bend", "twist":
			if p.DurationS <= 0 {
				return fmt.Errorf("perturbation %d: %s needs duration_s > 0", i, p.Type)
			}
		default:
			return fmt.Errorf("perturbation %d: unknown type %q", i, p.Type)
		}
		if p.Position < 0 || p.Position > 1 {
			return fmt.Errorf("perturbation %d: position must be in [0, 1]", i)
		}
	}
	return nil
}

type section struct {
	orient M       // drifting orientation, SU(2)
	phase  float64 // retardance at the center frequency
	tau    float64 // DGD of the section, s
}

// Link is one simulated fiber with its subcarriers.
type Link struct {
	cfg         Config
	subcarriers int
	rng         *rand.Rand
	sections    []section
	rxPDL       M
	phase       float64
	lastT       float64
}

// NewLink builds a link with the given number of subcarriers and random seed.
func NewLink(cfg Config, subcarriers int, seed int64) (*Link, error) {
	cfg.Defaults()
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if subcarriers < 1 {
		return nil, fmt.Errorf("subcarriers must be >= 1")
	}
	r := rand.New(rand.NewSource(seed))
	l := &Link{cfg: cfg, subcarriers: subcarriers, rng: r}
	tauSec := cfg.DGDps * 1e-12 / math.Sqrt(float64(cfg.Sections))
	for i := 0; i < cfg.Sections; i++ {
		sign := 1.0
		if r.Intn(2) == 0 {
			sign = -1
		}
		l.sections = append(l.sections, section{orient: randomSU2(r), phase: 2 * math.Pi * r.Float64(), tau: sign * tauSec})
	}
	g := math.Pow(10, -cfg.RxPDLdB/20)
	v := randomSU2(r)
	l.rxPDL = mul(mul(v, M{1, 0, 0, complex(g, 0)}), M{cmplx.Conj(v[0]), cmplx.Conj(v[2]), cmplx.Conj(v[1]), cmplx.Conj(v[3])})
	return l, nil
}

// retardance returns the retardance and Pauli axis of the perturbations active at
// time t at section index k (several perturbations at the same section compose).
func (l *Link) perturbationAt(k int, t float64) M {
	out := identity
	n := len(l.sections)
	for _, p := range l.cfg.Perturbations {
		if int(math.Round(p.Position*float64(n-1))) != k {
			continue
		}
		tt := t - p.AtS
		if p.PeriodS > 0 {
			tt = math.Mod(tt, p.PeriodS)
			if tt < -p.PeriodS/2 {
				tt += p.PeriodS
			}
		}
		var phi float64
		switch p.Type {
		case "tap":
			phi = p.AmplitudeRad * math.Exp(-tt*tt/(2*p.WidthS*p.WidthS))
		case "vibration", "bend", "twist":
			if tt < 0 || tt > p.DurationS {
				continue
			}
			env := math.Sin(math.Pi * tt / p.DurationS) // smooth on/off
			if p.Type == "vibration" {
				phi = p.AmplitudeRad * env * math.Sin(2*math.Pi*p.FrequencyHz*tt)
			} else {
				phi = p.AmplitudeRad * env * env
			}
		}
		if phi == 0 {
			continue
		}
		var m M
		if p.Type == "twist" {
			m = rotPauli(0, 1, 0, phi) // circular birefringence
		} else {
			a := 2 * p.AngleDeg * math.Pi / 180 // linear birefringence at angle psi -> axis 2psi
			m = rotPauli(math.Sin(a), 0, math.Cos(a), phi)
		}
		out = mul(m, out)
	}
	return out
}

// Sample advances the link to time t (s, non-decreasing) and returns the noisy
// forward Jones matrix of every subcarrier.
func (l *Link) Sample(t float64) []M {
	dt := t - l.lastT
	if dt < 0 {
		dt = 0
	}
	l.lastT = t
	if s := l.cfg.DriftRadPerSqrtS * math.Sqrt(dt); s > 0 {
		for i := range l.sections {
			x, y, z := randomUnitAxis(l.rng)
			l.sections[i].orient = mul(rotPauli(x, y, z, s*l.rng.NormFloat64()), l.sections[i].orient)
		}
	}
	l.phase += l.cfg.PhaseNoiseRad * l.rng.NormFloat64()

	out := make([]M, l.subcarriers)
	for subcarrier := 0; subcarrier < l.subcarriers; subcarrier++ {
		df := (float64(subcarrier) - float64(l.subcarriers-1)/2) * l.cfg.SubcarrierSpacingGHz * 1e9
		j := identity
		for k, s := range l.sections {
			phi := s.phase + 2*math.Pi*df*s.tau
			w := M{cmplx.Exp(complex(0, -phi/2)), 0, 0, cmplx.Exp(complex(0, phi/2))}
			j = mul(mul(s.orient, w), j)
			j = mul(l.perturbationAt(k, t), j)
		}
		j = mul(l.rxPDL, j)
		ph := cmplx.Exp(complex(0, l.phase))
		for i := range j {
			j[i] = j[i]*ph + complex(l.cfg.NoiseSigma*l.rng.NormFloat64(), l.cfg.NoiseSigma*l.rng.NormFloat64())
		}
		out[subcarrier] = j
	}
	return out
}
