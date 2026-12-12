# Datasets

Everything in this directory is dedicated to the public domain under
[CC0 1.0](../LICENSES/CC0-1.0.txt). The data are synthetic.

## `synthetic-example/`

Two minutes of simulated data in the format of the
[SOP Fiber Sensing Data Specification v0.1](https://consortiumgarr.github.io/sop-fiber-sensing/specification/v0.1/):

- `L0/`: Jones-matrix samples, 2 channels × 4 subcarriers × 200 samples/s (192 000 rows);
- `L1/`: rotation vectors from the reference tracker (`su2-highpass/1`, cutoff 0.01 Hz);
- `sop-metadata.json`, `ro-crate-metadata.json`, `SHA256SUMS.txt`.

The simulated link has four perturbations: a tap at 20 s, a 7 Hz vibration from
50 s, a bend from 80 s and a twist from 100 s (details in `sop-metadata.json`).
It was produced with:

```bash
sfs-simulator generate -scenario simulator/scenario.example.yaml \
  -start 2026-01-15T12:00:00Z -duration 120s -out part-2026-01-15T12-00.jsonl.gz
sop-fiber-sensing convert part-2026-01-15T12-00.jsonl.gz \
  --dataset datasets/synthetic-example --metadata sop-metadata.json --l1-cutoff-hz 0.01
```

Check it with `sop-fiber-sensing verify datasets/synthetic-example`.
