---
title: Example stack
---

# Example stack

The stack in [`deploy/`](https://github.com/ConsortiumGARR/sop-fiber-sensing/tree/main/deploy)
runs the whole chain on one machine, fed by the simulator instead of a real
transceiver:

| Service | Role |
|---|---|
| `simulator` | Fiber link with periodic tap, vibration, bend and twist; gNMI server on the `sop-fiber-sensing` YANG model |
| `telegraf` | `inputs.gnmi` → `sop_tracker` (execd) → Grafana Live (websocket) and JSON-lines archive |
| `exporter` | Turns closed archives into a conforming Parquet dataset every minute and uploads it to S3 |
| `rustfs` | S3-compatible object storage |
| `grafana` | Live dashboard (Grafana Live) and archive dashboard (Parquet-S3-Datasource) |

## Run

Requirements: Docker with Compose v2.

```bash
git clone https://github.com/ConsortiumGARR/sop-fiber-sensing.git
cd sop-fiber-sensing/deploy
cp .env.example .env        # change the passwords
docker compose up -d --build
```

Open Grafana at <http://localhost:17300> (user `admin`, password from `.env`). The
**SOP live** dashboard shows the subcarrier-mean rotation angle and vector of each
channel as they arrive. The simulated perturbations repeat every two minutes.

Telegraf rotates its archives every 10 minutes. About a minute later the
exporter has written them to `deploy/data/dataset/` and to the bucket, and the
**SOP archive** dashboard can read them: pick a part and set the time range to
the 10 minutes before the Unix time at the end of its name. The RustFS console is
at <http://localhost:17301/rustfs/console/>.

!!! note "Limits of the archive dashboard"
    The Parquet-S3 datasource reads one file per query. Its SQL selects, filters
    and groups columns but has no arithmetic, and it substitutes dashboard
    variables only in the file path. The archive dashboard therefore shows Ω,
    PDL and quality codes for fixed channels and subcarrier 0, but not θ. For analysis,
    read the dataset with the [Python package](python.md), DuckDB or any Parquet
    reader.

## Configuration

- `deploy/simulator/scenario.yaml`: links, subcarriers, sample rate, perturbations.
- `deploy/telegraf/telegraf.conf`: gNMI targets and outputs. Add your devices
  to `inputs.gnmi`; see [Telegraf processor](telegraf.md) for other data layouts.
- `deploy/telegraf/sop_tracker.conf`: `cutoff_hz` of the tracker.
- `deploy/exporter/sop-metadata.json`: dataset metadata. Its `l1.cutoff_hz` must
  match the tracker.
- `.env`: passwords, `GRAFANA_PORT`, `RUSTFS_CONSOLE_PORT`, `HOST_UID`/`HOST_GID`
  (the user that owns `deploy/data/`).

## Sizing

With the default scenario (2 channels × 4 subcarriers × 200 samples/s = 1600 samples/s),
Telegraf uses about a quarter of a CPU core, mostly to decode gNMI and encode JSON;
the tracker itself needs about 300 ns per sample. The uncompressed JSON-lines
archive grows by about 2 GB per hour until the exporter converts it; the Parquet
dataset takes about 35 bytes per L0 row.

!!! note "Grafana Live authentication"
    The stack lets Telegraf push to Grafana Live with the admin credentials. In
    production create a service account with the Editor role and use
    `Authorization = "Bearer <token>"` in `outputs.websocket`.
