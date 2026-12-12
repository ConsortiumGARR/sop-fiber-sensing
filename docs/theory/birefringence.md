---
title: 1. The fiber as a birefringent element
---

# 1. The fiber as a birefringent element

A standard single-mode fiber guides two modes with orthogonal polarizations. In a
perfectly round, unstressed fiber they travel at the same speed and the state of
polarization (SOP) of the light does not change along the fiber. A real fiber is
never perfect: the two modes see slightly different refractive indices $n_x$ and
$n_y$. This is **birefringence**, and mechanical stress changes it.

## Propagation modes: round core and oval core

A single-mode fiber guides one spatial mode, the fundamental **HE$_{11}$** mode
(LP$_{01}$ in the weakly guiding approximation). Its field is almost transverse
and close to a Gaussian across the core, and it exists in **two orthogonal
polarizations**, along $x$ and along $y$. Each travels as
$\mathbf{E}(x, y)\, e^{i(\omega t - \beta z)}$ with its own propagation constant
$\beta = 2\pi n_\mathrm{eff}/\lambda$, where $n_\mathrm{eff}$ is the effective index
of the mode.

**Perfect fiber.** If the core is perfectly round and the glass is free of stress,
the fiber looks the same after any rotation about its axis. The $x$ and $y$ modes
are then equivalent and have the same propagation constant, $\beta_x = \beta_y$:
they are **degenerate**. Any combination of them is again a mode, so light of any
polarization keeps its SOP along the whole fiber. The degeneracy is also fragile:
because the two modes travel in step, even a tiny perturbation couples them
efficiently and changes the SOP.

**Oval core.** If the core is an ellipse with semi-axes $a > b$, the symmetry is
broken. The two modes are polarized along the axes of the ellipse, and the one
polarized along the major axis has the larger effective index: $\beta_x > \beta_y$.
The fiber is birefringent, with

$$
B = n_{\mathrm{eff},x} - n_{\mathrm{eff},y}, \qquad
\Delta\beta = \beta_x - \beta_y = \frac{2\pi}{\lambda} B, \qquad
L_B = \frac{2\pi}{\Delta\beta} = \frac{\lambda}{B} .
$$

For a small ellipticity $B$ grows roughly as the square of the ellipticity. Light
launched along one axis excites a single mode and keeps its polarization. Light
launched at an angle $\psi$ excites both modes, which accumulate the phase
difference $\Delta\beta\, z$. Removing the common phase,

$$
\mathbf{E}(z) \propto \begin{pmatrix} e^{-i\Delta\beta z/2} & 0 \\ 0 & e^{+i\Delta\beta z/2} \end{pmatrix}
\begin{pmatrix} \cos\psi \\ \sin\psi \end{pmatrix} ,
$$

so the SOP goes from linear to elliptical, circular, elliptical again, linear at
$-\psi$, and repeats after one **beat length** $L_B$. This is the retarder of the
[next sections](#a-birefringent-element-is-a-rotation-of-the-sphere) with
retardance $\varphi = \Delta\beta\, z$.

<div class="sfs-widget" data-widget="fiber-modes"></div>

In the figure, the top row shows the transverse electric field of the two
HE$_{11}$ modes over the cross-section (cladding in grey, core in blue). The
bottom row shows the polarization ellipse along 20 mm of fiber; the short arrow
gives the sense of rotation of the field. The sphere shows the same SOP on the
Poincaré sphere from $z = 0$ to 20 mm: it turns on a circle about the $s_1$ axis,
where the two modes sit, by the retardance $\Delta\beta\, z$. The values of $B$ are illustrative, of
the order of fibers made on purpose with an elliptical core. A standard telecom
fiber is much closer to round: its residual $B$ is of order $10^{-7}$, with beat
lengths of meters to tens of meters, and it changes along the fiber. Fibers that
are designed to **maintain** polarization (PM fibers) use an elliptical core or
stress rods to reach $B \approx 10^{-4}$ or more, with beat lengths of a few
millimeters, so that small perturbations can no longer couple the two modes.

## Polarization and the Poincaré sphere

The transverse electric field of a monochromatic wave is described by the
**Jones vector** $\mathbf{E} = (E_x, E_y)^T$, two complex amplitudes. Its overall
power and phase do not matter for the polarization. What is left is described by
the normalized **Stokes vector**:

$$
\hat{\mathbf{s}} = \frac{1}{S_0}\begin{pmatrix} |E_x|^2 - |E_y|^2 \\ 2\,\mathrm{Re}(E_x^* E_y) \\ -2\,\mathrm{Im}(E_x^* E_y) \end{pmatrix},
\qquad S_0 = |E_x|^2 + |E_y|^2 .
$$

Every fully polarized state is a point on the unit sphere, the **Poincaré
sphere**. Horizontal and vertical linear polarization sit at $\pm s_1$, linear
polarization at ±45° at $\pm s_2$, and right and left circular polarization at
$\pm s_3$. The sign of $s_3$ depends on the convention for the time dependence;
this site and the [specification](../specification/v0.1.md#22-stokes-parameters-and-poincare-axes)
use $e^{+i\omega t}$, the engineering convention.

## A birefringent element is a rotation of the sphere

A short piece of fiber with linear birefringence $\Delta n = n_x - n_y$ and length
$L$ delays one polarization with respect to the other by the **retardance**

$$
\varphi = \frac{2\pi}{\lambda}\,\Delta n\, L .
$$

In Jones calculus the piece is the matrix $\mathrm{diag}(e^{-i\varphi/2}, e^{+i\varphi/2})$
in the frame of its axes. On the Poincaré sphere its effect is simple: it
**rotates every SOP by the angle $\varphi$ about the axis that represents its
slow (or fast) polarization**. A linear birefringence has its axis on the equator
(the $s_1$–$s_2$ plane), at twice the angle of the fiber axes. A circular
birefringence, caused for example by twist, has its axis on $s_3$.

Lossless optical elements are unitary $2\times 2$ matrices. Up to a common phase
they form the group $SU(2)$, and $SU(2)$ acts on the Poincaré sphere exactly as the
rotation group $SO(3)$. A whole fiber is a chain of many such elements, so it is
also a single rotation of the sphere, whose axis and angle change with time as the
fiber is disturbed. [Chapter 3](rotation-vector.md) uses exactly this property.

## Where the birefringence comes from

- **Core ellipticity and frozen-in stress** from manufacturing. It is fixed, and
  modern fibers keep it small.
- **Bending** compresses the inside of the bend and stretches the outside. This
  creates a linear birefringence in the plane of the bend, of order
  $\Delta n \approx 0.13\,(r/R)^2$ for silica, with $r$ the cladding radius and $R$
  the bend radius.[^ulrich80]
- **Lateral load** (squeezing the fiber between two surfaces, a cable clamp, a
  footstep on a duct) creates a linear birefringence along the load direction.
- **Twist** creates circular birefringence $\alpha = g\,\tau$, where $\tau$ is the
  twist rate in rad/m and $g \approx 0.14$–$0.16$ for silica.[^ulrich79]

The common mechanism of the stress-induced terms is the **photo-elastic effect**:

$$
\Delta n = C\,(\sigma_x - \sigma_y), \qquad C \approx 3.5\times 10^{-12}\ \mathrm{Pa}^{-1}\ \text{for silica},
$$

where $\sigma_x - \sigma_y$ is the difference of the transverse stresses.

!!! example "Order of magnitude"
    A transverse stress difference of 1 MPa over 1 cm of fiber at
    $\lambda = 1550$ nm gives $\Delta n = 3.5\times10^{-6}$ and a retardance
    $\varphi = 2\pi \cdot 3.5\times 10^{-6} \cdot 0.01 / 1.55\times10^{-6} \approx 0.14$ rad.
    Small, but well above the noise of the estimate a coherent receiver produces
    ([chapter 2](jones-matrix.md)).

## What does not rotate the SOP

The photo-elastic response is linear in the **difference** of the transverse
stresses. Anything that acts on both polarizations equally changes the phase of
the light but not its polarization:

- purely axial strain (stretching the fiber),
- isotropic pressure,
- uniform temperature changes.

Temperature still matters indirectly: it slowly changes the residual
birefringence of every section of a long link, so the SOP at the receiver drifts
over minutes and hours. Fiber sensing based on SOP therefore looks at **changes
faster than this drift**, as [chapter 3](rotation-vector.md#the-high-pass-reference) explains.

## A long fiber

A deployed link is kilometers long: thousands of sections with random residual
birefringence and random orientation. Its Jones matrix $J$ is the product of
the matrices of all sections. Two consequences follow:

1. The output SOP for a given input SOP is effectively random, and it drifts.
   There is no fixed relation between the lab frame of a perturbation and what
   the receiver sees.
2. A perturbation at one point, with retardance $\varphi$, multiplies $J$ by a
   rotation $\Delta$ between the section before it ($A$) and the section after it
   ($B$): $J' = B\,\Delta\,A$. The receiver sees the rotation $B\,\Delta\,B^H$:
   **the same angle $\varphi$**, about an axis rotated by $B$. The angle of a
   localized perturbation is therefore observable from the far end of the link,
   while its direction is not, unless $B$ is known.

The frequency dependence of the section matrices produces polarization-mode
dispersion (PMD). A coherent receiver compensates it, and different frequency
bands of the signal see slightly different $J$. [Chapter 2](jones-matrix.md) shows
how this gives several independent estimates, the **subcarriers**.

[^ulrich80]: R. Ulrich, S. C. Rashleigh, W. Eickhoff, "Bending-induced birefringence in single-mode fibers," *Optics Letters* 5, 273–275 (1980).
[^ulrich79]: R. Ulrich, A. Simon, "Polarization optics of twisted single-mode fibers," *Applied Optics* 18, 2241–2251 (1979).
