---
title: 2. The Jones matrix of a coherent receiver
---

# 2. The Jones matrix of a coherent receiver

Long-haul and metro links carry polarization-multiplexed coherent signals: two
independent data streams, one on each polarization. The fiber mixes them
([chapter 1](birefringence.md)), and the receiver must unmix them, continuously,
because the mixing drifts. To do this the receiver keeps an estimate of the
polarization transfer of the link. That estimate is the measurement this project
builds on.

## From light to samples

A coherent receiver splits the incoming signal into two orthogonal
polarizations, beats each one with a local oscillator in a 90° optical hybrid,
and digitizes in-phase and quadrature components. Four analog-to-digital
converters thus deliver the received field $\mathbf{r}(t) = (r_x, r_y)^T$ as
complex samples, in the receiver's own polarization frame.

The transmitted symbols $\mathbf{s} = (s_x, s_y)^T$ reach the receiver as

$$
\mathbf{r}(f) = e^{i\phi(t)}\, J(f)\, \mathbf{s}(f) + \text{noise},
$$

where $J(f)$ is the Jones matrix of the whole path at frequency $f$: transmitter
optics, fiber, receiver optics. $\phi(t)$ is the carrier phase, which wanders
because the transmitter laser and the local oscillator are not locked.

## The MIMO equalizer estimates the inverse

The digital signal processor (DSP) first removes chromatic dispersion, which does
not depend on polarization. Then a **2×2 adaptive equalizer**, a "butterfly" of
four complex filters, mixes the two received streams back into the transmitted
ones:

$$
\hat{\mathbf{s}}(f) = W(f)\,\mathbf{r}(f).
$$

$W$ is adapted symbol by symbol to minimize an error measure, for example with the
constant-modulus algorithm or with decision-directed least mean squares. When the
equalizer has converged it inverts the channel, apart from the phase that carrier
recovery removes afterwards:

$$
W(f) \approx e^{-i\phi}\, J(f)^{-1}.
$$

So the receiver already holds an estimate of $J$: inverting the equalizer response
gives it, up to a common phase and scale. Some receivers also run a dedicated
estimator. Either way, the [specification](../specification/v0.1.md#21-jones-matrix)
asks for the **forward** matrix $J$ (transmitter to receiver), and records in the
metadata how it was obtained (`jones_origin`).

## What the estimate does and does not contain

- **Common phase and scale are meaningless.** Carrier recovery takes the phase
  away and automatic gain control the scale. The algorithm of
  [chapter 3](rotation-vector.md) only uses the unitary part of $J$ normalized into
  $SU(2)$, so neither matters.
- **Polarization-dependent loss (PDL)** makes $J$ non-unitary. Its polar
  decomposition $J = U P$ separates the rotation $U$ from the Hermitian part $P$,
  which carries the PDL. L1 reports the PDL separately.
- **Fixed parts of the path cancel.** If $J = R\,F(t)\,T$, with $T$ the
  transmitter optics, $F$ the fiber and $R$ the receiver optics, then
  $U_{now}U_{ref}^H = R\,(F_{now}F_{ref}^H)\,R^H$: the transmitter disappears and the
  receiver only changes the frame of the rotation axis, not the angle.

## Several estimates per instant: lanes

The equalizer response depends on frequency, because of PMD. Receivers that
process the signal in several frequency bands, or that transmit several digital
subcarriers, have one estimate of $J$ per band. These estimates see the same fiber
perturbation, but their noise is largely independent. The specification calls
them **lanes**. Averaging the rotation vectors of $N$ lanes lowers the white
estimation noise by about $\sqrt{N}$, which the [example stack](../getting-started/stack.md)
uses for its live view.

## Time resolution

The equalizer adapts at the symbol rate, tens of gigabaud, far faster than any
mechanical perturbation. What limits the time resolution of SOP sensing is how
often the receiver **exports** its estimate: typically hundreds to thousands of
samples per second, each with its own hardware timestamp, delivered in batches
by streaming telemetry. Two facts follow:

- the time of a sample is its hardware timestamp, never the time of the
  notification that carried it ([specification §2.3](../specification/v0.1.md#23-time));
- vibrations faster than half the export rate alias. The specification records the
  nominal rate of each channel, so that consumers can tell.

## In streaming telemetry

The OpenConfig models of optical channels report only an aggregated SOP rate of
change. To stream the samples themselves, the specification defines a small YANG
module, [`sop-fiber-sensing`](../specification/v0.1.md#7-streaming-from-a-device-yang-model),
that augments the OpenConfig optical channel with batches of timestamped Jones
matrices. The [simulator](../getting-started/simulator.md) serves this model over
gNMI, and the [Telegraf processor](../getting-started/telegraf.md) reads it, or any
other layout through a configurable mapping.
