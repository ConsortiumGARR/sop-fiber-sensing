---
title: Conformance
---

# Conformance

An implementation of `su2-highpass/1` conforms if, for every vector in
[`testvectors/`](https://github.com/ConsortiumGARR/sop-fiber-sensing/tree/main/testvectors),
it gives the expected `qc` exactly and Ω and PDL within $10^{-5}$ rad and
$10^{-4}$ dB ([specification §8](../specification/v0.1.md#8-conformance)).

Each vector is a JSON file:

```json
{
  "name": "known_rotation_s3_1.0",
  "cutoff_hz": 0.01,
  "input":    [ { "timestamp_ns": ..., "timestamp_fallback": false, "source": "dev-a", "channel": "ch-1", "subcarrier": 0,
                  "jones_xx_re": ..., "jones_xx_im": ..., "...": "..." } ],
  "expected": [ { "timestamp_ns": ..., "qc": 1, "pdl_db": ..., "omega_s1_rad": null, "...": "..." } ]
}
```

Feed `input` to a fresh tracker in order and compare with `expected` row by row.

## How the vectors are made

[`testvectors/generate.py`](https://github.com/ConsortiumGARR/sop-fiber-sensing/blob/main/testvectors/generate.py)
computes the expected values with a formulation **independent** of the one in the
specification: the unitary factor from an SVD instead of the closed form, and the
rotation vector from the $3\times3$ rotation of Stokes vectors instead of Pauli
components. The "known rotation" vectors are also checked physically: the Stokes
vector of the received field must rotate by the requested angle, about the
requested axis, with the right-hand sense. The Go and Python implementations in
this repository both pass all vectors.

The vectors cover rotations about each axis and an oblique one, at small and
large angles; scaled and non-unitary (PDL) matrices; global sign and phase;
duplicate and out-of-order timestamps; gaps below and above the reset limit;
incomplete, singular and fallback samples; interleaved streams; and long noisy
random walks at two cutoff frequencies.
