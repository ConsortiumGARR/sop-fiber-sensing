---
title: 4. A measured event
---

# 4. A measured event

The previous chapters used simulations. This one shows a real measurement on a
laboratory fiber link, seen by two optical channels (two wavelengths) that share
the fiber. For about two minutes the fiber was stressed by hand in three ways:

1. **flicks**: the fiber was flicked with a finger, a short impulse that sets
   it vibrating;
2. **pinches**: the fiber was squeezed between two fingers, a local lateral
   pressure that adds birefringence where it is applied (chapter 1);
3. **pulsed bends**: the fiber was bent and released repeatedly, which adds
   bend-induced birefringence for as long as the bend is held.

The data are anonymized: only the rotation angle $\theta = |\boldsymbol{\Omega}|$
is shown, as the mean over the subcarriers of each channel and over bins of 0.1 s, with time counted
from the start of the stress. The reference algorithm ran with $f_c = 0.01$ Hz.

<div class="sfs-widget" data-widget="measured-event" data-src="../../assets/data/measured-event.json"></div>

## What to look for

- **Before the stress** the angle stays at the noise floor, around a hundredth of
  a radian: the slow drift of the link is inside the reference.
- **During the stress** (0 to about 120 s) the angle rises by two orders of
  magnitude and reaches values close to $\pi$. Near $\pi$ the angle wraps
  ([chapter 3](rotation-vector.md#limits-and-sanity-checks)), so the true
  retardance change may be larger than what is shown.
- **Both channels react at the same instants.** The rotation is a property of
  the fiber, not of the transceiver, and every wavelength on the fiber is a
  sensor.
- **The two curves differ in size.** For a single localized perturbation the
  angle would be almost the same at both wavelengths
  ([chapter 1](birefringence.md#a-long-fiber)). Differences point to a stress
  spread along the fiber, whose pieces compose differently at different
  wavelengths, and to the subcarrier average: averaging rotation vectors whose axes are
  not identical shortens the mean vector.
- **After the stress** the angle does not drop to zero at once. The reference had
  partly followed the stressed state; when the fiber relaxes, the difference
  shows up again and fades with the time constant $1/(2\pi f_c) \approx 16$ s,
  exactly as in the high-pass figure of chapter 3 with a sustained squeeze.

## Reproducing the analysis

The same processing applies to any dataset that follows the specification. With
the synthetic example in this repository:

```python
import numpy as np
from sopfibersensing import dataset as ds

l1 = ds.read_level("datasets/synthetic-example", "L1").to_pandas()
l1 = l1[(l1.qc == 0) & (l1.channel == "channel-1")]
mean = l1.groupby("timestamp_ns")[["omega_s1_rad", "omega_s2_rad", "omega_s3_rad"]].mean()
theta = np.linalg.norm(mean.to_numpy(), axis=1)     # subcarrier-mean angle, as above
```
