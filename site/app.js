// ports site: all 65,535 ports as a field of dots; the listening ones lit, a crosshair visiting each.
(() => {
  const $ = (s) => document.querySelector(s);
  if (location.search.includes("still")) document.documentElement.classList.add("still"); // for screenshots
  const reduce = matchMedia("(prefers-reduced-motion: reduce)").matches || location.search.includes("still");
  const N = 256, R = 128; // 256 × 128 cells, two ports per dot: all 65,536
  const colOf = (p) => (p >> 1) & 255, rowOf = (p) => p >> 9;

  // a believable evening on a developer's laptop
  const LIVE = [
    { port: 3000, kind: "Next.js", rest: "opencabinet · pid 48211 · up 2h · local only", g: "proj" },
    { port: 4321, kind: "Astro", rest: "revamp · pid 52010 · up 6m · local only", g: "proj" },
    { port: 5000, kind: "AirPlay Receiver", rest: "macOS, not your app · reachable on the network", g: "net" },
    { port: 5173, kind: "Vite", rest: "vidlet-site · pid 51902 · up 14m · local only", g: "proj" },
    { port: 5432, kind: "PostgreSQL", rest: "service · pid 4213 · up 2d · local only", g: "serv" },
    { port: 6379, kind: "Redis", rest: "service · pid 4301 · up 2d · local only", g: "serv" },
    { port: 7000, kind: "AirPlay Receiver", rest: "macOS again · reachable on the network", g: "net" },
    { port: 8080, kind: "go run", rest: "gyoretsu · pid 49377 · up 41m · local only", g: "proj" },
    { port: 11434, kind: "Ollama", rest: "service · pid 3120 · up 5h · local only", g: "serv" },
    { port: 49374, kind: "opencode", rest: "an app's helper · pid 49993 · ephemeral range", g: "sys" },
    { port: 58568, kind: "rapportd", rest: "Handoff · pid 1055 · ephemeral range", g: "sys" },
  ];
  const COLORS = { proj: "#FF4D1A", serv: "#FF4D1A", net: "#E8A200", sys: "#3D3F44" };

  const field = $("#field"), canvas = $("#canvas"), ctx = canvas.getContext("2d");
  const still = document.createElement("canvas"), sctx = still.getContext("2d");
  let size = 0, t0 = performance.now();

  // the quiet field, drawn once per size: one dot per port, bands in slightly different tones
  const paintField = (W, dpr) => {
    still.width = W; still.height = W / 2;
    const cell = W / N, dot = Math.max(1, cell * 0.46);
    sctx.clearRect(0, 0, W, W);
    for (let r = 0; r < R; r++) {
      let a = 0.14;
      if (r < 2) a = 0.32; // well-known
      else if (r >= 96) a = 0.07; // ephemeral
      sctx.fillStyle = `rgba(20, 21, 23, ${a})`;
      const y = r * cell + (cell - dot) / 2;
      for (let c = 0; c < N; c++) sctx.fillRect(c * cell + (cell - dot) / 2, y, dot, dot);
    }
    sctx.fillStyle = "rgba(20, 21, 23, .2)";
    sctx.fillRect(0, 2 * cell, W, Math.max(1, dpr * 0.6));
    sctx.fillRect(0, 96 * cell, W, Math.max(1, dpr * 0.6));
  };

  const draw = (now) => {
    const dpr = Math.min(2, window.devicePixelRatio || 1);
    const w = field.clientWidth;
    if (w !== size) {
      size = w;
      canvas.width = Math.round(w * dpr);
      canvas.height = Math.round(w * dpr / 2);
      paintField(canvas.width, dpr);
    }
    const W = canvas.width, cell = W / N;
    ctx.clearRect(0, 0, W, W / 2);
    ctx.drawImage(still, 0, 0);
    // the lit ports, with a slow breathing halo
    const tt = ((now || performance.now()) - t0) / 1000;
    LIVE.forEach((p, i) => {
      const x = colOf(p.port) * cell + cell / 2, y = rowOf(p.port) * cell + cell / 2;
      const pulse = reduce ? 0.5 : 0.5 + 0.5 * Math.sin(tt * 1.6 + i * 1.3);
      ctx.fillStyle = COLORS[p.g] === "#3D3F44" ? `rgba(61, 63, 68, ${0.1 + pulse * 0.1})` : hexA(COLORS[p.g], 0.12 + pulse * 0.14);
      ctx.beginPath(); ctx.arc(x, y, cell * (2.6 + pulse * 1.4), 0, Math.PI * 2); ctx.fill();
      ctx.fillStyle = COLORS[p.g];
      const s = Math.max(3 * dpr, cell * 1.6);
      ctx.fillRect(x - s / 2, y - s / 2, s, s);
    });
    if (!reduce) requestAnimationFrame(draw);
  };
  const hexA = (hex, a) => {
    const n = parseInt(hex.slice(1), 16);
    return `rgba(${n >> 16}, ${(n >> 8) & 255}, ${n & 255}, ${a})`;
  };
  requestAnimationFrame(draw);
  addEventListener("resize", () => { size = 0; if (reduce) draw(); move(current, true); });

  // ---- crosshair + readout ------------------------------------------------------
  const hx = $("#hx"), hy = $("#hy"), tag = $("#tag"), readout = $("#readout");
  let current = 0, touched = false;
  const move = (i, instant) => {
    const p = LIVE[i];
    const w = field.clientWidth, cell = w / N;
    const x = colOf(p.port) * cell + cell / 2, y = rowOf(p.port) * cell + cell / 2;
    [hx, hy, tag].forEach((el) => {
      if (instant) el.style.transition = "none";
      el.style.setProperty("--x", x + "px");
      el.style.setProperty("--y", y + "px");
      if (instant) { void el.offsetWidth; el.style.transition = ""; }
    });
    tag.textContent = ":" + p.port;
    tag.classList.toggle("flip", x > w * 0.72);
  };
  const select = (i) => {
    current = i;
    move(i);
    const p = LIVE[i];
    $("#r-port").textContent = ":" + p.port;
    $("#r-kind").textContent = p.kind;
    $("#r-rest").textContent = p.rest;
    readout.className = "readout" + (p.g === "net" ? " net" : p.g === "sys" ? " sys" : "");
    void readout.offsetWidth; readout.classList.add("swap");
  };
  move(0, true);
  select(0);

  // hovering snaps to the nearest lit port
  field.addEventListener("pointermove", (e) => {
    touched = true;
    const r = field.getBoundingClientRect(), cell = r.width / N;
    const cx = (e.clientX - r.left) / cell, cy = (e.clientY - r.top) / cell;
    let best = 0, bd = Infinity;
    LIVE.forEach((p, i) => {
      const d = Math.hypot(colOf(p.port) - cx, (rowOf(p.port) - cy) * 1.4);
      if (d < bd) { bd = d; best = i; }
    });
    if (best !== current) select(best);
  });
  field.addEventListener("pointerleave", () => { touched = false; });

  if (!reduce) {
    const order = [0, 3, 1, 7, 4, 5, 2, 8, 9, 6, 10];
    let k = 0;
    setInterval(() => {
      if (touched) return;
      k = (k + 1) % order.length;
      select(order[k]);
    }, 2400);
  }

  // ---- install ------------------------------------------------------------------
  const copy = $("#copy");
  document.querySelectorAll(".ways button").forEach((b) => {
    b.addEventListener("click", () => {
      document.querySelectorAll(".ways button").forEach((x) => x.setAttribute("aria-selected", x === b));
      $("#cmd").textContent = b.dataset.cmd;
    });
  });
  copy.addEventListener("click", async () => {
    try { await navigator.clipboard.writeText($("#cmd").textContent); } catch (_) { /* ignore */ }
    copy.textContent = "copied";
    copy.classList.add("done");
    setTimeout(() => { copy.textContent = "copy"; copy.classList.remove("done"); }, 1600);
  });

  // ---- reveal -------------------------------------------------------------------
  const io = new IntersectionObserver((es) => es.forEach((e) => {
    if (e.isIntersecting) { e.target.classList.add("in"); io.unobserve(e.target); }
  }), { threshold: 0.12 });
  document.querySelectorAll(".install, .knows, .notes, .foot").forEach((el) => { el.classList.add("reveal"); io.observe(el); });
})();
