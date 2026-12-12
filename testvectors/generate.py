#!/usr/bin/env python3
# SPDX-License-Identifier: Apache-2.0
# Copyright 2026 Consortium GARR
"""Generate the conformance test vectors of specification v0.1 (section 8).

This generator is an independent formulation of algorithm su2-highpass/1:
- the unitary factor comes from an SVD (J = W S V^H -> U = W V^H), not from the
  closed form of section 5.2;
- the rotation vector comes from the 3x3 rotation of Stokes vectors that D induces,
  R_jk = 1/2 Tr(K_j D K_k D^H) with the Stokes generators K = (sz, sx, -sy), not from
  the Pauli components of section 5.6.
Implementations that agree with these vectors agree with the specification, not
merely with each other.

Every "known rotation" vector is also checked physically: the Stokes vector of the
received field must rotate by the requested angle, about the requested axis, with
the right-hand sense.

Usage: uv run --with numpy testvectors/generate.py
"""
from __future__ import annotations

import json
import math
import pathlib

import numpy as np

EPS = 1e-12
ALPHA_MAX = 0.99
OUT = pathlib.Path(__file__).resolve().parent

SX = np.array([[0, 1], [1, 0]], dtype=complex)
SY = np.array([[0, -1j], [1j, 0]], dtype=complex)
SZ = np.array([[1, 0], [0, -1]], dtype=complex)
STOKES_GEN = (SZ, SX, -SY)  # S_k = E^H K_k E (section 2.2)


# ---------------------------------------------------------------- physics helpers

def stokes(e: np.ndarray) -> np.ndarray:
    """Normalized Stokes vector (s1, s2, s3) of a field, IEEE sign of S3."""
    ex, ey = e
    s0 = abs(ex) ** 2 + abs(ey) ** 2
    s1 = abs(ex) ** 2 - abs(ey) ** 2
    s2 = 2 * (np.conj(ex) * ey).real
    s3 = -2 * (np.conj(ex) * ey).imag
    return np.array([s1, s2, s3]) / s0


def rot3(axis: np.ndarray, theta: float) -> np.ndarray:
    """Right-handed 3x3 rotation (Rodrigues)."""
    a = np.asarray(axis, float) / np.linalg.norm(axis)
    k = np.array([[0, -a[2], a[1]], [a[2], 0, -a[0]], [-a[1], a[0], 0]])
    return np.eye(3) + math.sin(theta) * k + (1 - math.cos(theta)) * (k @ k)


def su2_for_stokes_rotation(axis, theta: float) -> np.ndarray:
    """SU(2) matrix whose action on fields rotates Stokes vectors by theta about axis.

    Found by solving, not by assuming the sign mapping of the specification: the
    generator H = sum n_k K_k / 2 rotates Stokes vectors about n with one sense or
    the other; the sense is measured and corrected.
    """
    n = np.asarray(axis, float) / np.linalg.norm(axis)
    h = sum(nk * kk for nk, kk in zip(n, STOKES_GEN)) / 2
    w, v = np.linalg.eigh(h)
    for sign in (+1, -1):
        d = v @ np.diag(np.exp(-1j * sign * theta * w)) @ v.conj().T
        if np.allclose(stokes_rotation(d), rot3(n, theta), atol=1e-12):
            return d
    raise AssertionError("no SU(2) matrix found for the requested rotation")


def stokes_rotation(d: np.ndarray) -> np.ndarray:
    """3x3 matrix R with stokes(D e) = R stokes(e)."""
    return np.array([[0.5 * np.trace(kj @ d @ kk @ d.conj().T).real for kk in STOKES_GEN] for kj in STOKES_GEN])


def axis_angle(r: np.ndarray) -> np.ndarray:
    """Rotation vector theta*n of a proper rotation matrix, theta in [0, pi)."""
    c = max(-1.0, min(1.0, (np.trace(r) - 1) / 2))
    v = np.array([r[2, 1] - r[1, 2], r[0, 2] - r[2, 0], r[1, 0] - r[0, 1]]) / 2  # = sin(theta) n
    s = np.linalg.norm(v)
    theta = math.atan2(s, c)
    if s < 1e-15:
        return np.zeros(3)
    return theta * v / s


# ---------------------------------------------------------------- reference tracker

def polar_su2(j: np.ndarray) -> np.ndarray:
    w, _, vh = np.linalg.svd(j)
    u = w @ vh
    return u / np.sqrt(np.linalg.det(u) + 0j)


def pdl_db(j: np.ndarray) -> float:
    sv = np.linalg.svd(j, compute_uv=False)
    return 10 * math.log10((sv[0] / sv[1]) ** 2)


def is_singular(j: np.ndarray) -> bool:
    m = j.conj().T @ j
    tau = m[0, 0].real + m[1, 1].real
    delta = m[0, 0].real * m[1, 1].real - abs(m[0, 1]) ** 2
    return not math.isfinite(delta) or delta <= EPS * tau * tau / 4


def to_quat(u):  # SU(2) [[a, b], [-b*, a*]] -> (Re a, Im a, Re b, Im b)
    return np.array([u[0, 0].real, u[0, 0].imag, u[0, 1].real, u[0, 1].imag])


def from_quat(q):
    a, b = complex(q[0], q[1]), complex(q[2], q[3])
    return np.array([[a, b], [-b.conjugate(), a.conjugate()]])


class Reference:
    def __init__(self, cutoff_hz: float):
        self.fc = cutoff_hz
        self.state: dict = {}

    def process(self, row: dict) -> dict:
        key = (row["source"], row["channel"], row["subcarrier"])
        out = {k: row[k] for k in ("timestamp_ns", "source", "channel", "subcarrier")}
        out.update(qc=None, pdl_db=None, omega_s1_rad=None, omega_s2_rad=None, omega_s3_rad=None)
        names = ["jones_%s_%s" % (e, p) for e in ("xx", "xy", "yx", "yy") for p in ("re", "im")]
        vals = [row[n] for n in names]
        if any(v is None for v in vals):
            out["qc"] = 4
            return out
        j = np.array([[complex(vals[0], vals[1]), complex(vals[2], vals[3])],
                      [complex(vals[4], vals[5]), complex(vals[6], vals[7])]])
        if is_singular(j):
            out["qc"] = 3
            return out
        out["pdl_db"] = pdl_db(j)
        u = polar_su2(j)
        if row["timestamp_fallback"]:
            out["qc"] = 5
            return out
        t = row["timestamp_ns"]
        st = self.state.get(key)
        if st is not None:
            dt = (t - st["t"]) * 1e-9
            if dt <= 0:
                out["qc"] = 2
                return out
            alpha = 1 - math.exp(-2 * math.pi * self.fc * dt)
        if st is None or alpha > ALPHA_MAX:
            self.state[key] = {"q": to_quat(u), "t": t}
            out["qc"] = 1
            return out
        uref = from_quat(st["q"])
        if np.trace(u @ uref.conj().T).real < 0:
            u = -u
        omega = axis_angle(stokes_rotation(u @ uref.conj().T))
        out.update(qc=0, omega_s1_rad=omega[0], omega_s2_rad=omega[1], omega_s3_rad=omega[2])
        q = (1 - alpha) * st["q"] + alpha * to_quat(u)
        st["q"] = q / np.linalg.norm(q)
        st["t"] = t
        return out


# ---------------------------------------------------------------- vector builders

T0 = 1_796_889_600_000_000_000  # 2026-12-10T08:00:00Z
DT = 10_000_000  # 10 ms


def row(t, j, source="dev-a", channel="ch-1", subcarrier=0, fallback=False, nulls=()):
    r = {"timestamp_ns": int(t), "timestamp_fallback": fallback, "source": source, "channel": channel, "subcarrier": subcarrier}
    for (i, k), e in zip(((0, 0), (0, 1), (1, 0), (1, 1)), ("xx", "xy", "yx", "yy")):
        r[f"jones_{e}_re"] = float(j[i, k].real)
        r[f"jones_{e}_im"] = float(j[i, k].imag)
    for n in nulls:
        r[n] = None
    return r


def random_unitary(rng) -> np.ndarray:
    z = rng.normal(size=(2, 2)) + 1j * rng.normal(size=(2, 2))
    q, r = np.linalg.qr(z)
    return q * (np.diag(r) / abs(np.diag(r)))


def pdl_element(rng, db: float) -> np.ndarray:
    g = 10 ** (-db / 20)
    v = random_unitary(rng)
    return v @ np.diag([1.0, g]) @ v.conj().T


def known_rotation(name, axis, theta, rng, scale=1.0, pdl=0.0):
    """Reference J, then J rotated by a known Stokes rotation at the receiver."""
    j_ref = random_unitary(rng) @ (pdl_element(rng, pdl) if pdl else np.eye(2)) * scale
    d = su2_for_stokes_rotation(axis, theta)
    j_now = d @ j_ref
    # Physical check: every launch rotates by R(axis, theta).
    r = rot3(axis, theta)
    for launch in (np.array([1, 0]), np.array([0, 1]), np.array([1, 1j]) / math.sqrt(2)):
        assert np.allclose(stokes(j_now @ launch), r @ stokes(j_ref @ launch), atol=1e-12)
    rows = [row(T0, j_ref), row(T0 + DT, j_now)]
    expected_omega = np.asarray(axis, float) / np.linalg.norm(axis) * theta
    return name, f"Known rotation of {theta} rad about {list(axis)} at the receiver; expected omega = {expected_omega.round(12).tolist()}", rows, expected_omega


def build():
    rng = np.random.default_rng(20261210)
    vectors = []

    def add(name, description, cutoff, rows, check=None):
        ref = Reference(cutoff)
        expected = [ref.process(r) for r in rows]
        if check:
            check(expected)
        vectors.append({"name": name, "description": description, "spec_version": "0.1",
                        "algorithm": "su2-highpass/1", "cutoff_hz": cutoff, "input": rows, "expected": expected})

    # Known rotations: direction, sense and angle.
    for axis, label in (([1, 0, 0], "s1"), ([0, 1, 0], "s2"), ([0, 0, 1], "s3"), ([1, -2, 0.5], "oblique")):
        for theta in (0.05, 1.0, 2.5):
            name, desc, rows, om = known_rotation(f"known_rotation_{label}_{theta}", axis, theta, rng)

            def chk(exp, om=om):
                got = np.array([exp[1]["omega_s1_rad"], exp[1]["omega_s2_rad"], exp[1]["omega_s3_rad"]])
                assert exp[0]["qc"] == 1 and exp[1]["qc"] == 0
                assert np.allclose(got, om, atol=1e-9), (got, om)
            add(name, desc, 0.01, rows, chk)

    for scale, label in ((1e-3, "small"), (1e3, "large")):
        name, desc, rows, om = known_rotation(f"scale_{label}", [0, 1, 1], 0.7, rng, scale=scale)
        add(name, desc + f"; J scaled by {scale} (no normalization may be assumed)", 0.01, rows)

    name, desc, rows, om = known_rotation("pdl_2db_rotation", [1, 1, 0], 0.4, rng, pdl=2.0)
    add(name, desc + "; J has 2 dB of PDL", 0.01, rows)

    # Static link: zero rotation, PDL of a unitary matrix is 0.
    u = random_unitary(rng)
    add("static", "Same unitary J for 5 samples: qc 1 then omega 0", 0.01, [row(T0 + k * DT, u) for k in range(5)])

    # Global sign and phase of J do not matter.
    u = random_unitary(rng)
    add("sign_and_phase", "J, -J, i*J and exp(0.3i)*J: no rotation", 0.01,
        [row(T0, u), row(T0 + DT, -u), row(T0 + 2 * DT, 1j * u), row(T0 + 3 * DT, np.exp(0.3j) * u)])

    # Ordering, gaps and quality codes.
    u = random_unitary(rng)
    d = su2_for_stokes_rotation([0, 0, 1], 0.2)
    add("out_of_order", "Duplicate and earlier timestamps get qc 2 and leave the state unchanged", 0.01,
        [row(T0, u), row(T0 + DT, d @ u), row(T0 + DT, u), row(T0 + DT // 2, u), row(T0 + 2 * DT, d @ u)])
    add("gap_reset", "A gap of 80 s exceeds the reset limit at 0.01 Hz (~73 s): qc 1", 0.01,
        [row(T0, u), row(T0 + DT, d @ u), row(T0 + DT + 80 * 10**9, u), row(T0 + 2 * DT + 80 * 10**9, d @ u)])
    add("no_gap_reset_below_limit", "A gap of 60 s stays below the reset limit at 0.01 Hz: qc 0", 0.01,
        [row(T0, u), row(T0 + 60 * 10**9, d @ u)])
    singular = np.array([[1, 0.5j], [2, 1j]])  # rank 1
    add("quality_codes", "Incomplete (4), singular (3), fallback timestamp (5), then normal tracking", 0.01,
        [row(T0, u), row(T0 + DT, u, nulls=("jones_xy_im",)), row(T0 + 2 * DT, singular),
         row(T0 + 3 * DT, d @ u, fallback=True), row(T0 + 4 * DT, d @ u)])

    # Independent streams interleaved.
    rows = []
    us = {k: random_unitary(rng) for k in range(3)}
    for k in range(20):
        for subcarrier in range(3):
            step = su2_for_stokes_rotation(rng.normal(size=3), 0.01 * (subcarrier + 1))
            us[subcarrier] = step @ us[subcarrier]
            rows.append(row(T0 + k * DT, us[subcarrier], channel="ch-1" if subcarrier < 2 else "ch-2", subcarrier=subcarrier % 2))
    add("interleaved_streams", "Three streams (two subcarriers of ch-1, one of ch-2) interleaved by time", 0.01, rows)

    # Long random walks exercise the reference update (NLERP).
    for fc in (0.01, 1.0):
        u = random_unitary(rng)
        rows = []
        t = T0
        for k in range(1000):
            u = su2_for_stokes_rotation(rng.normal(size=3), abs(rng.normal(0, 0.02))) @ u
            noisy = u + rng.normal(0, 0.003, (2, 2)) + 1j * rng.normal(0, 0.003, (2, 2))
            t += DT + int(rng.integers(-200_000, 200_000))
            rows.append(row(t, noisy))
        add(f"random_walk_fc_{fc}", f"1000 noisy samples of a random walk at ~100 Hz, cutoff {fc} Hz", fc, rows)

    return vectors


def main():
    vectors = build()
    for v in vectors:
        (OUT / f"{v['name']}.json").write_text(json.dumps(v, indent=1) + "\n")
    print(f"wrote {len(vectors)} vectors to {OUT}")


if __name__ == "__main__":
    main()
