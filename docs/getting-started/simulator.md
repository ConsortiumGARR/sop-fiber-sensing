---
title: Simulator
---

# Simulator

`sfs-simulator` models a fiber link as a chain of randomly oriented birefringent
sections whose orientation drifts slowly, adds localized perturbations at chosen
points, receiver PDL, a random common phase and estimation noise, and samples the
forward Jones matrix of every subcarrier.

```bash
cd simulator
go build ./cmd/sfs-simulator
./sfs-simulator serve -scenario scenario.example.yaml -listen :57400     # gNMI, real time
./sfs-simulator generate -scenario scenario.example.yaml -duration 10m -out l0.jsonl.gz
```

`serve` streams batches of samples over gNMI with the `sop-fiber-sensing` YANG
model. `generate` writes L0 rows as JSON lines as fast as possible.

## Scenario

```yaml
sample_rate_hz: 200
update_interval_s: 0.5
sources:
  - id: sim-node-a
    channels:
      - {name: channel-1, subcarriers: 4}
fiber:
  sections: 60
  dgd_ps: 2.0
  drift_rad_per_sqrt_s: 0.002
  noise_sigma: 0.005
  perturbations:
    - {type: tap, at_s: 20, period_s: 120, position: 0.4, amplitude_rad: 1.2, width_s: 0.08, angle_deg: 30}
```

Perturbation types: `tap` (Gaussian pulse), `vibration` (sine under a smooth
envelope), `bend` and `twist` (smooth on/off). `position` is the fraction of the
link from the transmitter, `amplitude_rad` the peak retardance, `angle_deg` the
direction of the transverse stress. A single perturbation rotates the SOP by
exactly its retardance, wherever it is: the simulator tests this.
