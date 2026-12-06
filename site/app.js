// ports site: sonar blips in phase with the sweep, a newcomer arriving in the list, copy.
(() => {
  const $ = (s) => document.querySelector(s);
  const reduce = matchMedia("(prefers-reduced-motion: reduce)").matches;
  const T = 8; // seconds per sweep

  // ---- sonar --------------------------------------------------------------------
  // angle: degrees clockwise from 12 o'clock · r: 0..1 of the radius
  const BLIPS = [
    { a: 38, r: 0.56, port: "3000", what: "Next.js", proj: "opencabinet" },
    { a: 112, r: 0.74, port: "5173", what: "Vite", proj: "vidlet-site", left: true },
    { a: 158, r: 0.3, port: "8080", what: "go run", proj: "gyoretsu", left: true },
    { a: 214, r: 0.48, port: "5432", what: "PostgreSQL", left: true },
    { a: 262, r: 0.8, port: "6379", what: "Redis" },
    { a: 318, r: 0.66, port: "5000", what: "AirPlay Receiver", lamp: true, left: true },
  ];
  const scope = $("#scope");
  scope.style.setProperty("--T", T + "s");
  BLIPS.forEach((b) => {
    const rad = (b.a * Math.PI) / 180;
    const el = document.createElement("span");
    el.className = "blip" + (b.lamp ? " lit" : "") + (b.left ? " left" : "");
    el.style.left = 50 + b.r * 50 * Math.sin(rad) + "%";
    el.style.top = 50 - b.r * 50 * Math.cos(rad) + "%";
    // negative delay puts each blip in phase with the sweep's leading edge
    el.style.setProperty("--delay", -(T - (b.a / 360) * T) + "s");
    el.style.setProperty("--T", T + "s");
    el.innerHTML = `<i></i><span><b>:${b.port}</b> ${b.what}${b.proj ? `<em> · ${b.proj}</em>` : ""}</span>`;
    scope.appendChild(el);
  });

  // ---- a newcomer arrives every so often ------------------------------------------
  const row = $("#newrow"), count = $("#count");
  if (!reduce) {
    let shown = true;
    setInterval(() => {
      shown = !shown;
      if (shown) {
        row.classList.remove("gone");
        row.classList.remove("new"); void row.offsetWidth; row.classList.add("new");
        row.children[3].textContent = "3s";
      } else {
        row.classList.add("gone");
      }
      count.textContent = shown ? "6" : "5";
    }, 9000);
  }

  // ---- install ------------------------------------------------------------------
  const copy = $("#copy");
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
  document.querySelectorAll(".install, .board, .keys, .script, .foot").forEach((el) => { el.classList.add("reveal"); io.observe(el); });
})();
