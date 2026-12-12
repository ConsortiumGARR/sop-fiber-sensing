# SPDX-License-Identifier: Apache-2.0
# Copyright 2026 Consortium GARR
"""Datasets of specification §6: Parquet L0/L1 partitions, metadata, checksums."""
from __future__ import annotations

import datetime as _dt
import hashlib
import json
import pathlib
from typing import Iterable

import numpy as np
import pyarrow as pa
import pyarrow.compute as pc
import pyarrow.parquet as pq

from .tracker import ALGORITHM_ID, JONES_COLUMNS, OMEGA_COLUMNS, SPEC_VERSION

TIMESTAMP = pa.timestamp("ns", tz="UTC")  # INT64 + TIMESTAMP(NANOS, UTC) logical type

L0_SCHEMA = pa.schema(
    [
        ("timestamp_ns", TIMESTAMP, False),
        ("timestamp_fallback", pa.bool_(), False),
        ("source", pa.string(), False),
        ("channel", pa.string(), False),
        ("subcarrier", pa.int32(), False),
        *[(c, pa.float64()) for c in JONES_COLUMNS],
    ]
)

L1_SCHEMA = pa.schema(
    [
        ("timestamp_ns", TIMESTAMP, False),
        ("source", pa.string(), False),
        ("channel", pa.string(), False),
        ("subcarrier", pa.int32(), False),
        ("qc", pa.int8(), False),
        ("pdl_db", pa.float32()),
        *[(c, pa.float32()) for c in OMEGA_COLUMNS],
    ]
)

SORT_KEYS = [("source", "ascending"), ("channel", "ascending"), ("subcarrier", "ascending"), ("timestamp_ns", "ascending")]


def l1_provenance(cutoff_hz: float, implementation: str) -> dict:
    """The l1 block of sop-metadata.json (spec §6.1)."""
    return {"algorithm": ALGORITHM_ID, "cutoff_hz": cutoff_hz, "implementation": implementation}


def to_table(columns: dict, schema: pa.Schema) -> pa.Table:
    """Build a table from columns; NaN in nullable float columns becomes null."""
    arrays = []
    for f in schema:
        v = columns[f.name]
        if pa.types.is_floating(f.type) and f.nullable:
            arr = np.asarray(v, dtype=float)
            arrays.append(pa.array(arr, type=f.type, mask=~np.isfinite(arr)))
        elif f.type == TIMESTAMP:
            arrays.append(pa.array(np.asarray(v, dtype=np.int64), type=pa.int64()).cast(TIMESTAMP))
        else:
            arrays.append(pa.array(v, type=f.type))
    return pa.Table.from_arrays(arrays, schema=schema)


def _date(ts_ns: int) -> str:
    return _dt.datetime.fromtimestamp(ts_ns / 1e9, tz=_dt.timezone.utc).strftime("%Y-%m-%d")


def write_level(table: pa.Table, root: pathlib.Path, level: str, *, provenance: dict | None = None,
                part: str = "part-0000", row_group_size: int = 1_000_000) -> list[pathlib.Path]:
    """Write one level as date partitions root/<level>/date=YYYY-MM-DD/<part>.parquet."""
    if table.num_rows == 0:
        return []
    ts = table.column("timestamp_ns").cast(pa.int64()).to_numpy()
    dates = np.array([_date(int(t)) for t in ts])
    written = []
    meta = None
    if provenance is not None:
        meta = {
            b"sfs.spec_version": SPEC_VERSION.encode(),
            b"sfs.algorithm": provenance["algorithm"].encode(),
            b"sfs.cutoff_hz": repr(float(provenance["cutoff_hz"])).encode(),
            b"sfs.implementation": provenance["implementation"].encode(),
        }
    for date in sorted(set(dates)):
        sub = table.filter(pa.array(dates == date)).sort_by(SORT_KEYS)
        if meta:
            sub = sub.replace_schema_metadata({**(sub.schema.metadata or {}), **meta})
        path = root / level / f"date={date}" / f"{part}.parquet"
        path.parent.mkdir(parents=True, exist_ok=True)
        floats = [f.name for f in sub.schema if pa.types.is_floating(f.type)]
        pq.write_table(sub, path, compression="zstd", use_dictionary=["source", "channel"],
                       column_encoding={c: "BYTE_STREAM_SPLIT" for c in floats},
                       row_group_size=row_group_size)
        written.append(path)
    return written


def read_level(root: pathlib.Path, level: str, filters=None) -> pa.Table:
    """Read all partitions of one level (L0 or L1) into one table."""
    schema = L0_SCHEMA if level == "L0" else L1_SCHEMA
    ds = pq.ParquetDataset(pathlib.Path(root) / level, filters=filters, partitioning="hive")
    table = ds.read(columns=schema.names)
    return table.sort_by(SORT_KEYS)


def write_checksums(root: pathlib.Path) -> pathlib.Path:
    """SHA256SUMS.txt over every file of the dataset (spec §6)."""
    root = pathlib.Path(root)
    lines = []
    for p in sorted(root.rglob("*")):
        if p.is_file() and p.name != "SHA256SUMS.txt":
            h = hashlib.sha256()
            with p.open("rb") as fh:
                for chunk in iter(lambda: fh.read(1 << 20), b""):
                    h.update(chunk)
            lines.append(f"{h.hexdigest()}  {p.relative_to(root).as_posix()}")
    out = root / "SHA256SUMS.txt"
    out.write_text("\n".join(lines) + "\n")
    return out


def verify_checksums(root: pathlib.Path) -> list[str]:
    """Return the files whose checksum does not match (empty list when all match)."""
    root = pathlib.Path(root)
    bad = []
    for line in (root / "SHA256SUMS.txt").read_text().splitlines():
        digest, name = line.split("  ", 1)
        h = hashlib.sha256((root / name).read_bytes()).hexdigest()
        if h != digest:
            bad.append(name)
    return bad


def write_metadata(root: pathlib.Path, metadata: dict) -> pathlib.Path:
    out = pathlib.Path(root) / "sop-metadata.json"
    out.write_text(json.dumps(metadata, indent=2, ensure_ascii=False) + "\n")
    return out


def l1_from_l0(l0: pa.Table, cutoff_hz: float) -> pa.Table:
    """Run the reference tracker over an L0 table, stream by stream in time order."""
    from .tracker import Tracker

    l0 = l0.sort_by(SORT_KEYS)
    cols = {name: l0.column(name).to_numpy(zero_copy_only=False) for name in l0.column_names}
    cols["timestamp_ns"] = l0.column("timestamp_ns").cast(pa.int64()).to_numpy()
    for c in JONES_COLUMNS:
        cols[c] = pc.fill_null(l0.column(c), float("nan")).to_numpy()
    cols["source"] = list(cols["source"])
    cols["channel"] = list(cols["channel"])
    return to_table(Tracker(cutoff_hz).process(cols), L1_SCHEMA)


def iter_streams(table: pa.Table) -> Iterable[tuple[tuple, pa.Table]]:
    """Yield ((source, channel, subcarrier), rows) for each stream of a table."""
    keys = table.select(["source", "channel", "subcarrier"]).to_pylist()
    uniq = sorted({(k["source"], k["channel"], k["subcarrier"]) for k in keys})
    for s, c, subcarrier in uniq:
        mask = pc.and_(pc.and_(pc.equal(table["source"], s), pc.equal(table["channel"], c)), pc.equal(table["subcarrier"], subcarrier))
        yield (s, c, subcarrier), table.filter(mask)
