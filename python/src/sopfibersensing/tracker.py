# SPDX-License-Identifier: Apache-2.0
# Copyright 2026 Consortium GARR
"""Algorithm su2-highpass/1 (specification §5): L0 Jones samples -> L1 rows."""
from __future__ import annotations

import math
from dataclasses import dataclass, field

import numpy as np

from . import polarization as pol

SPEC_VERSION = "0.1"
ALGORITHM_ID = "su2-highpass/1"
ALPHA_MAX = 0.99

QC_OK, QC_FILTER_RESET, QC_OUT_OF_ORDER, QC_SINGULAR, QC_INCOMPLETE, QC_TIMESTAMP_FALLBACK = range(6)
QC_MEANING = {
    QC_OK: "valid",
    QC_FILTER_RESET: "filter reset: first sample of the stream or gap longer than the reset limit",
    QC_OUT_OF_ORDER: "timestamp not later than the previous sample: discarded",
    QC_SINGULAR: "singular or numerically unusable Jones matrix",
    QC_INCOMPLETE: "incomplete Jones matrix (null element)",
    QC_TIMESTAMP_FALLBACK: "timestamp_fallback: sample not tracked",
}

JONES_COLUMNS = [f"jones_{e}_{p}" for e in ("xx", "xy", "yx", "yy") for p in ("re", "im")]
KEY_COLUMNS = ["timestamp_ns", "source", "channel", "subcarrier"]
OMEGA_COLUMNS = ["omega_s1_rad", "omega_s2_rad", "omega_s3_rad"]


@dataclass
class _State:
    a: complex  # first row (a, b) of U_ref in SU(2)
    b: complex
    last_ns: int


@dataclass
class Tracker:
    """Stateful tracker over any number of streams (source, channel, subcarrier)."""

    cutoff_hz: float
    _streams: dict = field(default_factory=dict, repr=False)

    def __post_init__(self):
        if not (self.cutoff_hz > 0 and math.isfinite(self.cutoff_hz)):
            raise ValueError(f"cutoff_hz must be finite and > 0, got {self.cutoff_hz}")

    @property
    def reset_gap_s(self) -> float:
        return -math.log(1 - ALPHA_MAX) / (2 * math.pi * self.cutoff_hz)

    def process(self, l0: dict) -> dict:
        """Process L0 columns (dict of equal-length sequences) in row order.

        Returns L1 columns as numpy arrays; nulls are NaN in float columns.
        """
        n = len(l0["timestamp_ns"])
        ts = np.asarray(l0["timestamp_ns"], dtype=np.int64)
        fallback = np.asarray(l0.get("timestamp_fallback", np.zeros(n, bool)), dtype=bool)
        subcarriers = np.asarray(l0["subcarrier"], dtype=np.int32)
        raw = np.array([np.asarray(l0[c], dtype=float) for c in JONES_COLUMNS]).T  # None -> nan
        complete = np.isfinite(raw).all(axis=1)
        jones = np.empty((n, 2, 2), dtype=complex)
        jones[:, 0, 0] = raw[:, 0] + 1j * raw[:, 1]
        jones[:, 0, 1] = raw[:, 2] + 1j * raw[:, 3]
        jones[:, 1, 0] = raw[:, 4] + 1j * raw[:, 5]
        jones[:, 1, 1] = raw[:, 6] + 1j * raw[:, 7]

        # Stateless part (§5.1, §5.2), vectorized.
        singular = complete & pol.is_singular(np.where(complete[:, None, None], jones, 1))
        pdl = np.where(complete & ~singular, pol.pdl_db(np.where(complete[:, None, None], jones, 1)), np.nan)
        ok = complete & ~singular
        u = np.full((n, 2, 2), np.nan, dtype=complex)
        u[ok] = pol.polar_su2(jones[ok])

        qc = np.full(n, QC_INCOMPLETE, dtype=np.int8)
        qc[complete & singular] = QC_SINGULAR
        qc[ok & fallback] = QC_TIMESTAMP_FALLBACK
        omega = np.full((n, 3), np.nan)

        # Stateful part (§5.4-§5.7), in row order.
        two_pi_fc = 2 * math.pi * self.cutoff_hz
        for i in np.flatnonzero(ok & ~fallback):
            key = (l0["source"][i], l0["channel"][i], int(subcarriers[i]))
            t = int(ts[i])
            a_now, b_now = complex(u[i, 0, 0]), complex(u[i, 0, 1])
            st = self._streams.get(key)
            if st is not None:
                dt_ns = t - st.last_ns
                if dt_ns <= 0:
                    qc[i] = QC_OUT_OF_ORDER
                    continue
                alpha = -math.expm1(-two_pi_fc * dt_ns * 1e-9)
            if st is None or alpha > ALPHA_MAX:
                self._streams[key] = _State(a_now, b_now, t)
                qc[i] = QC_FILTER_RESET
                continue
            # Re Tr(U_now U_ref^H) for SU(2) matrices = 2 Re(a_now conj(a_ref) + b_now conj(b_ref)).
            if (a_now * st.a.conjugate() + b_now * st.b.conjugate()).real < 0:
                a_now, b_now = -a_now, -b_now
            omega[i] = _omega(a_now, b_now, st.a, st.b)
            qc[i] = QC_OK
            beta = 1 - alpha
            a = beta * st.a + alpha * a_now
            b = beta * st.b + alpha * b_now
            norm = math.sqrt(abs(a) ** 2 + abs(b) ** 2)
            st.a, st.b, st.last_ns = a / norm, b / norm, t

        out = {k: np.asarray(l0[k]) for k in KEY_COLUMNS}
        out["qc"] = qc
        out["pdl_db"] = pdl
        for k, c in enumerate(OMEGA_COLUMNS):
            out[c] = omega[:, k]
        return out


def _omega(a: complex, b: complex, ar: complex, br: complex) -> tuple:
    """Rotation vector of D = U U_ref^H for SU(2) matrices given by first rows."""
    # D = [[a, b], [-b*, a*]] [[ar*, -br], [br*, ar]]
    d00 = a * ar.conjugate() + b * br.conjugate()
    d01 = -a * br + b * ar
    d10 = -(b.conjugate() * ar.conjugate()) + a.conjugate() * br.conjugate()
    d11 = b.conjugate() * br + a.conjugate() * ar
    ux = -(d01 + d10).imag
    uy = -(d01 - d10).real
    uz = -(d00 - d11).imag
    r1, r2, r3 = -uz, -ux, uy
    norm = math.sqrt(r1 * r1 + r2 * r2 + r3 * r3)
    if not norm > pol.EPSILON:
        return (0.0, 0.0, 0.0)
    k = 2 * math.atan2(norm, (d00 + d11).real) / norm
    return (k * r1, k * r2, k * r3)


__all__ = ["Tracker", "ALGORITHM_ID", "SPEC_VERSION", "QC_MEANING", "JONES_COLUMNS", "OMEGA_COLUMNS"]
