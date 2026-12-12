---
title: Specification
---

# Specification

The **SOP Fiber Sensing Data Specification** defines how to record
state-of-polarization data from coherent receivers and how to derive the rotation
vector from it.

| Version | Status | Date |
|---|---|---|
| [0.1](v0.1.md) | draft | 2026-12 |

Machine-readable parts, in the repository:

- [`spec/v0.1/sop-metadata.schema.json`](https://github.com/ConsortiumGARR/sop-fiber-sensing/blob/main/spec/v0.1/sop-metadata.schema.json): JSON Schema of `sop-metadata.json`;
- [`yang/sop-fiber-sensing.yang`](https://github.com/ConsortiumGARR/sop-fiber-sensing/blob/main/yang/sop-fiber-sensing.yang): YANG module for streaming L0 over gNMI;
- [`testvectors/`](https://github.com/ConsortiumGARR/sop-fiber-sensing/tree/main/testvectors): conformance vectors for `su2-highpass/1`.

The specification is licensed under CC-BY-4.0. Proposals and corrections are
welcome as GitHub issues or pull requests.
