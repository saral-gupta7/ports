// ports site: a split-flap departure board of ports, with station announcements.
(() => {
  const $ = (s) => document.querySelector(s);
  const reduce = matchMedia("(prefers-reduced-motion: reduce)").matches;

  // ---- the board ----------------------------------------------------------------
  const WIDTHS = { port: 5, what: 9, proj: 11, status: 8 };
  const FIELDS = ["port", "what", "proj", "status"];
  const CHARS = " ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789:.-—·";
  const ROWS = 6;
  const rowsEl = $("#rows");
  const board = []; // board[r][field] = array of cell elements

  for (let r = 0; r < ROWS; r++) {
    const row = document.createElement("div");
    row.className = "row";
    const fields = {};
    for (const f of FIELDS) {
      const wrap = document.createElement("div");
      wrap.className = "f f-" + f;
      fields[f] = [];
      for (let i = 0; i < WIDTHS[f]; i++) {
        const c = document.createElement("span");
        c.className = "cell";
        c.innerHTML = "<span> </span>";
        c.dataset.ch = " ";
        wrap.appendChild(c);
        fields[f].push(c);
      }
      row.appendChild(wrap);
    }
    rowsEl.appendChild(row);
    board.push({ el: row, fields });
  }

  // flip one cell through the alphabet to its target character
  const flipTo = (cell, target) => {
    target = (target || " ").toUpperCase();
    if (cell.dataset.ch === target) return;
    const inner = cell.firstChild;
    if (reduce) { inner.textContent = target; cell.dataset.ch = target; return; }
    const ti = Math.max(0, CHARS.indexOf(target));
    let i = Math.max(0, CHARS.indexOf(cell.dataset.ch));
    // take a short scenic route: at most ~10 flaps
    const steps = (ti - i + CHARS.length) % CHARS.length;
    if (steps > 10) i = (ti - 6 - Math.floor(Math.random() * 4) + CHARS.length) % CHARS.length;
    cell.dataset.ch = target;
    const tick = () => {
      i = (i + 1) % CHARS.length;
      inner.textContent = CHARS[i];
      cell.classList.remove("flip"); void cell.offsetWidth; cell.classList.add("flip");
      if (i !== ti) setTimeout(tick, 55 + Math.random() * 25);
    };
    setTimeout(tick, Math.random() * 220);
  };

  const setRow = (r, data, state) => {
    const row = board[r];
    for (const f of FIELDS) {
      const text = (data && data[f]) || "";
      const padded = f === "port" ? text.padStart(WIDTHS[f]) : text.padEnd(WIDTHS[f]);
      row.fields[f].forEach((cell, i) => flipTo(cell, padded[i]));
    }
    row.el.className = "row" + (state ? " " + state : "");
  };

  // ---- the timetable of events ----------------------------------------------------
  const P = {
    next: { port: ":3000", what: "NEXT.JS", proj: "OPENCABINET", status: "LIVE" },
    go: { port: ":8080", what: "GO RUN", proj: "GYORETSU", status: "LIVE" },
    pg: { port: ":5432", what: "POSTGRES", proj: "—", status: "LIVE" },
    redis: { port: ":6379", what: "REDIS", proj: "—", status: "LIVE" },
    air: { port: ":5000", what: "AIRPLAY", proj: "—", status: "NETWORK" },
    vite: { port: ":5173", what: "VITE", proj: "VIDLET-SITE", status: "ARRIVING" },
  };
  const live = (p) => Object.assign({}, p, { status: "LIVE" });
  const with_ = (p, status) => Object.assign({}, p, { status });

  const ann = $("#announce");
  const say = (s) => {
    ann.classList.add("out");
    setTimeout(() => { ann.textContent = s; ann.classList.remove("out"); }, 350);
  };

  const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

  async function loop() {
    setRow(0, P.next, "live");
    setRow(1, P.go, "live");
    setRow(2, P.pg, "live");
    setRow(3, P.redis, "live");
    setRow(4, P.air, "net");
    setRow(5, null);
    if (reduce) return;
    for (;;) {
      await sleep(4200);
      say("Now arriving on 5173: Vite, for vidlet-site.");
      setRow(5, P.vite, "new");
      await sleep(3600);
      setRow(5, live(P.vite), "live");
      say("The 5173 is live. Press enter to open it in your browser.");
      await sleep(4800);
      say("Passengers for 5000: that's AirPlay Receiver. It has always been AirPlay Receiver.");
      await sleep(5200);
      say("The 3000 for opencabinet has been stopped at your request.");
      setRow(0, with_(P.next, "STOPPED"), "stop");
      await sleep(2600);
      setRow(0, null);
      await sleep(3200);
      say("The 3000 is back, running on time.");
      setRow(0, P.next, "live");
      await sleep(4600);
      say("The 5173 has departed. Thank you for travelling with ports.");
      setRow(5, null);
      await sleep(4000);
      say("The 3000 for opencabinet is running on time.");
    }
  }

  // ---- clock --------------------------------------------------------------------
  const clock = $("#clock");
  const tickClock = () => {
    const d = new Date();
    clock.textContent = String(d.getHours()).padStart(2, "0") + ":" + String(d.getMinutes()).padStart(2, "0");
  };
  tickClock();
  setInterval(tickClock, 10000);

  // start when the board is in view
  const so = new IntersectionObserver((es) => { if (es[0].isIntersecting) { so.disconnect(); loop(); } });
  so.observe($("#board"));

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
  document.querySelectorAll(".ticket-wrap, .guide, .timetable, .foot").forEach((el) => { el.classList.add("reveal"); io.observe(el); });
})();
