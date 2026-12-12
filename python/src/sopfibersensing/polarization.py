# SPDX-License-Identifier: Apache-2.0
# Copyright 2026 Consortium GARR
"""Conventions of specification §2: Jones matrices, Stokes vectors, rotations.

Arrays of Jones matrices have shape (..., 2, 2), complex, row-major
[[J_xx, J_xy], [J_yx, J_yy]], forward channel (transmitter to receiver).
"""
from __future__ import annotations

import numpy as np

EPSILON = 1e-12

SIGMA_X = np.array([[0, 1], [1, 0]], dtype=complex)
SIGMA_Y = np.array([[0, -1j], [1j, 0]], dtype=complex)
SIGMA_Z = np.array([[1, 0], [0, -1]], dtype=complex)


def stokes(field: np.ndarray, normalize: bool = True) -> np.ndarray:
    """Stokes vector (s1, s2, s3) of fields with shape (..., 2), IEEE sign of S3."""
    ex, ey = field[..., 0], field[..., 1]
    cross = np.conj(ex) * ey
    s = np.stack([abs(ex) ** 2 - abs(ey) ** 2, 2 * cross.real, -2 * cross.imag], axis=-1)
    if normalize:
        s = s / (abs(ex) ** 2 + abs(ey) ** 2)[..., None]
    return s


def output_stokes(jones: np.ndarray, launch: str = "x") -> np.ndarray:
    """Normalized output SOP for an x- or y-polarized launch (spec §3.2)."""
    col = {"x": 0, "y": 1}[launch]
    return stokes(jones[..., :, col])


def jones_from_columns(cols: dict) -> np.ndarray:
    """Build (N, 2, 2) Jones matrices from L0 columns jones_xx_re ... jones_yy_im."""
    j = np.empty((len(cols["jones_xx_re"]), 2, 2), dtype=complex)
    for (r, c), e in zip(((0, 0), (0, 1), (1, 0), (1, 1)), ("xx", "xy", "yx", "yy")):
        j[:, r, c] = np.asarray(cols[f"jones_{e}_re"], float) + 1j * np.asarray(cols[f"jones_{e}_im"], float)
    return j


def gram(jones: np.ndarray):
    """Elements of M = J^H J: m00, m11 (real), m01 (complex), trace and determinant."""
    a, b, c, d = jones[..., 0, 0], jones[..., 0, 1], jones[..., 1, 0], jones[..., 1, 1]
    m00 = abs(a) ** 2 + abs(c) ** 2
    m11 = abs(b) ** 2 + abs(d) ** 2
    m01 = np.conj(a) * b + np.conj(c) * d
    tau = m00 + m11
    delta = m00 * m11 - abs(m01) ** 2
    return m00, m11, m01, tau, delta


def is_singular(jones: np.ndarray) -> np.ndarray:
    """Spec §5.1: Delta not finite or Delta <= eps * tau^2 / 4."""
    _, _, _, tau, delta = gram(jones)
    with np.errstate(invalid="ignore"):
        return ~np.isfinite(delta) | (delta <= EPSILON * tau * tau / 4)


def pdl_db(jones: np.ndarray) -> np.ndarray:
    """Polarization-dependent loss, dB (spec §5.1); NaN for singular matrices."""
    m00, m11, m01, tau, delta = gram(jones)
    with np.errstate(invalid="ignore", divide="ignore"):
        lmax = 0.5 * (tau + np.sqrt((m00 - m11) ** 2 + 4 * abs(m01) ** 2))
        out = 10 * np.log10(lmax * lmax / delta)
    return np.where(is_singular(jones), np.nan, out)


def polar_su2(jones: np.ndarray) -> np.ndarray:
    """Unitary polar factor of J scaled into SU(2) (spec §5.2), closed form."""
    m00, m11, m01, tau, delta = gram(jones)
    with np.errstate(invalid="ignore", divide="ignore"):
        s = np.sqrt(delta)
        inv = 1 / (s * np.sqrt(tau + 2 * s))
        r = np.empty(jones.shape, dtype=complex)
        r[..., 0, 0] = (m11 + s) * inv
        r[..., 1, 1] = (m00 + s) * inv
        r[..., 0, 1] = -m01 * inv
        r[..., 1, 0] = -np.conj(m01) * inv
        u = jones @ r
        sd = np.sqrt(u[..., 0, 0] * u[..., 1, 1] - u[..., 0, 1] * u[..., 1, 0])
        return u / sd[..., None, None]


def rotation_vector(d: np.ndarray) -> np.ndarray:
    """Rotation vector Omega (s1, s2, s3), rad, of SU(2) matrices D (spec §5.6).

    Stokes vectors of fields transformed by D rotate by |Omega| about Omega/|Omega|,
    right-handed in the (s1, s2, s3) frame.
    """
    ux = -(d[..., 0, 1] + d[..., 1, 0]).imag
    uy = -(d[..., 0, 1] - d[..., 1, 0]).real
    uz = -(d[..., 0, 0] - d[..., 1, 1]).imag
    r = np.stack([-uz, -ux, uy], axis=-1)
    norm = np.linalg.norm(r, axis=-1)
    theta = 2 * np.arctan2(norm, (d[..., 0, 0] + d[..., 1, 1]).real)
    with np.errstate(invalid="ignore", divide="ignore"):
        k = np.where(norm > EPSILON, theta / norm, 0.0)
    return r * k[..., None]


def su2_from_rotation_vector(omega) -> np.ndarray:
    """SU(2) matrix that rotates Stokes vectors by Omega (inverse of rotation_vector)."""
    omega = np.asarray(omega, float)
    theta = np.linalg.norm(omega, axis=-1)
    with np.errstate(invalid="ignore", divide="ignore"):
        n = np.where(theta[..., None] > 0, omega / theta[..., None], 0.0)
    # Stokes generators (sz, sx, -sy) map to the Pauli form with the sign of §5.6.
    h = (n[..., 0, None, None] * SIGMA_Z + n[..., 1, None, None] * SIGMA_X - n[..., 2, None, None] * SIGMA_Y)
    c = np.cos(theta / 2)[..., None, None]
    s = np.sin(theta / 2)[..., None, None]
    return c * np.eye(2) + 1j * s * h
