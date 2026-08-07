(function () {
  "use strict";

  // ---- hero terminal typing animation ----
  var script = [
    { text: "xmlx format --indent 2 invoice.xml", out: null },
    { text: "xmlx validate --strict --dtd schema.dtd invoice.xml", out: "valid (5 rules checked)" },
    { text: "xmlx xpath -e '//line[price > 100]/name' invoice.xml", out: "Quantum Drone X" },
    { text: "xmlx diff --format side-by-side old.xml new.xml", out: null },
    { text: "xmlx tui invoice.xml", out: "interactive explorer" }
  ];

  var history = document.getElementById("term-history");
  var typeLine = document.getElementById("type-line");
  var idx = 0;
  var ci = 0;

  function addLine(cls, text) {
    var div = document.createElement("div");
    var span = document.createElement("span");
    span.className = cls;
    span.textContent = text;
    div.appendChild(span);
    history.appendChild(div);
  }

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

  function tick() {
    if (!typeLine || idx >= script.length) return;
    var step = script[idx];
    typeLine.textContent = step.text.slice(0, ci);
    ci++;
    if (ci <= step.text.length) {
      setTimeout(tick, 45);
      return;
    }
    setTimeout(function () {
      addPromptLine(step.text);
      if (step.out !== null) addLine("out", step.out);
      typeLine.textContent = "";
      idx++;
      ci = 0;
      tick();
    }, 550);
  }

  // ---- install tabs ----
  var tabs = document.querySelectorAll(".tab");
  tabs.forEach(function (tab) {
    tab.addEventListener("click", function () {
      tabs.forEach(function (t) { t.classList.remove("active"); });
      document.querySelectorAll(".tab-panel").forEach(function (p) { p.classList.remove("active"); });
      tab.classList.add("active");
      document.getElementById("tab-" + tab.dataset.tab).classList.add("active");
    });
  });

  // ---- scroll reveal ----
  if ("IntersectionObserver" in window) {
    var observer = new IntersectionObserver(function (entries) {
      entries.forEach(function (entry) {
        if (entry.isIntersecting) {
          entry.target.classList.add("visible");
          observer.unobserve(entry.target);
        }
      });
    }, { threshold: 0.12 });
    document.querySelectorAll(".reveal").forEach(function (el) { observer.observe(el); });
  } else {
    document.querySelectorAll(".reveal").forEach(function (el) { el.classList.add("visible"); });
  }

  tick();
})();
