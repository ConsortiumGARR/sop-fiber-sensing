# SPDX-License-Identifier: Apache-2.0
# Copyright 2026 Consortium GARR
"""Build conforming datasets (spec §6) from JSON-lines archives.

Two input formats are accepted, detected per line:
- Telegraf JSON (``data_format = "json"``, ``json_timestamp_units = "1ns"``) with the
  measurements ``sop_l0`` and ``sop_l1`` written by the sop_tracker processor;
- L0 rows of the specification (one JSON object per row, as written by
  ``sfs-simulator generate``).
"""
from __future__ import annotations

import datetime as _dt
import gzip
import json
import logging
import pathlib
import re
import time

from . import dataset as ds
from .tracker import JONES_COLUMNS, OMEGA_COLUMNS, SPEC_VERSION

log = logging.getLogger("sopfibersensing.export")

ROTATED = re.compile(r"^(sop_l0|sop_l1)\.\d{4}-\d{2}-\d{2}-\d+\.jsonl(\.gz)?$")
SPEC_URL = "https://consortiumgarr.github.io/sop-fiber-sensing/specification/v0.1/"


def _open(path: pathlib.Path):
    return gzip.open(path, "rt") if path.suffix == ".gz" else path.open()


def read_jsonl(path: pathlib.Path) -> tuple[dict, dict]:
    """Return (L0 columns, L1 columns) found in one JSON-lines file."""
    l0 = {k: [] for k in ["timestamp_ns", "timestamp_fallback", "source", "channel", "subcarrier", *JONES_COLUMNS]}
    l1 = {k: [] for k in ["timestamp_ns", "source", "channel", "subcarrier", "qc", "pdl_db", *OMEGA_COLUMNS]}
    with _open(path) as fh:
        for n, line in enumerate(fh, 1):
            line = line.strip()
            if not line:
                continue
            try:
                obj = json.loads(line)
            except json.JSONDecodeError:
                log.warning("%s:%d: skipped malformed line", path.name, n)
                continue
            if "fields" in obj and "name" in obj:  # Telegraf JSON
                tags, f = obj.get("tags", {}), obj["fields"]
                keys = (int(obj["timestamp"]), tags.get("source", ""), tags.get("channel", ""), int(tags.get("subcarrier", 0)))
                if obj["name"] == "sop_l0":
                    _append_l0(l0, keys, f, bool(f.get("timestamp_fallback", False)))
                elif obj["name"] == "sop_l1":
                    _append_key(l1, keys)
                    l1["qc"].append(int(f["qc"]))
                    l1["pdl_db"].append(_num(f.get("pdl_db")))
                    for c in OMEGA_COLUMNS:
                        l1[c].append(_num(f.get(c)))
            elif "jones_xx_re" in obj:  # specification L0 row
                keys = (int(obj["timestamp_ns"]), obj["source"], obj["channel"], int(obj["subcarrier"]))
                _append_l0(l0, keys, obj, bool(obj.get("timestamp_fallback", False)))
    return l0, l1


def _num(v):
    return float("nan") if v is None else float(v)


def _append_key(cols, keys):
    for k, v in zip(("timestamp_ns", "source", "channel", "subcarrier"), keys):
        cols[k].append(v)


def _append_l0(cols, keys, f, fallback):
    _append_key(cols, keys)
    cols["timestamp_fallback"].append(fallback)
    for c in JONES_COLUMNS:
        cols[c].append(_num(f.get(c)))


class S3Target:
    """Upload destination: s3://bucket/prefix on an S3-compatible endpoint."""

    def __init__(self, endpoint: str, bucket: str, prefix: str, access_key: str, secret_key: str, region: str = "us-east-1"):
        from pyarrow import fs

        scheme = "https" if endpoint.startswith("https") else "http"
        host = re.sub(r"^https?://", "", endpoint)
        self.fs = fs.S3FileSystem(endpoint_override=host, scheme=scheme, access_key=access_key,
                                  secret_key=secret_key, region=region, allow_bucket_creation=True)
        self.bucket, self.prefix = bucket, prefix.strip("/")
        try:
            self.fs.create_dir(bucket)
        except OSError:
            pass  # exists, or no permission to create: uploads will tell

    def upload(self, root: pathlib.Path, files: list[pathlib.Path]) -> None:
        from pyarrow import fs

        local = fs.LocalFileSystem()
        for p in files:
            key = "/".join(x for x in (self.bucket, self.prefix, p.relative_to(root).as_posix()) if x)
            fs.copy_files(str(p), key, source_filesystem=local, destination_filesystem=self.fs)


def _update_checksums(root: pathlib.Path, files: list[pathlib.Path]) -> pathlib.Path:
    path = root / "SHA256SUMS.txt"
    sums = {}
    if path.exists():
        for line in path.read_text().splitlines():
            digest, name = line.split("  ", 1)
            sums[name] = digest
    import hashlib

    for p in files:
        h = hashlib.sha256()
        with p.open("rb") as fh:
            for chunk in iter(lambda: fh.read(1 << 20), b""):
                h.update(chunk)
        sums[p.relative_to(root).as_posix()] = h.hexdigest()
    path.write_text("".join(f"{d}  {n}\n" for n, d in sorted(sums.items())))
    return path


def write_ro_crate(root: pathlib.Path, metadata: dict) -> pathlib.Path:
    """Minimal RO-Crate 1.1 description of the dataset directory."""
    files = sorted(p.relative_to(root).as_posix() for p in root.rglob("*") if p.is_file() and p.name != "ro-crate-metadata.json")
    people = [{"@id": c.get("orcid") or f"#{c['name']}", "@type": "Person", "name": c["name"],
               **({"affiliation": c["affiliation"]} if c.get("affiliation") else {})} for c in metadata.get("creators", [])]
    funders: dict[str, dict] = {}
    grants = []
    for i, f in enumerate(metadata.get("funding", [])):
        org_id = f.get("funder_id") or f"#funder-{f['funder']}"
        funders.setdefault(org_id, {"@id": org_id, "@type": "Organization", "name": f["funder"]})
        grants.append({"@id": f.get("award_uri") or f"#grant-{f.get('award_id') or i}", "@type": "Grant",
                       **({"name": f["award_title"]} if f.get("award_title") else {}),
                       **({"identifier": f["award_id"]} if f.get("award_id") else {}),
                       "funder": {"@id": org_id}})
    graph = [
        {"@id": "ro-crate-metadata.json", "@type": "CreativeWork",
         "conformsTo": {"@id": "https://w3id.org/ro/crate/1.1"}, "about": {"@id": "./"}},
        {"@id": "./", "@type": "Dataset", "name": metadata.get("title", ""), "description": metadata.get("description", ""),
         "identifier": metadata.get("dataset_id", ""),
         "license": {"@id": f"https://spdx.org/licenses/{metadata.get('license', 'CC-BY-4.0')}"},
         "datePublished": _dt.datetime.now(_dt.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
         "conformsTo": {"@id": SPEC_URL},
         "author": [{"@id": p["@id"]} for p in people],
         **({"funder": [{"@id": o} for o in funders], "funding": [{"@id": g["@id"]} for g in grants]} if grants else {}),
         "hasPart": [{"@id": f} for f in files]},
        *people,
        *funders.values(),
        *grants,
        *[{"@id": f, "@type": "File", **({"encodingFormat": "application/vnd.apache.parquet"} if f.endswith(".parquet") else {})}
          for f in files],
    ]
    out = root / "ro-crate-metadata.json"
    out.write_text(json.dumps({"@context": "https://w3id.org/ro/crate/1.1/context", "@graph": graph}, indent=1) + "\n")
    return out


def export_files(inputs: list[pathlib.Path], root: pathlib.Path, metadata: dict, *,
                 recompute_l1_cutoff_hz: float | None = None, s3: S3Target | None = None) -> list[pathlib.Path]:
    """Convert JSON-lines inputs into Parquet parts of the dataset at root.

    Each input becomes one part per level and UTC date, named after the input file.
    Returns the files written or updated.
    """
    root = pathlib.Path(root)
    root.mkdir(parents=True, exist_ok=True)
    metadata = dict(metadata)
    metadata.setdefault("spec_version", SPEC_VERSION)
    written: list[pathlib.Path] = []
    for path in inputs:
        part = re.sub(r"\.jsonl(\.gz)?$", "", path.name)
        l0, l1 = read_jsonl(path)
        if l0["timestamp_ns"]:
            t0 = ds.to_table(l0, ds.L0_SCHEMA)
            written += ds.write_level(t0, root, "L0", part=part)
            if recompute_l1_cutoff_hz is not None:
                metadata["l1"] = ds.l1_provenance(recompute_l1_cutoff_hz, f"sopfibersensing {_version()}")
                t1 = ds.l1_from_l0(t0, recompute_l1_cutoff_hz)
                written += ds.write_level(t1, root, "L1", part=part, provenance=metadata["l1"])
        if l1["timestamp_ns"]:
            if "l1" not in metadata:
                raise ValueError("L1 rows found but the metadata has no 'l1' provenance block (spec §6.1)")
            written += ds.write_level(ds.to_table(l1, ds.L1_SCHEMA), root, "L1", part=part, provenance=metadata["l1"])
        log.info("%s: %d L0 rows, %d L1 rows", path.name, len(l0["timestamp_ns"]), len(l1["timestamp_ns"]))
    meta_path = ds.write_metadata(root, metadata)
    crate = write_ro_crate(root, metadata)
    sums = _update_checksums(root, [*written, meta_path, crate])
    changed = [*written, meta_path, crate, sums]
    if s3 is not None:
        s3.upload(root, changed)
    return changed


def rotated_inputs(input_dir: pathlib.Path) -> list[pathlib.Path]:
    """Closed Telegraf archives (rotated), oldest first; the active files are skipped."""
    return sorted((p for p in pathlib.Path(input_dir).iterdir() if ROTATED.match(p.name)), key=lambda p: p.name.split(".")[1])


def watch(input_dir: pathlib.Path, root: pathlib.Path, metadata_path: pathlib.Path, *, every_s: float,
          s3: S3Target | None, keep_inputs: bool) -> None:
    """Export rotated archives as they appear; delete them once exported."""
    while True:
        files = rotated_inputs(input_dir)
        if files:
            metadata = json.loads(pathlib.Path(metadata_path).read_text())
            try:
                export_files(files, root, metadata, s3=s3)
            except Exception:  # keep the inputs; retry next round
                log.exception("export failed, will retry")
            else:
                if not keep_inputs:
                    for f in files:
                        f.unlink()
        if every_s <= 0:
            return
        time.sleep(every_s)


def _version() -> str:
    from . import __version__

    return __version__


__all__ = ["export_files", "read_jsonl", "rotated_inputs", "watch", "write_ro_crate", "S3Target"]
