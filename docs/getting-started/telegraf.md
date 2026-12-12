---
title: Telegraf processor
---

# Telegraf processor

`sfs-telegraf-tracker` runs algorithm `su2-highpass/1` inside Telegraf as an
external processor (`processors.execd`). It reads Jones samples from
`inputs.gnmi`, and emits, for each sample, at the **sample time**:

| Measurement | Tags | Fields |
|---|---|---|
| `sop_l0` | `source`, `channel`, `subcarrier` | `jones_xx_re` … `jones_yy_im`, `timestamp_fallback` |
| `sop_l1` | `source`, `channel`, `subcarrier` | `qc`, `pdl_db`, `omega_s1_rad`, `omega_s2_rad`, `omega_s3_rad` |
| `sop_live` | `source`, `channel` | subcarrier mean of Ω, `theta_rad`, `subcarriers` |

One process handles all streams in arrival order. It needs about 300 ns per
sample.

## Configuration

```toml
[[processors.execd]]
  namepass = ["sop"]
  command = ["/usr/local/bin/sfs-telegraf-tracker", "-config", "/etc/telegraf/sop_tracker.conf"]
```

`sop_tracker.conf`:

```toml
[[processors.sop_tracker]]
  cutoff_hz = 0.001
  # emit = ["l0", "l1", "live"]
```

## Devices with another data layout

The defaults match the `sop-fiber-sensing` YANG model as Telegraf decodes it:
the channel in tag `name`, the subcarrier in tag `subcarrier`, the sample time in tag
`timestamp` and the elements in fields ending in `jones_matrix/xx_re` and so on.
For a device that exposes Jones matrices elsewhere, map them:

```toml
[[processors.sop_tracker]]
  cutoff_hz = 0.001
  measurements = ["my_subscription"]
  channel_tag = "component_name"
  subcarrier_tag = "band"
  timestamp_tag = "sample_time"         # tag or field, ns since epoch
  jones_fields = ["m11_re", "m11_im", "m12_re", "m12_im", "m21_re", "m21_im", "m22_re", "m22_im"]
```

The mapped values must already follow the conventions of the
[specification](../specification/v0.1.md#2-conventions): forward matrix, row-major,
$e^{+i\omega t}$. If a device has no per-sample time, the metric time is used and
the sample is flagged `timestamp_fallback` (L1 `qc = 5`).

## Build

```bash
cd telegraf
go build -o sfs-telegraf-tracker ./cmd/sfs-telegraf-tracker
```

or use the image built by `deploy/docker/telegraf.Dockerfile`.
