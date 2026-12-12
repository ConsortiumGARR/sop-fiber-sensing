---
title: SOP Fiber Sensing
---

# SOP Fiber Sensing

Every coherent optical transceiver already measures how the fiber turns the
polarization of light: it has to, to separate the two polarization-multiplexed
data streams. Mechanical stress on the fiber (a vibration, a bend, a footstep on
a duct, wind on an aerial cable) changes that rotation within milliseconds. **SOP
Fiber Sensing** turns this by-product of data transmission into an open,
documented sensing method:

- an open **data specification** for state-of-polarization data: raw Jones
  matrices (L0) and the rotation vector derived from them (L1), with physical
  conventions, metadata and provenance;
- a **reference algorithm**, `su2-highpass/1`, described mathematically and
  checked by conformance test vectors;
- **implementations** in Go and Python that pass the vectors, a YANG model to
  stream the samples over gNMI, a Telegraf processor, a fiber simulator and a
  FAIR Parquet/RO-Crate exporter;
- an **example stack** that runs end to end on a laptop, with live and archived
  views in Grafana.

```mermaid
flowchart LR
  dev["Transceiver or simulator<br/>(gNMI, YANG sop-fiber-sensing)"] --> tg["Telegraf<br/>inputs.gnmi + sop_tracker"]
  tg -- "sop_live (websocket)" --> live["Grafana Live"]
  tg -- "sop_l0 / sop_l1 (JSON lines, ns)" --> exp["Exporter"]
  exp -- "Parquet L0/L1 + RO-Crate" --> s3[("S3 (RustFS)")]
  s3 --> arch["Grafana<br/>Parquet-S3 datasource"]
```

## Where to start

<div class="grid cards" markdown>

- **Understand the method.** Read the theory, from
  [the fiber as a birefringent element](theory/birefringence.md) to
  [the rotation vector](theory/rotation-vector.md), with interactive figures.
- **Use the format.** The [specification](specification/v0.1.md) defines L0, L1,
  conventions and metadata. A [synthetic dataset](https://github.com/ConsortiumGARR/sop-fiber-sensing/tree/main/datasets)
  shows them in practice.
- **Run it.** The [example stack](getting-started/stack.md) starts with one
  `docker compose up`.
- **Bring your own device.** Stream Jones matrices over gNMI and point the
  [Telegraf processor](getting-started/telegraf.md) at them, then check your
  output with the [conformance vectors](getting-started/conformance.md).

</div>

## Why a shared format

SOP sensing results are hard to compare today: every group records different
quantities, with different sign conventions, in different frames, at different
filter settings. A common, versioned format with an exactly specified reference
algorithm lets datasets from different links, vendors and laboratories be read
by the same tools, and lets anyone recompute derived quantities from the raw
samples.
