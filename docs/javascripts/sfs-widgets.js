// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Consortium GARR
// Interactive figures for the SOP Fiber Sensing site. Plain JavaScript + SVG.
// Conventions follow the specification: Stokes axes (s1, s2, s3), IEEE sign of s3,
// right-handed rotations, D = U_now U_ref^H.
(function () {
  "use strict";
  const NS = "http://www.w3.org/2000/svg";

  // ---------------------------------------------------------------- vectors
  const dot = (a, b) => a[0] * b[0] + a[1] * b[1] + a[2] * b[2];
  const cross = (a, b) => [a[1] * b[2] - a[2] * b[1], a[2] * b[0] - a[0] * b[2], a[0] * b[1] - a[1] * b[0]];
  const norm = (a) => Math.hypot(a[0], a[1], a[2]);
  const scale = (a, k) => [a[0] * k, a[1] * k, a[2] * k];
  const add = (a, b) => [a[0] + b[0], a[1] + b[1], a[2] + b[2]];
  const unit = (a) => { const n = norm(a); return n > 0 ? scale(a, 1 / n) : [0, 0, 1]; };
  // Rodrigues: rotate v by angle th about unit axis n (right-handed).
  function rotate(v, n, th) {
    const c = Math.cos(th), s = Math.sin(th);
    return add(add(scale(v, c), scale(cross(n, v), s)), scale(n, dot(n, v) * (1 - c)));
  }
  const fromAzEl = (az, el) => [Math.cos(el) * Math.cos(az), Math.cos(el) * Math.sin(az), Math.sin(el)];
  const fmt = (x, d = 3) => (Math.abs(x) < 0.5 * Math.pow(10, -d) ? 0 : x).toFixed(d);

  // ---------------------------------------------------------------- complex 2x2 (SU(2))
  // Matrix as [a, b, c, d] of complex [re, im].
  const C = (re, im = 0) => [re, im];
  const cmul = (x, y) => [x[0] * y[0] - x[1] * y[1], x[0] * y[1] + x[1] * y[0]];
  const cadd = (x, y) => [x[0] + y[0], x[1] + y[1]];
  const conj = (x) => [x[0], -x[1]];
  function su2FromOmega(om) {
    // D = cos(th/2) I + i sin(th/2) (n1 sz + n2 sx - n3 sy)   (spec §5.6, inverse map)
    // sin(th/2)/th, finite for tiny (even denormal) th.
    const th = norm(om), k = th < 1e-6 ? 0.5 - (th * th) / 48 : Math.sin(th / 2) / th;
    const c = Math.cos(th / 2), n = scale(om, k);
    return [C(c, n[0]), C(-n[2], n[1]), C(n[2], n[1]), C(c, -n[0])];
  }
  function omegaFromSU2(D) {
    const ux = -(D[1][1] + D[2][1]), uy = -(D[1][0] - D[2][0]), uz = -(D[0][1] - D[3][1]);
    const r = [-uz, -ux, uy], nr = norm(r);
    if (nr < 1e-12) return [0, 0, 0];
    return scale(r, (2 * Math.atan2(nr, D[0][0] + D[3][0])) / nr);
  }
  const mulABH = (A, B) => [
    cadd(cmul(A[0], conj(B[0])), cmul(A[1], conj(B[1]))), cadd(cmul(A[0], conj(B[2])), cmul(A[1], conj(B[3]))),
    cadd(cmul(A[2], conj(B[0])), cmul(A[3], conj(B[1]))), cadd(cmul(A[2], conj(B[2])), cmul(A[3], conj(B[3]))),
  ];
  const mul = (A, B) => [
    cadd(cmul(A[0], B[0]), cmul(A[1], B[2])), cadd(cmul(A[0], B[1]), cmul(A[1], B[3])),
    cadd(cmul(A[2], B[0]), cmul(A[3], B[2])), cadd(cmul(A[2], B[1]), cmul(A[3], B[3])),
  ];
  const fmtC = (z) => `${fmt(z[0])}${z[1] < 0 ? " − " : " + "}${fmt(Math.abs(z[1]))}i`;

  // ---------------------------------------------------------------- DOM helpers
  function el(tag, attrs = {}, parent) {
    const e = document.createElementNS(NS, tag);
    for (const [k, v] of Object.entries(attrs)) e.setAttribute(k, v);
    if (parent) parent.appendChild(e);
    return e;
  }
  function html(tag, attrs = {}, parent, text) {
    const e = document.createElement(tag);
    for (const [k, v] of Object.entries(attrs)) e.setAttribute(k, v);
    if (text !== undefined) e.textContent = text;
    if (parent) parent.appendChild(e);
    return e;
  }
  function slider(parent, label, min, max, step, value, onInput, format) {
    const row = html("label", { class: "sfs-row" }, parent);
    html("span", { class: "sfs-label" }, row, label);
    const input = html("input", { type: "range", min, max, step, value }, row);
    const out = html("span", { class: "sfs-value" }, row);
    const update = () => { out.textContent = format(+input.value); onInput(+input.value); };
    input.addEventListener("input", update);
    return { input, update };
  }

  // ---------------------------------------------------------------- Poincaré sphere view
  class Sphere {
    constructor(parent, size = 360) {
      this.size = size;
      this.R = size * 0.36;
      this.yaw = -0.6; this.pitch = 0.35;
      this.svg = el("svg", { viewBox: `0 0 ${size} ${size}`, class: "sfs-sphere", role: "img" }, parent);
      this.layer = el("g", {}, this.svg);
      this.draw = () => {};
      let drag = null;
      const start = (x, y) => (drag = { x, y, yaw: this.yaw, pitch: this.pitch });
      const move = (x, y) => {
        if (!drag) return;
        this.yaw = drag.yaw + (x - drag.x) * 0.01;
        this.pitch = Math.max(-1.5, Math.min(1.5, drag.pitch + (y - drag.y) * 0.01));
        this.render();
      };
      this.svg.addEventListener("pointerdown", (e) => { this.svg.setPointerCapture(e.pointerId); start(e.clientX, e.clientY); });
      this.svg.addEventListener("pointermove", (e) => move(e.clientX, e.clientY));
      this.svg.addEventListener("pointerup", () => (drag = null));
    }
    // Screen coordinates and depth of a point on/inside the unit sphere.
    project(p) {
      const cy = Math.cos(this.yaw), sy = Math.sin(this.yaw), cp = Math.cos(this.pitch), sp = Math.sin(this.pitch);
      const x1 = cy * p[0] - sy * p[1], y1 = sy * p[0] + cy * p[1];
      const depth = cp * x1 + sp * p[2];
      const up = -sp * x1 + cp * p[2];
      return { x: this.size / 2 + this.R * y1, y: this.size / 2 - this.R * up, depth };
    }
    path(points, attrs) {
      // Split into front and back segments; back segments are dashed.
      let seg = [], front = null;
      const flush = () => {
        if (seg.length > 1) el("polyline", { points: seg.map((q) => `${q.x},${q.y}`).join(" "), fill: "none",
          class: front ? attrs.cls : `${attrs.cls} sfs-back` }, this.layer);
        seg = [];
      };
      for (const p of points) {
        const q = this.project(p), f = q.depth >= -1e-9;
        if (front !== null && f !== front) { seg.push(q); flush(); }
        front = f; seg.push(q);
      }
      flush();
    }
    greatCircle(n, cls) {
      const a = unit(Math.abs(n[2]) < 0.9 ? cross(n, [0, 0, 1]) : cross(n, [1, 0, 0]));
      const pts = [];
      for (let k = 0; k <= 96; k++) pts.push(rotate(a, n, (2 * Math.PI * k) / 96));
      this.path(pts, { cls });
    }
    arrow(to, cls, label, from = [0, 0, 0]) {
      const a = this.project(from), b = this.project(to);
      el("line", { x1: a.x, y1: a.y, x2: b.x, y2: b.y, class: `${cls}${b.depth < 0 ? " sfs-back" : ""}` }, this.layer);
      if (label) {
        const t = el("text", { x: b.x + 6, y: b.y - 6, class: `${cls}-text` }, this.layer);
        t.textContent = label;
      }
    }
    dot(p, cls, label) {
      const q = this.project(p);
      el("circle", { cx: q.x, cy: q.y, r: 6, class: `${cls}${q.depth < 0 ? " sfs-back" : ""}` }, this.layer);
      if (label) { const t = el("text", { x: q.x + 9, y: q.y + 4, class: `${cls}-text` }, this.layer); t.textContent = label; }
    }
    render() {
      this.layer.innerHTML = "";
      el("circle", { cx: this.size / 2, cy: this.size / 2, r: this.R, class: "sfs-outline" }, this.layer);
      this.greatCircle([0, 0, 1], "sfs-grid");
      this.greatCircle([0, 1, 0], "sfs-grid");
      this.greatCircle([1, 0, 0], "sfs-grid");
      this.arrow([1.25, 0, 0], "sfs-axis", "s₁"); this.arrow([0, 1.25, 0], "sfs-axis", "s₂"); this.arrow([0, 0, 1.25], "sfs-axis", "s₃");
      this.draw(this);
    }
  }

  // Arc traced by v rotating about n by angle th, with an arrow head.
  function rotationArc(sp, v, n, th) {
    const pts = [];
    const steps = Math.max(2, Math.ceil((64 * th) / Math.PI));
    for (let k = 0; k <= steps; k++) pts.push(rotate(v, n, (th * k) / steps));
    sp.path(pts, { cls: "sfs-arc" });
  }

  const REFS = {
    "H (+s₁)": [1, 0, 0], "V (−s₁)": [-1, 0, 0], "+45° (+s₂)": [0, 1, 0],
    "−45° (−s₂)": [0, -1, 0], "R (+s₃)": [0, 0, 1], "L (−s₃)": [0, 0, -1], "elliptical": unit([0.6, -0.5, 0.62]),
  };

  // ---------------------------------------------------------------- widget 1: rotation explorer
  function rotationExplorer(root) {
    const wrap = html("div", { class: "sfs-widget-grid" }, root);
    const sp = new Sphere(wrap);
    const panel = html("div", { class: "sfs-panel" }, wrap);
    const st = { th: 1.0, az: 0.6, el: 0.5, ref: "H (+s₁)" };
    const sel = html("select", {}, html("label", { class: "sfs-row" }, panel, ""));
    sel.parentElement.prepend(html("span", { class: "sfs-label" }, null, "Reference SOP ŝ_ref"));
    for (const k of Object.keys(REFS)) html("option", { value: k }, sel, k);
    sel.addEventListener("change", () => { st.ref = sel.value; refresh(); });
    const deg = (x) => `${Math.round((x * 180) / Math.PI)}°`;
    const s1 = slider(panel, "Angle θ", 0, Math.PI, 0.01, st.th, (v) => { st.th = v; refresh(); }, (v) => `${v.toFixed(2)} rad`);
    const s2 = slider(panel, "Axis azimuth", -Math.PI, Math.PI, 0.01, st.az, (v) => { st.az = v; refresh(); }, deg);
    const s3 = slider(panel, "Axis elevation", -Math.PI / 2, Math.PI / 2, 0.01, st.el, (v) => { st.el = v; refresh(); }, deg);
    const out = html("div", { class: "sfs-readout" }, panel);
    function refresh() {
      const n = fromAzEl(st.az, st.el), om = scale(n, st.th), ref = REFS[st.ref], now = rotate(ref, n, st.th);
      const D = su2FromOmega(om);
      sp.draw = (s) => {
        s.arrow(scale(n, 1.15), "sfs-n", "n̂"); s.arrow(scale(n, -1.15), "sfs-n-neg");
        // a small circle around the axis shows the right-handed sense
        const ring = []; const a = unit(cross(n, Math.abs(n[2]) < 0.9 ? [0, 0, 1] : [1, 0, 0]));
        for (let k = 0; k <= 40; k++) ring.push(add(scale(n, 1.05), scale(rotate(a, n, (1.6 * Math.PI * k) / 40), 0.12)));
        s.path(ring, { cls: "sfs-sense" });
        rotationArc(s, ref, n, st.th);
        s.dot(ref, "sfs-ref", "ŝ_ref"); s.dot(now, "sfs-now", "ŝ_now");
      };
      sp.render();
      out.innerHTML =
        `<div><b>Ω</b> = θ n̂ = (${fmt(om[0])}, ${fmt(om[1])}, ${fmt(om[2])}) rad</div>` +
        `<div>ŝ_now = (${fmt(now[0])}, ${fmt(now[1])}, ${fmt(now[2])})</div>` +
        `<div class="sfs-matrix">D = <table><tr><td>${fmtC(D[0])}</td><td>${fmtC(D[1])}</td></tr>` +
        `<tr><td>${fmtC(D[2])}</td><td>${fmtC(D[3])}</td></tr></table></div>` +
        `<div class="sfs-note">Check: Ω recovered from D = (${omegaFromSU2(D).map((x) => fmt(x)).join(", ")}). Drag the sphere to turn it.</div>`;
    }
    [s1, s2, s3].forEach((s) => s.update());
  }

  // ---------------------------------------------------------------- widget 2: frame of the axis
  function frameEffect(root) {
    const wrap = html("div", { class: "sfs-widget-grid" }, root);
    const sp = new Sphere(wrap);
    const panel = html("div", { class: "sfs-panel" }, wrap);
    const st = { th: 0.8, psi: 0, seed: 1 };
    let B = randomRotation(st.seed);
    const s1 = slider(panel, "Retardance of the squeeze", 0, Math.PI, 0.01, st.th, (v) => { st.th = v; refresh(); }, (v) => `${v.toFixed(2)} rad`);
    const s2 = slider(panel, "Direction of the squeeze", 0, Math.PI, 0.01, st.psi, (v) => { st.psi = v; refresh(); }, (v) => `${Math.round((v * 180) / Math.PI)}°`);
    const btn = html("button", { class: "md-button" }, panel, "Change the fiber after the squeeze");
    btn.addEventListener("click", () => { st.seed++; B = randomRotation(st.seed); refresh(); });
    const out = html("div", { class: "sfs-readout" }, panel);
    function refresh() {
      // Linear birefringence at angle psi in the local frame: axis in the s1-s2 plane at 2 psi.
      const nLocal = [Math.cos(2 * st.psi), Math.sin(2 * st.psi), 0];
      const nRx = B(nLocal);
      sp.draw = (s) => {
        s.greatCircle([0, 0, 1], "sfs-equator");
        s.arrow(scale(nLocal, 1.1), "sfs-n-local", "n̂ local");
        s.arrow(scale(nRx, 1.15), "sfs-n", "n̂ at receiver");
      };
      sp.render();
      const om = scale(nRx, st.th);
      out.innerHTML =
        `<div>Axis where the fiber is squeezed: (${nLocal.map((x) => fmt(x, 2)).join(", ")}): linear, on the equator.</div>` +
        `<div>Axis seen by the receiver: (${nRx.map((x) => fmt(x, 2)).join(", ")}).</div>` +
        `<div><b>Ω</b> at the receiver = (${om.map((x) => fmt(x)).join(", ")}) rad</div>` +
        `<div><b>θ = |Ω| = ${st.th.toFixed(3)} rad</b>, whatever the fiber after the squeeze.</div>`;
    }
    [s1, s2].forEach((s) => s.update());
  }
  function randomRotation(seed) {
    let x = Math.sin(seed * 12.9898) * 43758.5453;
    const r = () => { x = Math.sin(x) * 43758.5453; return x - Math.floor(x); };
    const n = unit([r() - 0.5, r() - 0.5, r() - 0.5]), th = Math.PI * (0.3 + 0.7 * r());
    return (v) => rotate(v, n, th);
  }

  // ---------------------------------------------------------------- tracker (su2-highpass/1)
  function track(samples, fc) {
    // samples: [{t (s), U (SU(2))}], returns theta per sample (NaN on reset)
    let ref = null, last = null;
    return samples.map(({ t, U }) => {
      if (ref === null) { ref = U; last = t; return NaN; }
      const dt = t - last, alpha = 1 - Math.exp(-2 * Math.PI * fc * dt);
      if (alpha > 0.99) { ref = U; last = t; return NaN; }
      let u = U;
      const tr = u.reduce((acc, z, i) => acc + z[0] * ref[i][0] + z[1] * ref[i][1], 0);
      if (tr < 0) u = u.map((z) => [-z[0], -z[1]]);
      const th = norm(omegaFromSU2(mulABH(u, ref)));
      const a = cadd(scale2(ref[0], 1 - alpha), scale2(u[0], alpha)), b = cadd(scale2(ref[1], 1 - alpha), scale2(u[1], alpha));
      const m = Math.hypot(a[0], a[1], b[0], b[1]);
      const an = [a[0] / m, a[1] / m], bn = [b[0] / m, b[1] / m];
      ref = [an, bn, [-bn[0], bn[1]], [an[0], -an[1]]];
      last = t;
      return th;
    });
  }
  const scale2 = (z, k) => [z[0] * k, z[1] * k];

  // ---------------------------------------------------------------- line chart
  function chart(parent, { width = 720, height = 260, xlabel = "", ylabel = "" } = {}) {
    const svg = el("svg", { viewBox: `0 0 ${width} ${height}`, class: "sfs-chart", role: "img" }, parent);
    const m = { l: 56, r: 14, t: 12, b: 38 };
    return {
      svg,
      plot(series, xr, yr) {
        svg.innerHTML = "";
        const X = (x) => m.l + ((x - xr[0]) / (xr[1] - xr[0])) * (width - m.l - m.r);
        const Y = (y) => height - m.b - ((y - yr[0]) / (yr[1] - yr[0])) * (height - m.t - m.b);
        for (const tick of ticks(xr)) {
          el("line", { x1: X(tick), x2: X(tick), y1: m.t, y2: height - m.b, class: "sfs-gridline" }, svg);
          el("text", { x: X(tick), y: height - m.b + 16, class: "sfs-tick", "text-anchor": "middle" }, svg).textContent = +tick.toFixed(3);
        }
        for (const tick of ticks(yr)) {
          el("line", { x1: m.l, x2: width - m.r, y1: Y(tick), y2: Y(tick), class: "sfs-gridline" }, svg);
          el("text", { x: m.l - 6, y: Y(tick) + 4, class: "sfs-tick", "text-anchor": "end" }, svg).textContent = +tick.toFixed(3);
        }
        el("text", { x: (m.l + width - m.r) / 2, y: height - 6, class: "sfs-axislabel", "text-anchor": "middle" }, svg).textContent = xlabel;
        el("text", { x: 14, y: (m.t + height - m.b) / 2, class: "sfs-axislabel", "text-anchor": "middle",
          transform: `rotate(-90 14 ${(m.t + height - m.b) / 2})` }, svg).textContent = ylabel;
        for (const s of series) {
          let d = "", pen = false;
          s.x.forEach((x, i) => {
            const y = s.y[i];
            if (x < xr[0] || x > xr[1]) return;
            if (!Number.isFinite(y)) { pen = false; return; }
            d += `${pen ? "L" : "M"}${X(x).toFixed(1)},${Y(Math.max(yr[0], Math.min(yr[1], y))).toFixed(1)}`;
            pen = true;
          });
          el("path", { d, class: s.cls, fill: "none" }, svg);
        }
      },
    };
  }
  function ticks([a, b]) {
    const span = b - a, step0 = Math.pow(10, Math.floor(Math.log10(span / 5)));
    const step = [1, 2, 5, 10].map((k) => k * step0).find((s) => span / s <= 7);
    const out = [];
    for (let v = Math.ceil(a / step) * step; v <= b + 1e-9; v += step) out.push(v);
    return out;
  }

  // ---------------------------------------------------------------- widget 0: fiber modes
  // Round vs oval core: the two HE11 polarization modes and the SOP along z.
  // B(e) = B_MAX (e / E_MAX)^2 is an illustrative scaling (geometric birefringence ~ e^2).
  function fiberModes(root) {
    const LAMBDA = 1.55e-6, E_MAX = 0.3, B_MAX = 4e-4, Z_MAX = 0.02, NPOS = 11;
    const st = { e: 0, psi: 45 };
    const panel = html("div", { class: "sfs-panel sfs-panel-wide" }, root);
    const s1 = slider(panel, "Ellipticity 1 − b/a", 0, E_MAX, 0.005, st.e, (v) => { st.e = v; refresh(); },
      (v) => (v === 0 ? "0 (round)" : v.toFixed(3)));
    const s2 = slider(panel, "Input angle ψ", 0, 90, 1, st.psi, (v) => { st.psi = v; refresh(); }, (v) => `${v}° from x`);
    const readout = html("div", { class: "sfs-readout" }, panel);

    // Cross-sections of the two modes.
    const W = 720, H = 210;
    const svg = el("svg", { viewBox: `0 0 ${W} ${H}`, class: "sfs-chart", role: "img" }, root);
    const defs = el("defs", {}, svg);
    const marker = (cls, size) => {
      const m = el("marker", { id: `sfs-arrow-${Math.random().toString(36).slice(2)}`, viewBox: "0 0 10 10", refX: 8, refY: 5,
        markerWidth: size, markerHeight: size, orient: "auto-start-reverse" }, defs);
      el("path", { d: "M0,0 L10,5 L0,10 z", class: cls }, m);
      return `url(#${m.id})`;
    };
    const arrowUrl = marker("sfs-arrowhead", 6);
    const sec = el("g", {}, svg);
    // Propagation strip.
    const H2 = 170;
    const svg2 = el("svg", { viewBox: `0 0 ${W} ${H2}`, class: "sfs-chart", role: "img" }, root);
    const defs2 = el("defs", {}, svg2);
    const polMk = el("marker", { id: `sfs-pol-${Math.random().toString(36).slice(2)}`, viewBox: "0 0 10 10", refX: 6, refY: 5,
      markerWidth: 3.2, markerHeight: 3.2, orient: "auto" }, defs2);
    el("path", { d: "M0,0 L10,5 L0,10 z", class: "sfs-arrowhead-pol" }, polMk);
    const axMk = el("marker", { id: `sfs-ax-${Math.random().toString(36).slice(2)}`, viewBox: "0 0 10 10", refX: 8, refY: 5,
      markerWidth: 6, markerHeight: 6, orient: "auto" }, defs2);
    el("path", { d: "M0,0 L10,5 L0,10 z", class: "sfs-arrowhead" }, axMk);
    const polUrl = `url(#${polMk.id})`, axUrl = `url(#${axMk.id})`;
    const strip = el("g", {}, svg2);
    // Poincaré sphere: SOP trajectory from z = 0 to Z_MAX.
    const wrap = html("div", { class: "sfs-widget-grid" }, root);
    const sp = new Sphere(wrap, 320);
    const sphereOut = html("div", { class: "sfs-panel sfs-readout" }, wrap);
    const note = html("div", { class: "sfs-note" }, root);
    // Normalized Stokes vector of (Ex, Ey), site convention s3 = −2 Im(Ex* Ey).
    const stokesOf = (Ex, Ey) => {
      const xy = cmul(conj(Ex), Ey), p = Ex[0] ** 2 + Ex[1] ** 2 + Ey[0] ** 2 + Ey[1] ** 2;
      return [(Ex[0] ** 2 + Ex[1] ** 2 - Ey[0] ** 2 - Ey[1] ** 2) / p, (2 * xy[0]) / p, (-2 * xy[1]) / p];
    };
    const jonesAt = (psi, phi) => [[Math.cos(psi) * Math.cos(phi / 2), -Math.cos(psi) * Math.sin(phi / 2)],
                                   [Math.sin(psi) * Math.cos(phi / 2), Math.sin(psi) * Math.sin(phi / 2)]];
    const kindOf = (sv) => {
      const a = Math.abs(sv[2]);
      if (a < 0.02) return "linear";
      if (a > 0.98) return sv[2] > 0 ? "circular, right-handed" : "circular, left-handed";
      return sv[2] > 0 ? "elliptical, right-handed" : "elliptical, left-handed";
    };

    function crossSection(cx, cy, pol, a, b, title, sub) {
      const g = el("g", {}, sec);
      el("circle", { cx, cy, r: 82, class: "sfs-cladding" }, g);
      el("ellipse", { cx, cy, rx: a, ry: b, class: "sfs-core" }, g);
      const wx = a * 1.15, wy = b * 1.15, step = 13;
      for (let x = -78; x <= 78; x += step) for (let y = -78; y <= 78; y += step) {
        if (x * x + y * y > 78 * 78) continue;
        const amp = Math.exp(-(x * x) / (wx * wx) - (y * y) / (wy * wy));
        if (amp < 0.06) continue;
        const L = 5.5 * amp, dx = pol === "x" ? L : 0, dy = pol === "x" ? 0 : L;
        el("line", { x1: cx + x - dx, y1: cy - y + dy, x2: cx + x + dx, y2: cy - y - dy, class: `sfs-field sfs-field-${pol}`,
          "stroke-opacity": (0.35 + 0.65 * amp).toFixed(2) }, g);
      }
      el("text", { x: cx, y: cy - 90, class: "sfs-axis-text", "text-anchor": "middle" }, g).textContent = title;
      el("text", { x: cx, y: cy + 102, class: "sfs-tick", "text-anchor": "middle" }, g).textContent = sub;
    }

    function ellipseAt(cx, cy, r, Ex, Ey) {
      // E(t) = Re(E e^{+iωt}); screen y points down.
      const pts = [];
      for (let k = 0; k <= 64; k++) {
        const t = (2 * Math.PI * k) / 64, c = Math.cos(t), s = Math.sin(t);
        pts.push(`${(cx + r * (Ex[0] * c - Ex[1] * s)).toFixed(1)},${(cy - r * (Ey[0] * c - Ey[1] * s)).toFixed(1)}`);
      }
      el("polyline", { points: pts.join(" "), class: "sfs-pol" }, strip);
      const arc = [];
      for (let k = 0; k <= 8; k++) {
        const t = 0.12 * k, c = Math.cos(t), s = Math.sin(t);
        arc.push(`${(cx + r * (Ex[0] * c - Ex[1] * s)).toFixed(1)},${(cy - r * (Ey[0] * c - Ey[1] * s)).toFixed(1)}`);
      }
      el("polyline", { points: arc.join(" "), class: "sfs-pol-dir", "marker-end": polUrl }, strip);
    }

    function refresh() {
      const e = st.e, R0 = 30, a = R0 / Math.sqrt(1 - e), b = R0 * Math.sqrt(1 - e);
      const B = B_MAX * Math.pow(e / E_MAX, 2), LB = B > 0 ? LAMBDA / B : Infinity;
      sec.replaceChildren();
      const deg = e === 0;
      crossSection(180, 105, "x", a, b, "HE₁₁ polarized along x", deg ? "β_x" : "β_x: slow mode (major axis)");
      crossSection(540, 105, "y", a, b, "HE₁₁ polarized along y", deg ? "β_y = β_x: degenerate" : "β_y < β_x: fast mode (minor axis)");
      readout.textContent = deg
        ? "Round core: B = n_x − n_y = 0, the two modes are degenerate, beat length L_B = ∞."
        : `B = n_x − n_y ≈ ${B.toExponential(1)}, Δβ = 2πB/λ ≈ ${(2 * Math.PI * B / LAMBDA).toFixed(0)} rad/m, beat length L_B = λ/B ≈ ${(LB * 1e3).toPrecision(3)} mm`;

      strip.replaceChildren();
      const x0 = 40, x1 = W - 90, yc = 70, r = 24;
      el("line", { x1: x0 - 25, y1: yc + 48, x2: x1 + 35, y2: yc + 48, class: "sfs-axis", "marker-end": axUrl }, strip);
      el("text", { x: x1 + 42, y: yc + 52, class: "sfs-axislabel", "text-anchor": "start" }, strip).textContent = "z (mm)";
      const psi = (st.psi * Math.PI) / 180;
      for (let i = 0; i < NPOS; i++) {
        const z = (Z_MAX * i) / (NPOS - 1), cx = x0 + ((x1 - x0) * i) / (NPOS - 1);
        const phi = isFinite(LB) ? (2 * Math.PI * z) / LB : 0;
        const Ex = [Math.cos(psi) * Math.cos(phi / 2), -Math.cos(psi) * Math.sin(phi / 2)];
        const Ey = [Math.sin(psi) * Math.cos(phi / 2), Math.sin(psi) * Math.sin(phi / 2)];
        ellipseAt(cx, yc, r, Ex, Ey);
        el("line", { x1: cx, y1: yc + 45, x2: cx, y2: yc + 51, class: "sfs-axis" }, strip);
        el("text", { x: cx, y: yc + 66, class: "sfs-tick", "text-anchor": "middle" }, strip).textContent = (z * 1e3).toFixed(0);
      }
      // Sphere: trajectory over [0, Z_MAX], input and output points.
      const phiEnd = isFinite(LB) ? (2 * Math.PI * Z_MAX) / LB : 0;
      const sIn = stokesOf(...jonesAt(psi, 0)), sOut = stokesOf(...jonesAt(psi, phiEnd));
      const steps = Math.min(4000, Math.max(2, Math.ceil(phiEnd / 0.05)));
      const traj = [];
      for (let k = 0; k <= steps; k++) traj.push(stokesOf(...jonesAt(psi, (phiEnd * k) / steps)));
      sp.draw = (sph) => {
        sph.arrow([1.15, 0, 0], "sfs-mode-x", "x mode"); sph.arrow([-1.15, 0, 0], "sfs-mode-y", "y mode");
        if (phiEnd > 0) sph.path(traj, { cls: "sfs-arc" });
        sph.dot(sIn, "sfs-ref", "z = 0"); sph.dot(sOut, "sfs-now", `z = ${Z_MAX * 1e3} mm`);
      };
      sp.render();
      sphereOut.innerHTML =
        `<div><b>At z = ${Z_MAX * 1e3} mm</b></div>` +
        `<div>retardance φ = Δβ·z = ${phiEnd.toFixed(2)} rad (${(phiEnd / (2 * Math.PI)).toFixed(2)} turns)</div>` +
        `<div>ŝ(0) = (${sIn.map((x) => fmt(x)).join(", ")})</div>` +
        `<div>ŝ(z) = (${sOut.map((x) => fmt(x)).join(", ")})</div>` +
        `<div>SOP: ${kindOf(sOut)}</div>` +
        `<div class="sfs-note">Along z the SOP turns on a circle about the s₁ axis, the axis of the two modes, ` +
        `with s₁ = cos 2ψ fixed: one full turn per beat length. Drag the sphere to turn it.</div>`;

      note.textContent = deg
        ? "Every polarization is a mode of the round fiber, so the SOP is the same at every z."
        : (st.psi % 90 === 0
          ? "The input excites a single mode: the SOP does not change along z."
          : "The input excites both modes. Their phase difference Δβ·z grows along z: the SOP goes through elliptical and circular states and repeats every L_B.");
    }
    [s1, s2].forEach((x) => x.update());
  }

  // ---------------------------------------------------------------- widget 3: high-pass
  function highPass(root) {
    const panel = html("div", { class: "sfs-panel sfs-panel-wide" }, root);
    const st = { fc: 0.01, amp: 1.0, dur: 30, kind: "sustained" };
    const sel = html("select", {}, html("label", { class: "sfs-row" }, panel));
    sel.parentElement.prepend(html("span", { class: "sfs-label" }, null, "Perturbation"));
    for (const [v, t] of [["sustained", "sustained squeeze"], ["tap", "tap (0.1 s)"], ["vibration", "vibration, 5 Hz"], ["pwave", "seismic P-wave packet"]]) html("option", { value: v }, sel, t);
    sel.addEventListener("change", () => { st.kind = sel.value; s3.input.disabled = st.kind !== "sustained"; refresh(); });
    const s1 = slider(panel, "Cutoff f_c", -4, 2, 0.01, Math.log10(st.fc), (v) => { st.fc = Math.pow(10, v); refresh(); },
      (v) => `${+Math.pow(10, v).toPrecision(2)} Hz (τ = ${+(1 / (2 * Math.PI * Math.pow(10, v))).toPrecision(2)} s)`);
    const s2 = slider(panel, "Retardance", 0.1, 3, 0.01, st.amp, (v) => { st.amp = v; refresh(); }, (v) => `${v.toFixed(2)} rad`);
    const s3 = slider(panel, "Duration (sustained)", 1, 80, 1, st.dur, (v) => { st.dur = v; refresh(); }, (v) => `${v} s`);
    const c = chart(root, { xlabel: "time (s)", ylabel: "θ = |Ω| (rad)" });
    const zoom = html("div", { class: "sfs-note" });
    function refresh() {
      const rate = 200, T = 100, t0 = 10, n = [0.3, -0.5, 0.81];
      const samples = [], applied = [];
      for (let k = 0; k <= T * rate; k++) {
        const t = k / rate, tt = t - t0;
        let phi = 0;
        if (st.kind === "sustained" && tt >= 0 && tt <= st.dur) phi = st.amp * Math.min(1, tt / 0.5, (st.dur - tt) / 0.5);
        if (st.kind === "tap") phi = st.amp * Math.exp(-(tt * tt) / (2 * 0.1 * 0.1));
        if (st.kind === "vibration" && tt >= 0 && tt <= 20) phi = st.amp * Math.sin(Math.PI * tt / 20) * Math.sin(2 * Math.PI * 5 * tt);
        if (st.kind === "pwave" && tt >= 0) {
          // Impulsive onset (rise 0.2 s), exponential coda (τ = 3 s), frequency gliding from 8 Hz to 2 Hz.
          const env = (1 - Math.exp(-tt / 0.2)) * Math.exp(-tt / 3);
          // phase of instantaneous frequency f(t) = 2 + 6 exp(-t / 2.5) Hz
          const ph = 2 * Math.PI * (2 * tt + 15 * (1 - Math.exp(-tt / 2.5)));
          phi = st.amp * env * (0.8 * Math.sin(ph) + 0.2 * Math.sin(2.3 * ph + 1));
        }
        samples.push({ t, U: su2FromOmega(scale(unit(n), phi)) });
        applied.push(Math.abs(phi));
      }
      const th = track(samples, st.fc);
      const x = samples.map((s) => s.t);
      // Fast perturbations are shown in a zoomed window around them.
      const xr = { sustained: [0, T], tap: [8, 14], vibration: [18, 22], pwave: [8, 24] }[st.kind];
      c.plot([{ x, y: th, cls: "sfs-line-theta" }, { x, y: applied, cls: "sfs-line-applied" }], xr, [0, Math.max(0.2, st.amp * 1.1)]);
      // Slowest relevant frequency of each fast perturbation (Hz), to say whether θ follows it.
      const fPert = { tap: 1, vibration: 5, pwave: 2 }[st.kind];
      const follows = st.fc < 0.1 * fPert
        ? "the perturbation is much faster than the reference, so θ follows it."
        : "the cutoff is close to or above the frequencies of the perturbation: the reference follows part of it and θ is attenuated.";
      zoom.textContent = st.kind === "sustained" ? "" : `Zoom on t = ${xr[0]}–${xr[1]} s: ${follows}` +
        (st.kind === "pwave" ? " The packet has an impulsive onset, a dominant frequency that glides from about 8 Hz to 2 Hz and a coda that decays in a few seconds, like the P wave of a nearby earthquake." : "");
    }
    [s1, s2, s3].forEach((s) => s.update());
    const legend = html("div", { class: "sfs-legend" }, root);
    legend.innerHTML = `<span class="sfs-key sfs-key-applied"></span> applied retardance &nbsp; <span class="sfs-key sfs-key-theta"></span> θ from the tracker`;
    root.appendChild(zoom);
  }

  // ---------------------------------------------------------------- widget 4: measured event
  function measuredEvent(root) {
    const src = root.dataset.src;
    const c = chart(root, { xlabel: "time from the start of the event (s)", ylabel: "θ = |Ω| (rad)" });
    fetch(src).then((r) => r.json()).then((d) => {
      const cls = ["sfs-line-theta", "sfs-line-second"];
      const series = d.series.map((s, i) => ({ x: d.t_s, y: s.theta_rad.map((v) => (v === null ? NaN : v)), cls: cls[i % 2] }));
      c.plot(series, [d.t_s[0], d.t_s[d.t_s.length - 1]], [0, Math.PI]);
      const legend = html("div", { class: "sfs-legend" }, root);
      legend.innerHTML = d.series.map((s, i) => `<span class="sfs-key ${i % 2 ? "sfs-key-second" : "sfs-key-theta"}"></span> ${s.name}`).join(" &nbsp; ");
    }).catch(() => (root.textContent = "Data not available."));
  }

  const WIDGETS = { "fiber-modes": fiberModes, "rotation-explorer": rotationExplorer, "frame-effect": frameEffect, "high-pass": highPass, "measured-event": measuredEvent };
  function init() {
    document.querySelectorAll(".sfs-widget[data-widget]").forEach((root) => {
      if (root.dataset.ready) return;
      root.dataset.ready = "1";
      const f = WIDGETS[root.dataset.widget];
      if (f) f(root);
    });
  }
  if (typeof document$ !== "undefined") document$.subscribe(init);
  else if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", init);
  else init();

  // Exposed for the self-check in the browser console.
  window.sfs = { su2FromOmega, omegaFromSU2, rotate, track, mul };
})();
