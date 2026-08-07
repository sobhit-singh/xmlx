(function () {
  "use strict";

  var reduceMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;

  /* ---------- hero typing animation ---------- */

  var script = [
    { text: "xmlx --version", out: "xmlx 0.3.1 (go1.22)" },
    { text: "xmlx validate --strict --dtd schema.dtd invoice.xml", out: "\u2714 invoice.xml valid \u2014 5 rules checked" },
    { text: "xmlx xpath -e '//line[price > 100]/name' invoice.xml", out: "Quantum Drone X" },
    { text: "xmlx tui --diff old.xml new.xml", out: "press q to quit" }
  ];

  var history = document.getElementById("term-history");
  var typeLine = document.getElementById("type-line");
  var idx = 0;
  var ci = 0;
  var done = false;

  function addPromptLine(text) {
    var div = document.createElement("div");
    var prompt = document.createElement("span");
    prompt.className = "prompt";
    prompt.textContent = "$ ";
    var cmd = document.createElement("span");
    cmd.textContent = text;
    div.appendChild(prompt);
    div.appendChild(cmd);
    history.appendChild(div);
  }

  function addLine(cls, text) {
    var div = document.createElement("div");
    var span = document.createElement("span");
    span.className = cls;
    span.textContent = text;
    div.appendChild(span);
    history.appendChild(div);
  }

  function tick() {
    if (done || !typeLine) return;
    var step = script[idx];
    typeLine.textContent = step.text.slice(0, ci);
    ci++;
    if (ci <= step.text.length) {
      setTimeout(tick, 42);
      return;
    }
    setTimeout(function () {
      addPromptLine(step.text);
      if (step.out !== null) addLine("t-out", step.out);
      typeLine.textContent = "";
      idx++;
      ci = 0;
      if (idx < script.length) tick();
      else done = true;
    }, 600);
  }

  /* ---------- hero terminal tilt ---------- */

  var frame = document.getElementById("hero-frame");
  var terminal = document.getElementById("hero-terminal");

  if (frame && terminal && !reduceMotion && window.matchMedia("(pointer: fine)").matches) {
    frame.addEventListener("mousemove", function (e) {
      var r = frame.getBoundingClientRect();
      var dx = (e.clientX - r.left) / r.width - 0.5;
      var dy = (e.clientY - r.top) / r.height - 0.5;
      terminal.style.transform =
        "rotateX(" + (-dy * 5).toFixed(2) + "deg) rotateY(" + (dx * 6).toFixed(2) + "deg) translateY(-2px)";
    });
    frame.addEventListener("mouseleave", function () {
      terminal.style.transform = "rotateX(0deg) rotateY(0deg) translateY(0)";
    });
  }

  /* ---------- install tabs ---------- */

  var tabs = document.querySelectorAll(".tab");
  tabs.forEach(function (tab) {
    tab.addEventListener("click", function () {
      tabs.forEach(function (t) { t.classList.remove("active"); });
      document.querySelectorAll(".tab-panel").forEach(function (p) { p.classList.remove("active"); });
      tab.classList.add("active");
      var panel = document.getElementById("tab-" + tab.dataset.tab);
      if (panel) panel.classList.add("active");
    });
  });

  /* ---------- card spotlight ---------- */

  var cells = document.querySelectorAll(".cell");
  cells.forEach(function (cell) {
    cell.addEventListener("pointermove", function (e) {
      var r = cell.getBoundingClientRect();
      cell.style.setProperty("--mx", (e.clientX - r.left).toFixed(0) + "px");
      cell.style.setProperty("--my", (e.clientY - r.top).toFixed(0) + "px");
    });
  });

  /* ---------- scroll reveal ---------- */

  var reveals = document.querySelectorAll(".reveal");

  if (reduceMotion || !("IntersectionObserver" in window)) {
    reveals.forEach(function (el) { el.classList.add("visible"); });
  } else {
    var observer = new IntersectionObserver(function (entries) {
      entries.forEach(function (entry) {
        if (entry.isIntersecting) {
          entry.target.classList.add("visible");
          observer.unobserve(entry.target);
        }
      });
    }, { threshold: 0.12, rootMargin: "0px 0px -40px 0px" });
    reveals.forEach(function (el, i) {
      el.style.transitionDelay = (i % 4) * 0.05 + "s";
      observer.observe(el);
    });
  }

  tick();
})();
