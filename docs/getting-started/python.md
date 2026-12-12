---
title: Python package
---

# Python package

`sopfibersensing` is the Python reference implementation: the tracker, Parquet
I/O following the specification, the exporter and helpers for analysis.

```bash
pip install "git+https://github.com/ConsortiumGARR/sop-fiber-sensing.git#subdirectory=python"
```

## Read a dataset

```python
from sopfibersensing import dataset as ds

l0 = ds.read_level("datasets/synthetic-example", "L0")   # pyarrow.Table
l1 = ds.read_level("datasets/synthetic-example", "L1")
df = l1.to_pandas()                                       # timestamps keep ns precision
```

`timestamp_ns` is a UTC timestamp with nanosecond resolution. Without pandas,
`pyarrow` cannot turn it into Python `datetime` objects (which stop at
microseconds); use `table["timestamp_ns"].cast("int64")` to get the integers.

## Recompute L1 with another cutoff

```python
l1_fast = ds.l1_from_l0(l0, cutoff_hz=0.5)
```

## Polarization helpers

```python
import numpy as np
from sopfibersensing import output_stokes, rotation_vector, su2_from_rotation_vector, polar_su2
from sopfibersensing.polarization import jones_from_columns

J = jones_from_columns(l0.slice(0, 1000).to_pydict())
s = output_stokes(J, launch="x")           # Stokes vectors of the output SOP
D = su2_from_rotation_vector([0, 0, 0.5])  # rotation by 0.5 rad about s3
```

## Command line

```bash
sop-fiber-sensing convert rows.jsonl.gz --dataset out/ --metadata sop-metadata.json --l1-cutoff-hz 0.001
sop-fiber-sensing export /var/lib/sfs/archive --dataset out/ --metadata sop-metadata.json --watch 60 \
    --s3-endpoint http://localhost:9000 --s3-bucket sop --s3-prefix my-dataset
sop-fiber-sensing verify out/
```
