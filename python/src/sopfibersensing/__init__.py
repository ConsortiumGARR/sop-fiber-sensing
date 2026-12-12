# SPDX-License-Identifier: Apache-2.0
# Copyright 2026 Consortium GARR
"""Reference implementation of the SOP Fiber Sensing Data Specification v0.1."""
from .polarization import output_stokes, pdl_db, polar_su2, rotation_vector, stokes, su2_from_rotation_vector
from .tracker import ALGORITHM_ID, QC_MEANING, SPEC_VERSION, Tracker

__version__ = "0.1.0"
__all__ = [
    "ALGORITHM_ID", "QC_MEANING", "SPEC_VERSION", "Tracker",
    "output_stokes", "pdl_db", "polar_su2", "rotation_vector", "stokes", "su2_from_rotation_vector",
]
