---
title: 3. The rotation vector
---

# 3. The rotation vector

The receiver gives a Jones matrix $J(t)$ per subcarrier, many times per second
([chapter 2](jones-matrix.md)). The fiber turns the Poincaré sphere
([chapter 1](birefringence.md)). This chapter shows how the reference algorithm of
the [specification](../specification/v0.1.md#5-reference-algorithm) turns each $J$
into one vector, $\boldsymbol{\Omega}$, that tells **by how much, about which
axis and in which sense** the SOP has rotated with respect to a slowly moving
reference.

## From J to a rotation

**Unitary part.** The polar decomposition $J = U P$ splits $J$ into a unitary
$U$ and a positive Hermitian $P$ that carries the PDL. For a $2\times2$ matrix
$U = J\,(J^HJ)^{-1/2}$ has a closed form, so no iterative SVD is needed.

**Into SU(2).** Dividing by $\sqrt{\det U}$ removes the common phase:
$U_{now} = U/\sqrt{\det U}$ has determinant 1. The square root leaves a sign
ambiguity: $U_{now}$ and $-U_{now}$ are the same physical rotation of the sphere.
The algorithm picks the sign closest to the reference, the one with
$\mathrm{Re}\,\mathrm{Tr}(U_{now}U_{ref}^H) \ge 0$, so that the result does not jump by
$2\pi$.

**Relative rotation.** With a reference $U_{ref}$ (next section),

$$
D = U_{now}\,U_{ref}^H .
$$

For any launched polarization $\mathbf{e}$, the field now is $U_{now}\mathbf{e} =
D\,(U_{ref}\mathbf{e})$: $D$ takes **every** output state of the reference to the
corresponding state now. It is the same for all launches, so the transmitter's
polarization does not need to be known.

## From SU(2) to the rotation vector

Every $D \in SU(2)$ can be written as

$$
D = \cos\frac{\theta}{2}\, I + i\,\sin\frac{\theta}{2}\,\left(n_1\sigma_z + n_2\sigma_x - n_3\sigma_y\right),
$$

with $\hat{\mathbf{n}} = (n_1, n_2, n_3)$ a unit vector and $\theta \in [0, \pi]$. The
combination of Pauli matrices follows from the Stokes definitions
($S_1 = \mathbf{E}^H\sigma_z\mathbf{E}$, $S_2 = \mathbf{E}^H\sigma_x\mathbf{E}$,
$S_3 = -\mathbf{E}^H\sigma_y\mathbf{E}$). With this form, the Stokes vectors of fields
transformed by $D$ are rotated by $R(\boldsymbol{\Omega})$, the rotation by angle
$\theta$ about $\hat{\mathbf{n}}$:

$$
\boxed{\;\boldsymbol{\Omega} = \theta\,\hat{\mathbf{n}},\qquad
\hat{\mathbf{s}}_{now} = \hat{\mathbf{s}}_{ref}\cos\theta + (\hat{\mathbf{n}}\times\hat{\mathbf{s}}_{ref})\sin\theta + \hat{\mathbf{n}}\,(\hat{\mathbf{n}}\cdot\hat{\mathbf{s}}_{ref})(1-\cos\theta)\;}
$$

The three numbers `omega_s1_rad`, `omega_s2_rad`, `omega_s3_rad` of L1 are the
components of $\boldsymbol{\Omega}$:

- **direction**: $\hat{\mathbf{n}} = \boldsymbol{\Omega}/|\boldsymbol{\Omega}|$, the axis of the rotation on the Poincaré sphere;
- **sense**: right-handed about $\hat{\mathbf{n}}$. With the thumb along $\hat{\mathbf{n}}$, the fingers show which way the SOP moves;
- **angle**: $\theta = |\boldsymbol{\Omega}|$.

To get the instantaneous SOP from the reference SOP, rotate the reference SOP by
$\theta$ about $\hat{\mathbf{n}}$ with the right-hand rule. Try it:

<div class="sfs-widget" data-widget="rotation-explorer"></div>

The figure also shows $D$ computed from $\boldsymbol{\Omega}$, and $\boldsymbol{\Omega}$ computed back from
$D$ with the formulas of the specification
([§5.6](../specification/v0.1.md#56-rotation)). Notice that the arc from
$\hat{\mathbf{s}}_{ref}$ to $\hat{\mathbf{s}}_{now}$ is a circle about $\hat{\mathbf{n}}$, not the
shortest path, and that a SOP lying on the axis does not move at all: this is why
a single SOP cannot reveal the rotation, but $J$, which describes all SOPs at
once, can.

For small angles $R(\boldsymbol{\Omega}) \approx I + [\boldsymbol{\Omega}]_\times$: the components are
simply the small rotations about $s_1$ (H/V linear), $s_2$ (±45° linear) and $s_3$
(circular).

## Which frame is the axis in?

$\hat{\mathbf{n}}$ is expressed in the Stokes frame **at the receiver**. A squeeze at some
point of the link is a rotation $\Delta$ with a linear axis (on the equator) in the
frame of that point. The receiver sees it through the rest of the link $B$, as
$B\,\Delta\,B^H$ ([chapter 1](birefringence.md#a-long-fiber)): the axis is turned
by $B$, the angle is not.

<div class="sfs-widget" data-widget="frame-effect"></div>

In practice:

- **$\theta$ is the robust quantity.** It measures the retardance change of the
  perturbation, independent of where it is and of the state of the rest of the
  fiber. A single localized squeeze of retardance $\varphi$ gives $\theta = \varphi$.
- **$\hat{\mathbf{n}}$ is repeatable only while the rest of the link is still.** It
  identifies the *type* of perturbation consistently over a short time (two
  successive vibrations of the same point have the same axis) but its absolute
  value does not tell linear from circular birefringence at the source.
- Several perturbations at different points compose as non-commuting rotations,
  not as a sum of angles.

## The high-pass reference

The reference $U_{ref}$ is not fixed: it follows $U_{now}$ through a first-order
low-pass filter on $SU(2)$. At each sample, with $\Delta t$ the time since the
previous sample and $f_c$ the corner frequency,

$$
\alpha = 1 - e^{-2\pi f_c \Delta t}, \qquad
U_{ref} \leftarrow \frac{(1-\alpha)\,U_{ref} + \alpha\,U_{now}}{\|\cdot\|}
$$

(normalized linear interpolation of unit quaternions, specification
[§5.7](../specification/v0.1.md#57-reference-update)). The filter uses the real
time between samples, so gaps and jitter are handled exactly; after a gap longer
than $\ln(100)/(2\pi f_c)$, about 73 s at 0.01 Hz, the reference restarts.

The effect is a **high-pass filter on the rotation**: the slow thermal drift moves
into the reference and $\boldsymbol{\Omega}$ shows only what changes faster than about
$f_c$, with time constant $\tau = 1/(2\pi f_c)$, 16 s at 0.01 Hz. A sustained
stress first appears in full and then fades into the reference. The figure runs
the reference algorithm itself:

<div class="sfs-widget" data-widget="high-pass"></div>

## Limits and sanity checks

- **Range.** $\theta \le \pi$ by construction. A retardance change larger than $\pi$
  wraps and looks smaller. Values near $\pi$, or jumps of that size between
  consecutive samples, mean a very fast large rotation or a problem in the data:
  check the `qc` column.
- **Noise floor.** On a quiet link each subcarrier shows a few tens of milliradians of
  white estimation noise from sample to sample. The mean over $N$ subcarriers lowers it
  by about $\sqrt{N}$.
- **Not an absolute stress.** $\boldsymbol{\Omega}$ measures changes on time scales shorter
  than $1/f_c$. Changing $f_c$ changes the values; L1 therefore records it as
  provenance, and anyone can recompute L1 from L0 with another $f_c$.
- **Calibration check.** Tapping or bending the fiber must produce an excursion
  well above the noise floor, growing with the applied stress while $\theta \ll \pi$.

## Reading L1 in Python

```python
import numpy as np
from sopfibersensing import dataset as ds

l1 = ds.read_level("datasets/synthetic-example", "L1").to_pandas()
ok = l1[l1.qc == 0]
omega = ok[["omega_s1_rad", "omega_s2_rad", "omega_s3_rad"]].to_numpy()
theta = np.linalg.norm(omega, axis=1)          # angle
axis = omega / theta[:, None]                  # direction (receiver frame)
```

[Chapter 4](measured-event.md) shows what a real perturbation looks like.
