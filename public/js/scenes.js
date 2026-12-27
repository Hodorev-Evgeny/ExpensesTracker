// Balance is the net result for the chosen period, not an account balance.
export function updateLandscape(stats) {
  const card = document.querySelector(".balance");
  const net = stats.difference;
  const [scene, caption] = !stats.count_operation
    ? ["quiet", "Пока нет операций"]
    : net < 0
      ? ["night", "Расходы выше доходов"]
      : net === 0
        ? ["quiet", "Доходы равны расходам"]
        : net < stats.sum_income * 0.2
          ? ["dawn", "Осталось меньше 20% дохода"]
          : ["day", "Осталось " + Math.floor((100 * net) / stats.sum_income) + "% дохода"];
  card.dataset.scene = scene;
  card.querySelector("small").textContent = caption;
}

// The waterline reflects the unspent share, including the exact-limit case.
export function reservoir(node, spent, limit) {
  const ratio = spent / limit;
  node.dataset.level = ratio > 1 ? "over" : ratio >= 0.8 ? "low" : ratio >= 0.5 ? "half" : "full";
  const y = 43 + Math.round(31 * Math.min(1, ratio));
  const boat =
    ratio >= 1
      ? `<path fill="#f3cf99" d="M56 59h6l6 17H50z"/><path fill="#fff5df" d="M54 65h10l1 4H53z"/>`
      : `<g class="boat" transform="translate(52 ${y})"><path fill="#41392d" d="M-16-5h32l-6 7H-9z"/><path fill="#fff8df" d="M-2-29v22h-13z"/><path fill="#e69a69" d="M0-24v17h12z"/></g>`;
  node.insertAdjacentHTML(
    "beforeend",
    `<svg class="reservoir" viewBox="0 0 112 88" aria-hidden="true">
 <rect x="3" y="3" width="106" height="82" rx="26" fill="var(--sky)"/>
 <circle cx="80" cy="24" r="13" fill="#ffe0a3"/>
 <path d="M3 47L26 27 52 46 70 35 109 52V61Q109 85 83 85H29Q3 85 3 61Z" fill="var(--ridge)"/>
 <path d="M3 54Q40 70 71 50L109 32V62Q109 85 83 85H29Q3 85 3 61Z" fill="var(--bank)"/>
 <svg x="3" y="3" width="106" height="82">
 <path d="M0 ${y - 3}q26 -6 53 0t53 0v42H0z" fill="var(--lake)"/>
 <path d="M0 ${y + 2}q26 5 53 0t53 0v42H0z" fill="#fff" opacity=".17"/>
 <path d="M16 ${y + 3}h18m23 2h13m-29 4h11" stroke="#fff" opacity=".65" stroke-linecap="round"/>
 </svg>${boat}</svg>`,
  );
}
