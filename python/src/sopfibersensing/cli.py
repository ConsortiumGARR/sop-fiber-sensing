# SPDX-License-Identifier: Apache-2.0
# Copyright 2026 Consortium GARR
"""Command line: sop-fiber-sensing export | convert | verify."""
from __future__ import annotations

import argparse
import json
import logging
import os
import pathlib
import sys

from . import dataset as ds
from . import export as ex


def _s3(args) -> ex.S3Target | None:
    if not args.s3_endpoint:
        return None
    return ex.S3Target(args.s3_endpoint, args.s3_bucket, args.s3_prefix,
                       os.environ.get("S3_ACCESS_KEY", ""), os.environ.get("S3_SECRET_KEY", ""),
                       os.environ.get("S3_REGION", "us-east-1"))


def main(argv=None) -> int:
    p = argparse.ArgumentParser(prog="sop-fiber-sensing", description=__doc__)
    sub = p.add_subparsers(dest="cmd", required=True)

    def s3_args(sp):
        sp.add_argument("--s3-endpoint", help="S3-compatible endpoint URL; keys from S3_ACCESS_KEY/S3_SECRET_KEY")
        sp.add_argument("--s3-bucket", default="sop")
        sp.add_argument("--s3-prefix", default="", help="key prefix of the dataset in the bucket")

    e = sub.add_parser("export", help="export rotated Telegraf archives (sop_l0/sop_l1 JSON lines) to a dataset")
    e.add_argument("input_dir", type=pathlib.Path)
    e.add_argument("--dataset", type=pathlib.Path, required=True)
    e.add_argument("--metadata", type=pathlib.Path, required=True, help="sop-metadata.json template (with the l1 block)")
    e.add_argument("--watch", type=float, default=0, help="repeat every N seconds (0: once)")
    e.add_argument("--keep-inputs", action="store_true", help="do not delete exported archives")
    s3_args(e)

    c = sub.add_parser("convert", help="convert L0 JSON-lines rows (e.g. sfs-simulator output) to a dataset")
    c.add_argument("inputs", type=pathlib.Path, nargs="+")
    c.add_argument("--dataset", type=pathlib.Path, required=True)
    c.add_argument("--metadata", type=pathlib.Path, required=True)
    c.add_argument("--l1-cutoff-hz", type=float, help="also compute L1 with the reference tracker")
    s3_args(c)

    v = sub.add_parser("verify", help="check checksums, schemas and metadata of a dataset")
    v.add_argument("dataset", type=pathlib.Path)

    args = p.parse_args(argv)
    logging.basicConfig(level=logging.INFO, format="%(asctime)s %(levelname)s %(message)s")

    if args.cmd == "export":
        ex.watch(args.input_dir, args.dataset, args.metadata, every_s=args.watch, s3=_s3(args), keep_inputs=args.keep_inputs)
        return 0
    if args.cmd == "convert":
        ex.export_files(args.inputs, args.dataset, json.loads(args.metadata.read_text()),
                        recompute_l1_cutoff_hz=args.l1_cutoff_hz, s3=_s3(args))
        return 0
    if args.cmd == "verify":
        return verify(args.dataset)
    return 2


def verify(root: pathlib.Path) -> int:
    import pyarrow.parquet as pq

    problems = []
    bad = ds.verify_checksums(root)
    problems += [f"checksum mismatch: {b}" for b in bad]
    meta = json.loads((root / "sop-metadata.json").read_text())
    try:
        import jsonschema

        schema_path = pathlib.Path(__file__).resolve().parents[3] / "spec" / "v0.1" / "sop-metadata.schema.json"
        if schema_path.exists():
            jsonschema.validate(meta, json.loads(schema_path.read_text()))
    except ImportError:
        pass
    except Exception as err:  # jsonschema.ValidationError
        problems.append(f"sop-metadata.json: {err.message if hasattr(err, 'message') else err}")
    for level, schema in (("L0", ds.L0_SCHEMA), ("L1", ds.L1_SCHEMA)):
        for f in sorted((root / level).rglob("*.parquet")) if (root / level).exists() else []:
            got = pq.read_schema(f)
            if not got.remove_metadata().equals(schema, check_metadata=False):
                problems.append(f"{f.relative_to(root)}: schema differs from spec")
            if level == "L1" and b"sfs.algorithm" not in (got.metadata or {}):
                problems.append(f"{f.relative_to(root)}: missing provenance metadata")
    for msg in problems:
        print(msg, file=sys.stderr)
    print("OK" if not problems else f"{len(problems)} problem(s)")
    return 1 if problems else 0


if __name__ == "__main__":
    sys.exit(main())
