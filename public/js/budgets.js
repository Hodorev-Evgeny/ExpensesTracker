import { reservoir } from "./scenes.js";
import { budgetsApi } from "./api.js?v=14";
import { getCategoryName, state } from "./state.js?v=14";
import { $ } from "./render.js?v=14";

const currency = new Intl.NumberFormat("ru-RU", {
  style: "currency",
  currency: "RUB",
  minimumFractionDigits: 0,
  maximumFractionDigits: 2,
});
const money = (minor) => currency.format(minor / 100);
const periods = { 1: "Месяц", 2: "Неделя" };
const unavailable =
  "Бюджеты временно недоступны. Операции можно сохранять, но расходы за время сбоя не попадут в бюджеты автоматически.";

function notice(root, text) {
  const p = document.createElement("p");
  p.className = "muted budget-note";
  p.textContent = text;
  root.replaceChildren(p);
}

function card(budget, status, compact = false) {
  const node = $("#budgetTemplate").content.firstElementChild.cloneNode(true);
  node.dataset.id = budget.id;
  if (compact) $(".row-actions", node).remove();
  $("h3", node).textContent = getCategoryName(budget.category_id);
  $("small", node).textContent = periods[budget.period] + " · " + budget.timezone;
  const amount = $(".budget-amount", node),
    bar = $("progress", node),
    note = $("p", node);
  const limit = budget.limit.amount_minor;
  if (!status?.spent || !status.remaining) {
    amount.textContent = money(limit);
    bar.hidden = true;
    note.textContent = "Данные о расходах недоступны";
    return node;
  }
  // Protobuf omits zero scalar fields in JSON.
  const spent = status.spent.amount_minor ?? 0;
  const remaining = status.remaining.amount_minor ?? 0;
  amount.textContent = money(spent) + " из " + money(limit);
  bar.max = limit;
  bar.value = spent;
  reservoir(node, spent, limit);
  note.textContent =
    (status.exceeded ? "Превышение на " + money(-remaining) : "Осталось " + money(remaining)) +
    " · " +
    (status.used_percent ?? 0) +
    "%";
  return node;
}

export function renderBudgetSummary(stats) {
  const root = $("#budgetSummary");
  if (stats.statistics_status || !stats.static_budget) return notice(root, unavailable);
  const statuses = stats.static_budget.statuses ?? [];
  if (!statuses.length) return notice(root, "Для выбранных категорий пока нет бюджетов.");
  const top = [...statuses].sort((a, b) => (b.used_percent ?? 0) - (a.used_percent ?? 0)).slice(0, 3);
  root.replaceChildren(...top.map((s) => card(s.budget, s, true)));
}

let revision = 0;
export async function loadBudgets(stats, categoryId) {
  const request = ++revision;
  const root = $("#budgetList");
  notice(root, "Загружаем бюджеты…");
  try {
    const list = await budgetsApi.list();
    if (request !== revision) return;
    state.budgets = list;
    if (!list.length)
      return notice(root, "Создайте бюджет для категории, чтобы отслеживать расходы за неделю или месяц.");
    const statuses = new Map((stats.static_budget?.statuses ?? []).map((s) => [s.budget.id, s]));
    const cards = list.map((b) => card(b, statuses.get(b.id)));
    root.replaceChildren(...cards);
    // A category filter narrows /static but the management page shows every budget.
    if (categoryId)
      list.forEach(async (b, i) => {
        if (statuses.has(b.id)) return;
        try {
          const status = await budgetsApi.status(b.id);
          if (request === revision) cards[i].replaceWith(card(b, status));
        } catch {
          /* Keep the editable budget with an unavailable status. */
        }
      });
  } catch {
    if (request === revision) notice(root, unavailable);
  }
}

export function fillBudgetForm(item) {
  const form = $("#budgetForm");
  form.reset();
  $("#budgetId").value = item?.id ?? "";
  const category = $("#budgetCategoryId");
  category.disabled = Boolean(item);
  if (item) {
    if (![...category.options].some((o) => o.value === String(item.category_id)))
      category.add(new Option(getCategoryName(item.category_id), item.category_id));
    category.value = item.category_id;
  }
  $("#budgetPeriod").disabled = Boolean(item);
  $("#budgetPeriod").value = item?.period ?? 1;
  $("#budgetAmount").value = item ? item.limit.amount_minor / 100 : "";
  $("#budgetZone").value = item?.timezone ?? Intl.DateTimeFormat().resolvedOptions().timeZone;
  const zones = $("#zones");
  if (!zones.children.length)
    zones.append(
      ...["UTC", ...(Intl.supportedValuesOf?.("timeZone") ?? [])].map((name) => new Option(name, name)),
    );
}

export async function saveBudget(data) {
  const timezone = data.timezone.trim();
  try {
    new Intl.DateTimeFormat("ru", { timeZone: timezone });
  } catch {
    throw new Error("Выберите часовой пояс из списка.");
  }
  const limit = Math.round(Number(data.amount) * 100);
  if (!Number.isSafeInteger(limit) || limit <= 0) throw new Error("Проверьте сумму бюджета.");
  const payload = { limit, timezone };
  if (data.id) return budgetsApi.update(data.id, payload);
  return budgetsApi.create({
    ...payload,
    category_id: Number(data.category_id),
    period: Number(data.period),
  });
}
