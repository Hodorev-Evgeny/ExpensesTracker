const paths = {
  dashboard: "M3 3h7v7H3z M14 3h7v7h-7z M3 14h7v7H3z M14 14h7v7h-7z",
  transactions: "M3 7h17l-4-4M21 17H4l4 4",
  categories: "M3 4h10l9 9-9 9L3 12z M8 8h.1",
  budgets: "M3 17a10 10 0 1 1 18 0M12 14l5-6 M10 15a2 2 0 1 0 4 0 2 2 0 1 0-4 0",
  users: "M8 7a4 4 0 1 0 8 0 4 4 0 1 0-8 0M4 21v-2a8 5 0 0 1 16 0v2",
  calendar: "M4 5h16v16H4z M8 3v4m8-4v4M4 10h16",
  down: "M6 9l6 6 6-6",
  plus: "M12 4v16M4 12h16",
  close: "M6 6l12 12M6 18L18 6",
  wallet: "M20 8H5a2 2 0 0 1 0-4h13v4M3 6v12q0 2 2 2h15V8M21 12h-5v4h5z",
  in: "M18 6L6 18M6 7v11h11",
  out: "M6 18L18 6M7 6h11v11",
  arrow: "M4 12h16l-6-6m6 6-6 6",
  pie: "M10 3a9 9 0 1 0 11 11H10z M14 2v8h8a9 9 0 0 0-8-8",
  chart: "M4 20v-6m8 6V4m8 16V9",
  edit: "M4 16L17 3l4 4L8 20l-5 1zM14 6l4 4",
  trash: "M3 6h18M9 6V3h6v3M5 6l1 15h12l1-15M10 10v7m4-7v7",
  refresh: "M20 10a8 8 0 1 0 0 5M20 4v6h-6",
  filter: "M3 7h6m4 0h8M3 17h11m4 0h3M9 5h4v4H9zM14 15h4v4h-4z",
  moon: "M21 14A9 9 0 0 1 10 3a9 9 0 1 0 11 11",
  sun: "M7 12a5 5 0 1 0 10 0 5 5 0 1 0-10 0M12 2v2m0 16v2M2 12h2m16 0h2M5 5l1 1m12 12 1 1M5 19l1-1M18 6l1-1",
  bag: "M4 8h16l1 13H3zM8 11V7a4 4 0 0 1 8 0v4",
  cup: "M3 6h14v8a5 5 0 0 1-5 5H8a5 5 0 0 1-5-5zM17 7h2a3 3 0 0 1 0 6h-2M3 22h15",
  home: "M3 11l9-8 9 8v10h-7v-7h-4v7H3z",
  car: "M3 17V11l3-6h12l3 6v6zM3 11h18M6 17v3m12-3v3M7 14h1m8 0h1",
};
export function icon(name) {
  return `<svg class="icon" aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="${paths[name]}"/></svg>`;
}
export function mountIcons() {
  for (const root of [document, ...Array.from(document.querySelectorAll("template"), (t) => t.content)])
    root.querySelectorAll("[data-icon]").forEach((node) => (node.outerHTML = icon(node.dataset.icon)));
}
