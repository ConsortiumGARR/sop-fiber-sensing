# SOP Fiber Sensing

Coherent optical transceivers already measure how the fiber rotates the
polarization of light, because they need it to demultiplex the two polarizations.
Mechanical stress on the fiber changes that rotation. This repository turns that
measurement into an open, documented sensing method.

**Documentation:** <https://consortiumgarr.github.io/sop-fiber-sensing/>

| Directory | Content | License |
|---|---|---|
| [`docs/specification/`](docs/specification/v0.1.md) | SOP Fiber Sensing Data Specification v0.1: L0 Jones matrices, L1 rotation vectors, conventions, metadata | CC-BY-4.0 |
| [`spec/`](spec/v0.1/) | JSON Schema for dataset metadata | CC-BY-4.0 |
| [`yang/`](yang/) | YANG model to stream batched Jones-matrix samples over gNMI (augments OpenConfig) | Apache-2.0 |
| [`tracker/`](tracker/) | Go reference implementation of `su2-highpass/1` | Apache-2.0 |
| [`python/`](python/) | Python package `sopfibersensing`: tracker, Parquet I/O, FAIR exporter, CLI | Apache-2.0 |
| [`simulator/`](simulator/) | Fiber-link simulator and gNMI server | Apache-2.0 |
| [`telegraf/`](telegraf/) | Telegraf processor (`execd` shim) running the tracker | Apache-2.0 |
| [`deploy/`](deploy/) | Example stack: simulator, Telegraf, exporter, RustFS, Grafana | Apache-2.0 |
| [`testvectors/`](testvectors/) | Conformance vectors and their independent generator | CC0-1.0 |
| [`datasets/`](datasets/) | Synthetic example dataset | CC0-1.0 |
| [`docs/`](docs/) | Website sources | CC-BY-4.0 |

## Quick start

Run the whole chain on one machine with Docker Compose:

```bash
cd deploy
cp .env.example .env        # change the passwords
docker compose up -d --build
```

Then open Grafana at <http://localhost:17300>. See
[Example stack](https://consortiumgarr.github.io/sop-fiber-sensing/getting-started/stack/).

Read the example dataset in Python:

```bash
pip install "sop-fiber-sensing @ git+https://github.com/ConsortiumGARR/sop-fiber-sensing#subdirectory=python"
```

```python
from sopfibersensing import dataset as ds
l1 = ds.read_level("datasets/synthetic-example", "L1")
```

## Development

`make check` runs what CI runs: Go format, vet and tests for the three modules,
the Python tests, the reproducibility check of the test vectors, and a strict
build of the website. It needs Go ≥ 1.26 (the tracker module alone needs 1.24), [uv](https://docs.astral.sh/uv/) and
[Zensical](https://zensical.org/).

## Funding

This work is funded by the European Union under the Horizon Europe project
[SENSEI](https://senseiproject.eu/) (Smart European Networks for Sensing the
Environment and Internet quality), grant agreement No 
[101189545](https://cordis.europa.eu/project/id/101189545). Views and opinions
expressed are however those of the authors only and do not necessarily reflect
those of the European Union. Neither the European Union nor the granting
authority can be held responsible for them.

## Citing

See [`CITATION.cff`](CITATION.cff). Each release is archived on Zenodo.

## License

Code is under the [Apache License 2.0](LICENSE). Specification, documentation and
figures are under [CC BY 4.0](LICENSES/CC-BY-4.0.txt). Test vectors and the
synthetic dataset are dedicated to the public domain under
[CC0 1.0](LICENSES/CC0-1.0.txt). See [`NOTICE`](NOTICE).

Copyright © 2026 Consortium GARR.
