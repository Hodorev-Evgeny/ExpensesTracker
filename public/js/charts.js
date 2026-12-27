const palette = ["#bf7656", "#52745e", "#dfac64", "#889ab0", "#a98aa5", "#89aba1", "#c79881"];

function segment(start, percent, color, index) {
  const gap = percent === 100 ? 0 : Math.min(0.65, percent / 6);
  const length = percent - gap;
  return `<circle data-index="${index}" cx="140" cy="130" r="99" fill="none"
    stroke="${color}" stroke-width="54" pathLength="100"
    stroke-dasharray="${length} ${100 - length}" stroke-dashoffset="${-start - gap / 2}"
    transform="rotate(-90 140 130)"/>`;
}

export function drawShares(root, stats, money) {
  const entries = Object.entries(stats.share_category || {})
    .filter(([, p]) => p > 0)
    .sort((a, b) => b[1] - a[1]);
  root.innerHTML =
    '<div class="ring"><div class="readout"><small></small><strong></strong></div></div><div class="legend"></div>';
  const ring = root.firstElementChild,
    legend = root.lastElementChild;
  const label = ring.querySelector("small"),
    value = ring.querySelector("strong");
  let offset = 0,
    edge = "";
  let arcs = entries
    .map(([name, percent], i) => {
      const color = palette[i] || `hsl(${(i * 137.5) % 360}, 29%, 54%)`;
      const button = document.createElement("button");
      button.style.setProperty("--swatch", color);
      button.innerHTML = "<span></span><b></b>";
      button.firstChild.textContent = name;
      button.lastChild.textContent =
        percent < 0.1 ? "<0,1%" : percent.toLocaleString("ru-RU", { maximumFractionDigits: 1 }) + "%";
      button.dataset.index = i;
      legend.append(button);
      const arc = segment(offset, percent, color, i);
      edge += segment(offset, percent, `color-mix(in srgb, ${color} 74%, #271811)`, i);
      offset += percent;
      return arc;
    })
    .join("");
  if (!entries.length) {
    arcs = segment(0, 100, "var(--line)", -1);
    legend.innerHTML = '<p class="empty-state">За этот период расходов нет</p>';
  }
  // The repeated silhouette creates the lower edge of the tilted ring.
  const sides = Array.from({ length: 14 }, (_, i) => `<use href="#edge" y="${14 - i}"/>`).join("");
  ring.insertAdjacentHTML(
    "afterbegin",
    `<svg viewBox="0 0 280 280" aria-hidden="true">
    <defs><g id="edge">${edge}</g></defs><g class="rim">${sides}</g><g id="slices">${arcs}</g></svg>`,
  );
  let pinned = null;
  function highlight(i = pinned) {
    const entry = entries[i];
    label.textContent = entry ? entry[0] : "Всего";
    value.textContent = money(stats.sum_expenditure * (entry ? entry[1] / 100 : 1));
    for (const el of root.querySelectorAll("button,#slices circle")) {
      const index = Number(el.dataset.index);
      el.classList.toggle("selected", index === i);
      if (el.matches("button")) el.setAttribute("aria-pressed", String(index === pinned));
    }
  }
  highlight();
  for (const node of root.querySelectorAll("button,#slices circle")) {
    const i = Number(node.dataset.index);
    if (i < 0) continue;
    node.onpointerenter = node.onfocus = () => highlight(i);
    node.onpointerleave = node.onblur = () => highlight();
    node.onclick = () => {
      pinned = pinned === i ? null : i;
      highlight();
    };
  }
}

export function drawTrend(root, rows, type, money) {
  const daily = new Map();
  for (const item of rows) {
    if (item.type !== type) continue;
    const day = new Date(item.date).toLocaleDateString("ru-RU");
    daily.set(day, (daily.get(day) || 0) + item.sum);
  }
  root.replaceChildren();
  root.onpointermove =
    root.onpointerdown =
    root.onpointerleave =
    root.onkeydown =
    root.onfocus =
    root.onblur =
      null;
  root.removeAttribute("tabindex");
  if (!daily.size) {
    root.textContent = "Нет операций за период";
    return;
  }
  const points = [...daily].reverse().slice(-20);
  const max = Math.max(...points.map(([, sum]) => sum));
  const coords = points.map(([, sum], i) => [
    points.length === 1 ? 150 : 5 + (290 * i) / (points.length - 1),
    46 - (39 * sum) / max,
  ]);
  const path = coords
    .map(([x, y], i) => {
      if (!i) return `M${x},${y}`;
      const [px, py] = coords[i - 1],
        mid = (x + px) / 2;
      return `C${mid},${py} ${mid},${y} ${x},${y}`;
    })
    .join("");
  root.innerHTML = `<svg viewBox="0 0 300 50" preserveAspectRatio="none" role="img" aria-label="Суммы по дням с операциями">
  <defs><linearGradient id="${type}" x2="0" y2="1"><stop stop-color="currentColor" stop-opacity=".2"/><stop offset="1" stop-color="currentColor" stop-opacity="0"/></linearGradient></defs>
  <path d="${path} L${coords.at(-1)[0]},50 H${coords[0][0]}Z" fill="url(#${type})"/>
  <path d="${path}" fill="none" stroke="currentColor" stroke-width="2.3" vector-effect="non-scaling-stroke"/>
  ${coords.map(([x, y], i) => `<circle cx="${x}" cy="${y}" r="3.5" fill="currentColor"><title>${points[i][0]} · ${money(points[i][1])}</title></circle>`).join("")}</svg>`;

  const hint = document.createElement("output");
  hint.className = "trend-value";
  root.append(hint);
  root.tabIndex = 0;
  const dots = root.querySelectorAll("circle");
  let current = points.length - 1;
  function show(index) {
    dots[current].classList.remove("picked");
    current = Math.max(0, Math.min(index, points.length - 1));
    dots[current].classList.add("picked");
    const [day, sum] = points[current];
    hint.textContent = day + " · " + money(sum);
  }
  root.onpointermove = root.onpointerdown = (e) => {
    const rect = root.getBoundingClientRect();
    show(Math.round(((((e.clientX - rect.left) / rect.width) * 300 - 5) / 290) * (points.length - 1)));
  };
  root.onfocus = () => show(current);
  root.onkeydown = (e) => {
    if (!["ArrowLeft", "ArrowRight"].includes(e.key)) return;
    e.preventDefault();
    show(current + (e.key === "ArrowLeft" ? -1 : 1));
  };
  root.onblur = root.onpointerleave = () => {
    dots[current].classList.remove("picked");
    hint.textContent = "";
  };
}
