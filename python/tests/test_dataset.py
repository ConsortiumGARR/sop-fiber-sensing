# SPDX-License-Identifier: Apache-2.0
# Copyright 2026 Consortium GARR
import json
import pathlib

import numpy as np
import pyarrow.parquet as pq

from sopfibersensing import dataset as ds

VEC = pathlib.Path(__file__).resolve().parents[2] / "testvectors" / "interleaved_streams.json"


def test_roundtrip_and_provenance(tmp_path):
    v = json.loads(VEC.read_text())
    rows = v["input"]
    cols = {k: [r[k] for r in rows] for k in rows[0]}
    l0 = ds.to_table(cols, ds.L0_SCHEMA)
    ds.write_level(l0, tmp_path, "L0")
    back = ds.read_level(tmp_path, "L0")
    assert back.num_rows == len(rows)
    assert back.equals(l0.sort_by(ds.SORT_KEYS))

    l1 = ds.l1_from_l0(back, v["cutoff_hz"])
    prov = ds.l1_provenance(v["cutoff_hz"], "sopfibersensing 0.1.0")
    [path] = ds.write_level(l1, tmp_path, "L1", provenance=prov)
    meta = pq.read_schema(path).metadata
    assert meta[b"sfs.algorithm"] == b"su2-highpass/1"
    assert float(meta[b"sfs.cutoff_hz"]) == v["cutoff_hz"]

    # L1 written as float32 still matches the vector within the conformance tolerance.
    got = ds.read_level(tmp_path, "L1").to_pylist()
    exp = sorted(v["expected"], key=lambda r: (r["source"], r["channel"], r["subcarrier"], r["timestamp_ns"]))
    for g, e in zip(got, exp):
        assert g["qc"] == e["qc"]
        for c in ("omega_s1_rad", "omega_s2_rad", "omega_s3_rad"):
            assert (g[c] is None) == (e[c] is None)
            if e[c] is not None:
                assert abs(g[c] - e[c]) < 1e-5

    ds.write_metadata(tmp_path, {"spec_version": "0.1"})
    ds.write_checksums(tmp_path)
    assert ds.verify_checksums(tmp_path) == []
    path.write_bytes(path.read_bytes() + b"x")
    assert ds.verify_checksums(tmp_path) == [path.relative_to(tmp_path).as_posix()]


def test_ro_crate_funding(tmp_path):
    from sopfibersensing.export import write_ro_crate

    meta = {"title": "t", "creators": [{"name": "A"}],
            "funding": [{"funder": "European Commission", "funder_id": "https://doi.org/10.13039/501100000780",
                         "award_id": "101189545", "award_title": "SENSEI",
                         "award_uri": "https://cordis.europa.eu/project/id/101189545"}]}
    graph = {e["@id"]: e for e in json.loads(write_ro_crate(tmp_path, meta).read_text())["@graph"]}
    root = graph["./"]
    assert root["funder"] == [{"@id": "https://doi.org/10.13039/501100000780"}]
    assert root["funding"] == [{"@id": "https://cordis.europa.eu/project/id/101189545"}]
    grant = graph["https://cordis.europa.eu/project/id/101189545"]
    assert grant["@type"] == "Grant" and grant["identifier"] == "101189545"
    assert graph["https://doi.org/10.13039/501100000780"]["@type"] == "Organization"

    no_funding = json.loads(write_ro_crate(tmp_path, {"title": "t"}).read_text())["@graph"]
    assert "funding" not in no_funding[1]
