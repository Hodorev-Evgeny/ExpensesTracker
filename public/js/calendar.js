import { icon } from "./icons.js";
import { toLocalDateTimeInputValue } from "./validators.js?v=14";

const iso = (date) => toLocalDateTimeInputValue(date).slice(0, 10);
const local = (value) => new Date(value + "T12:00");
const label = (value) =>
  value
    ? local(value).toLocaleDateString("ru-RU", { day: "numeric", month: "short", year: "numeric" })
    : "Любая дата";
const months = Array.from({ length: 12 }, (_, i) =>
  new Date(2024, i, 1).toLocaleString("ru", { month: "long" }),
);
const instances = new WeakMap();

export function syncCalendar(form) {
  instances.get(form)?.();
}

export function setupCalendars() {
  for (const field of document.querySelectorAll("input[type=date][name=from],input[type=datetime-local]")) {
    const form = field.form;
    const end = form.elements.namedItem("to");
    const range = Boolean(end);
    const root = document.createElement("section");
    root.className = "calendar";
    field.closest(".field").before(root);
    for (const input of [field, end].filter(Boolean)) {
      input.closest(".field").hidden = true;
    }
    const panelId = field.id + "Panel";
    root.innerHTML = `
     <div class="date-fields">
       <div><span>${range ? "С даты" : "Дата операции"}</span><button type="button" aria-controls="${panelId}">${icon("calendar")}<b></b></button></div>
       ${range ? `<div><span>По дату</span><button type="button" aria-controls="${panelId}">${icon("calendar")}<b></b></button></div>` : '<label>Время<input type="time" required></label>'}
     </div>
     <div class="date-presets"></div>
     <div id="${panelId}" class="month-panel" hidden>
      <div class="month-bar"><button type="button" aria-label="Предыдущий месяц">${icon("arrow")}</button>
      <select aria-label="Месяц"></select><select aria-label="Год"></select>
      <button type="button" aria-label="Следующий месяц">${icon("arrow")}</button></div>
      <div class="weekdays" aria-hidden="true">${["Пн", "Вт", "Ср", "Чт", "Пт", "Сб", "Вс"].map((d) => "<span>" + d + "</span>").join("")}</div>
      <div class="days"></div>
      <div class="date-footer"><small aria-live="polite"></small><button type="button" class="link">Готово</button></div>
     </div>`;
    const find = (selector) => root.querySelector(selector);
    const buttons = [...root.querySelectorAll(".date-fields button")];
    const clearButtons = range
      ? buttons.map((btn, i) => {
          const clear = document.createElement("button");
          clear.type = "button";
          clear.className = "date-clear";
          clear.setAttribute("aria-label", i ? "Очистить конец периода" : "Очистить начало периода");
          clear.innerHTML = icon("close");
          clear.onclick = () => {
            (i ? end : field).value = "";
            show(i);
            btn.focus();
          };
          btn.before(clear);
          return clear;
        })
      : [];
    const time = find("input");
    const panel = find(".month-panel"),
      days = find(".days");
    const [month, year] = root.querySelectorAll("select");
    months.forEach((name, i) => month.add(new Option(name, i)));
    let active = 0,
      view,
      focusDay;
    const start = () => field.value.slice(0, 10);
    function draw() {
      const today = iso(new Date()),
        from = start(),
        to = end?.value;
      buttons.forEach((btn, i) => {
        if (range) clearButtons[i].hidden = !(i ? to : from);
        const text = label(i ? to : from);
        btn.querySelector("b").textContent = text;
        btn.setAttribute("aria-label", (i ? "По дату" : range ? "С даты" : "Дата операции") + " " + text);
        btn.setAttribute("aria-expanded", String(!panel.hidden && active === i));
      });
      if (panel.hidden) return;
      find("small").textContent = range
        ? active
          ? "Выберите конец периода"
          : "Выберите начало периода"
        : "Выберите день";
      const y = view.getFullYear(),
        m = view.getMonth();
      month.value = m;
      if (!year.options.length || !Array.from(year.options).some((o) => Number(o.value) === y)) {
        year.replaceChildren();
        for (let n = Math.max(1, y - 80); n <= Math.min(9999, y + 20); n++) year.add(new Option(n, n));
      }
      year.value = y;
      const count = new Date(y, m + 1, 0).getDate();
      const first = (new Date(y, m, 1).getDay() + 6) % 7;
      const prefix = iso(view).slice(0, 7);
      const target =
        [focusDay, active ? to : from, today].find((d) => d?.startsWith(prefix)) || prefix + "-01";
      days.replaceChildren();
      for (let i = 1; i <= count; i++) {
        const date = prefix + "-" + String(i).padStart(2, "0");
        const button = document.createElement("button");
        button.type = "button";
        button.textContent = i;
        button.dataset.day = date;
        if (i === 1) button.style.gridColumnStart = first + 1;
        button.tabIndex = date === target ? 0 : -1;
        button.setAttribute("aria-label", label(date));
        button.setAttribute("aria-pressed", String(date === from || date === to));
        if (date === today) button.setAttribute("aria-current", "date");
        if (from && to && date > from && date < to) button.className = "between";
        days.append(button);
      }
    }
    function close() {
      panel.hidden = true;
      draw();
      buttons[active].focus({ preventScroll: true });
    }
    function show(i) {
      active = i;
      focusDay = (i ? end.value : start()) || start() || end?.value || iso(new Date());
      view = local(focusDay);
      panel.hidden = false;
      draw();
    }
    buttons.forEach(
      (button, i) =>
        (button.onclick = () => {
          if (!panel.hidden && active === i) return close();
          show(i);
          panel.scrollIntoView({ block: "nearest" });
          find('[tabindex="0"]').focus({ preventScroll: true });
        }),
    );
    function select(date) {
      if (!range) {
        field.value = date + "T" + (time.value || "00:00");
        return close();
      }
      if (!active) {
        field.value = date;
        if (end.value < date) end.value = "";
        active = 1;
        focusDay = date;
        draw();
        find('[tabindex="0"]').focus({ preventScroll: true });
      } else {
        if (start() && date < start()) {
          end.value = start();
          field.value = date;
        } else end.value = date;
        close();
      }
    }
    days.onclick = (e) => {
      if (e.target.dataset.day) select(e.target.dataset.day);
    };
    days.onkeydown = (e) => {
      const step = { ArrowLeft: -1, ArrowRight: 1, ArrowUp: -7, ArrowDown: 7 }[e.key];
      if (!step) return;
      e.preventDefault();
      view = local(e.target.dataset.day);
      view.setDate(view.getDate() + step);
      focusDay = iso(view);
      draw();
      find('[tabindex="0"]').focus();
    };
    root.onkeydown = (e) => {
      if (e.key === "Escape" && !panel.hidden) {
        e.preventDefault();
        e.stopPropagation();
        close();
      }
    };
    function move(delta) {
      view = new Date(Number(year.value), Number(month.value) + delta, 1, 12);
      draw();
    }
    month.onchange = year.onchange = () => move(0);
    find(".month-bar button").onclick = () => move(-1);
    find(".month-bar button:last-child").onclick = () => move(1);
    find(".date-footer button").onclick = close;
    let touch;
    days.ontouchstart = (e) => (touch = e.touches[0]);
    days.ontouchend = (e) => {
      if (!touch) return;
      const dx = e.changedTouches[0].clientX - touch.clientX;
      const dy = e.changedTouches[0].clientY - touch.clientY;
      if (Math.abs(dx) > 55 && Math.abs(dx) > Math.abs(dy) * 1.5) move(dx < 0 ? 1 : -1);
      touch = null;
    };
    function preset(title, dates) {
      const btn = document.createElement("button");
      btn.type = "button";
      btn.textContent = title;
      btn.onclick = () => {
        const now = new Date();
        const [a, b] = dates(
          (offset) => new Date(now.getFullYear(), now.getMonth(), now.getDate() + offset, 12),
          (offset, day) => new Date(now.getFullYear(), now.getMonth() + offset, day, 12),
        );
        if (range) {
          field.value = a ? iso(a) : "";
          end.value = b ? iso(b) : "";
          panel.hidden = true;
          draw();
        } else select(iso(a));
      };
      find(".date-presets").append(btn);
    }
    preset("Сегодня", (d) => [d(0), d(0)]);
    preset("Вчера", (d) => [d(-1), d(-1)]);
    if (range) {
      preset("7 дней", (d) => [d(-6), d(0)]);
      preset("Этот месяц", (d, m) => [m(0, 1), m(1, 0)]);
      preset("Прошлый месяц", (d, m) => [m(-1, 1), m(0, 0)]);
      preset("Всё время", () => []);
    } else
      time.oninput = () => {
        if (time.value) field.value = start() + "T" + time.value;
      };
    instances.set(form, () => {
      if (time) time.value = field.value.slice(11, 16);
      if (form.id === "statsFilterForm") show(0);
      else {
        panel.hidden = true;
        draw();
      }
    });
  }
}
