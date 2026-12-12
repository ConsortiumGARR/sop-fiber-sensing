# SPDX-License-Identifier: Apache-2.0
# Copyright 2026 Consortium GARR
import json
import math
import pathlib

import numpy as np
import pytest

from sopfibersensing import Tracker, rotation_vector, stokes, su2_from_rotation_vector
from sopfibersensing.tracker import JONES_COLUMNS, OMEGA_COLUMNS

VECTORS = sorted((pathlib.Path(__file__).resolve().parents[2] / "testvectors").glob("*.json"))


def columns(rows):
    cols = {k: [r[k] for r in rows] for k in rows[0]}
    for c in JONES_COLUMNS:
        cols[c] = [math.nan if v is None else v for v in cols[c]]
    return cols


@pytest.mark.parametrize("path", VECTORS, ids=[p.stem for p in VECTORS])
def test_vector(path):
    v = json.loads(path.read_text())
    got = Tracker(v["cutoff_hz"]).process(columns(v["input"]))
    for i, exp in enumerate(v["expected"]):
        assert got["qc"][i] == exp["qc"], f"row {i}"
        if exp["pdl_db"] is None:
            assert math.isnan(got["pdl_db"][i])
        else:
            assert abs(got["pdl_db"][i] - exp["pdl_db"]) <= 1e-4
        for c in OMEGA_COLUMNS:
            if exp[c] is None:
                assert math.isnan(got[c][i])
            else:
                assert abs(got[c][i] - exp[c]) <= 1e-5, f"row {i} {c}"


def test_vectors_present():
    assert len(VECTORS) >= 20


def test_su2_from_rotation_vector_roundtrip_and_meaning():
    rng = np.random.default_rng(0)
    for _ in range(200):
        omega = rng.normal(size=3)
        omega *= rng.uniform(0, 3.0) / np.linalg.norm(omega)
        d = su2_from_rotation_vector(omega)
        assert np.allclose(rotation_vector(d), omega, atol=1e-12)
        # Stokes vectors rotate right-handed about omega by |omega| (Rodrigues).
        e = rng.normal(size=2) + 1j * rng.normal(size=2)
        s0, s1 = stokes(e), stokes(d @ e)
        th = np.linalg.norm(omega)
        n = omega / th
        expected = s0 * math.cos(th) + np.cross(n, s0) * math.sin(th) + n * np.dot(n, s0) * (1 - math.cos(th))
        assert np.allclose(s1, expected, atol=1e-12)
