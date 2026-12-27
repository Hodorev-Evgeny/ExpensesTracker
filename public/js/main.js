import { setupCalendars, syncCalendar } from "./calendar.js";
import { loadBudgets, renderBudgetSummary, fillBudgetForm, saveBudget } from "./budgets.js";
import { categoriesApi, budgetsApi, statsApi, transactionsApi, usersApi } from "./api.js?v=14";
import { DEFAULT_PAGE_SIZE } from "./config.js?v=14";
import {
  getCategoryId,
  getCategoryTitle,
  setCurrentUser,
  setTheme,
  state,
  toggleTheme,
} from "./state.js?v=14";
import {
  assertPositiveInteger,
  assertTransactionType,
  dateInputToRFC3339,
  toApiDateTime,
  toLocalDateTimeInputValue,
  validateCategoryName,
  validateUserPatchPayload,
} from "./validators.js?v=14";
import {
  $,
  $$,
  fillCategoryForm,
  fillTransactionForm,
  fillUserForm,
  renderCategories,
  renderCategorySelects,
  renderStats,
  renderTransactions,
  renderUsers,
  resetCategoryForm,
  resetTransactionForm,
  setLoading,
  showToast,
  updateThemeButton,
} from "./render.js?v=14";

import { mountIcons } from "./icons.js";
import { getFormData, clearCurrentUserId } from "./auth.js?v=14";

function activateTab(key) {
  $("dialog[open]")?.close();
  $(".toast-success")?.remove();
  for (const tab of $$(".tab")) {
    const active = tab.dataset.tab === key;
    tab.classList.toggle("is-active", active);
    if (active) tab.setAttribute("aria-current", "page");
    else tab.removeAttribute("aria-current");
  }
  for (const page of $$(".page")) page.classList.toggle("is-active", page.id === key);
  window.scrollTo(0, 0);
}

function dateRange({ from, to, category_id }) {
  if (from && to && from > to) throw new Error("Дата начала позже даты окончания");
  return { from: dateInputToRFC3339(from), to: dateInputToRFC3339(to, true), category_id };
}

function matchingRows(filters) {
  const { from, to, category_id } = dateRange(filters);
  const min = Date.parse(from),
    max = Date.parse(to);
  const needle = filters.comment?.trim().toLowerCase();
  return state.transactions.filter(
    (item) =>
      (!category_id || item.category_id === Number(category_id)) &&
      (!from || Date.parse(item.date) >= min) &&
      (!to || Date.parse(item.date) < max) &&
      (!filters.type || item.type === filters.type) &&
      (!filters.sum || item.sum >= Number(filters.sum)) &&
      (!needle || item.comments?.toLowerCase().includes(needle)),
  );
}

function showHistory(filters) {
  const rows = matchingRows(filters);
  const start = Number(filters.offset || 0);
  state.filters.transactions = filters;
  const size = Number(filters.limit || DEFAULT_PAGE_SIZE);
  const end = Math.min(start + size, rows.length);
  renderTransactions(rows.slice(start, end));
  $(".pager").hidden = !start && end === rows.length;
  $("#range").textContent = start >= end ? `Всего ${rows.length}` : `${start + 1}–${end} из ${rows.length}`;
  $("#prev").disabled = !start;
  $("#next").disabled = end === rows.length;
  for (const [key, step] of [
    ["prev", -size],
    ["next", size],
  ]) {
    $("#" + key).onclick = () => {
      showHistory({ ...filters, offset: Math.max(0, start + step) });
      window.scrollTo(0, 0);
    };
  }
  $('[data-open="transactionFilter"]').classList.toggle(
    "applied",
    Object.entries(filters).some(([k, v]) => (k === "offset" ? Number(v) > 0 : k !== "limit" && v)),
  );
}

async function loadStats(filters) {
  const stats = await statsApi.get(dateRange(filters));
  state.stats = stats;
  state.filters.stats = filters;
  renderStats(matchingRows(filters));
  renderBudgetSummary(stats);
}

// The server orders by ascending ID. Page once before sorting by operation
// date so the dashboard and local search share the same rows.
async function historyRows() {
  const rows = [];
  const limit = 500;
  while (true) {
    const page = await transactionsApi.list({ limit, offset: rows.length });
    rows.push(...page);
    if (page.length < limit) break;
  }
  return rows.sort((a, b) => Date.parse(b.date) - Date.parse(a.date) || b.id - a.id);
}

async function loadUser() {
  const user = await usersApi.get();
  setCurrentUser(user.id, user);
  renderUsers();
}

async function refresh() {
  setLoading($(".app"), true);
  try {
    await loadUser();
    const [categories, rows] = await Promise.all([categoriesApi.list(), historyRows()]);
    state.categories = categories;
    state.transactions = rows.filter((row) => row.user_id === state.userId);

    renderCategorySelects();
    renderCategories();
    const history = { ...state.filters.transactions };
    if (history.category_id && !categories.some((c) => getCategoryId(c) === Number(history.category_id)))
      delete history.category_id;
    showHistory(history);

    const filters = { ...state.filters.stats };
    if (filters.category_id && !categories.some((c) => getCategoryId(c) === Number(filters.category_id)))
      delete filters.category_id;
    try {
      await loadStats(filters);
      void loadBudgets(state.stats, filters.category_id);
    } catch (error) {
      void loadBudgets({}, true);
      throw error;
    }
    $("#loadError").hidden = true;
  } catch (error) {
    $("#loadError").hidden = false;
    showToast(error.message, "error");
  } finally {
    setLoading($(".app"), false);
  }
}

async function saveTransaction(data) {
  const categoryId = assertPositiveInteger(data.category_id, "Категория");
  const sum = assertPositiveInteger(data.sum, "Сумма");
  const type = assertTransactionType(data.type);
  const comments = data.comments.trim();
  if (!data.id && !comments) throw new Error("Введите комментарий к операции");
  if (data.id) {
    const original = state.transactions.find((row) => String(row.id) === data.id);
    // Preserve seconds and the original offset when only the amount or comment changed.
    const changedDate = data.date !== toLocalDateTimeInputValue(original.date);
    await transactionsApi.update(data.id, {
      categoryId,
      sum,
      typeTransaction: type,
      comments,
      ...(changedDate ? { date: toApiDateTime(data.date) } : {}),
    });
  } else {
    await transactionsApi.create({
      category_id: categoryId,
      sum,
      type,
      comments,
      date: toApiDateTime(data.date),
    });
  }
}

async function saveCategory(data) {
  const title = validateCategoryName(data.category_name);
  if (!data.id) return categoriesApi.create({ category_name: title });
  await categoriesApi.update(data.id, { title });
}

const editors = {
  transaction: {
    api: transactionsApi,
    rows: "transactions",
    fill: fillTransactionForm,
    reset: resetTransactionForm,
    save: saveTransaction,
    label: "операцию",
  },
  category: {
    api: categoriesApi,
    rows: "categories",
    fill: fillCategoryForm,
    reset: resetCategoryForm,
    save: saveCategory,
    label: "категорию",
  },
  budget: {
    api: budgetsApi,
    rows: "budgets",
    fill: fillBudgetForm,
    reset: fillBudgetForm,
    save: saveBudget,
    label: "бюджет",
  },
  user: { fill: fillUserForm, save: (data) => usersApi.update(validateUserPatchPayload(data)) },
  statsFilter: { save: loadStats, filter: "stats" },
  transactionFilter: { save: showHistory, filter: "transactions" },
};

function openEditor(key, item) {
  const editor = editors[key];
  const dialog = $("#" + key + "Dialog");
  const title = $("h2", dialog);
  title.textContent = item ? title.dataset.edit : title.dataset.new;
  $(".form-error", dialog).textContent = "";
  if (editor.filter) {
    const form = $("form", dialog);
    form.reset();
    for (const [name, value] of Object.entries(state.filters[editor.filter]))
      form.elements.namedItem(name).value = value;
  } else if (item) editor.fill(item);
  else editor.reset();
  if (key === "transaction") {
    $("#transactionComments").required = !item;
    $('label[for="transactionComments"]').textContent = item ? "Комментарий" : "Комментарий *";
  }
  syncCalendar($("form", dialog));
  if (!dialog.open) dialog.showModal();
  else $("input:not([type=hidden]),select", dialog)?.focus();
}

async function removeItem(editor, item) {
  const dialog = $("#confirmDialog");
  $("#confirmTitle").textContent = "Удалить " + editor.label + "?";
  $("#confirmText").textContent =
    (editor === editors.budget
      ? "Бюджет будет удалён"
      : getCategoryTitle(item) || item.comments || "Запись №" + item.id) + ". Это действие нельзя отменить.";
  if (editor === editors.category)
    $("#confirmText").textContent =
      `Вместе с категорией «${getCategoryTitle(item)}» удалятся все её операции. Это действие нельзя отменить.`;
  dialog.returnValue = "";
  dialog.showModal();
  await new Promise((resolve) => dialog.addEventListener("close", resolve, { once: true }));
  if (dialog.returnValue !== "ok") return;
  try {
    setLoading($(".app"), true);
    await editor.api.delete(item.id);
    await refresh();
    showToast("Запись удалена");
  } catch (error) {
    setLoading($(".app"), false);
    showToast(error.message, "error");
  }
}

function setupEditor([key, editor]) {
  const dialog = $("#" + key + "Dialog");
  const form = $("form", dialog);
  const submit = $('[type="submit"]', form);
  form.onsubmit = async (event) => {
    event.preventDefault();
    if (submit.disabled) return;
    submit.disabled = true;
    const message = $(".form-error", dialog);
    message.textContent = "";
    try {
      await editor.save(getFormData(form));
      dialog.close();
      if (!editor.filter) {
        showToast("Изменения сохранены");
        await refresh();
      }
    } catch (error) {
      message.textContent = error.message;
    } finally {
      submit.disabled = false;
    }
  };
  const reset = $('[type="reset"]', form) || $("#resetStatsFiltersBtn", form);
  reset.onclick = (event) => {
    event.preventDefault();
    if (editor.filter) {
      form.reset();
      form.requestSubmit();
    } else if (key === "user" || key === "budget") dialog.close();
    else openEditor(key);
  };
  if (!editor.rows) return;
  const container = key === "budget" ? $("#budgetList") : $("#" + editor.rows + "Tbody");
  container.onclick = (event) => {
    const button = event.target.closest("[data-action]");
    if (!button) return;
    const item = state[editor.rows].find((row) => String(row.id) === button.closest("[data-id]").dataset.id);
    if (!item) return;
    if (button.dataset.action === "edit") openEditor(key, item);
    else removeItem(editor, item);
  };
}

function setupApp() {
  mountIcons();
  setupCalendars();
  setTheme(state.theme);
  updateThemeButton();
  $("#themeToggleBtn").onclick = () => {
    toggleTheme();
    updateThemeButton();
  };
  for (const button of $$("[data-tab],[data-go]"))
    button.onclick = () => activateTab(button.dataset.tab || button.dataset.go);
  activateTab("dashboard");
  Object.entries(editors).forEach(setupEditor);
  for (const button of $$("[data-open]")) button.onclick = () => openEditor(button.dataset.open);
  for (const button of $$("[data-close]")) button.onclick = () => button.closest("dialog").close();
  $("#editActiveUserBtn").onclick = () => {
    if (state.currentUser) openEditor("user", state.currentUser);
  };
  for (const button of $$('[id^="reload"],#retry')) button.onclick = refresh;
  $("#logout").onclick = async () => {
    try {
      await usersApi.logout();
      clearCurrentUserId();
      location.replace("/login");
    } catch (error) {
      showToast(error.message, "error");
    }
  };
  const motion = matchMedia("(hover:hover) and (pointer:fine) and (prefers-reduced-motion:no-preference)");
  for (const card of $$(".stat-card")) {
    card.onpointermove = (event) => {
      if (!motion.matches) return;
      const rect = card.getBoundingClientRect();
      const x = (event.clientX - rect.left) / rect.width - 0.5;
      const y = (event.clientY - rect.top) / rect.height - 0.5;
      card.style.transform = `perspective(900px) rotateY(${x * 5}deg) rotateX(${-y * 5}deg) translateY(-2px)`;
    };
    card.onpointerleave = () => (card.style.transform = "");
  }
  refresh();
}
setupApp();
