import { updateLandscape } from "./scenes.js";
import { icon } from "./icons.js";
import { drawShares, drawTrend } from "./charts.js";
import { TRANSACTION_TYPES } from "./config.js?v=14";
import {
  getCategoryId,
  getCategoryName,
  getCategoryTitle,
  getUserEmail,
  getUserFullName,
  getUserId,
  getUserPhone,
  getUserTimeAdd,
  state,
} from "./state.js?v=14";
import { nowToLocalDateTimeInputValue, toLocalDateTimeInputValue } from "./validators.js?v=14";

const formatter = new Intl.NumberFormat("ru-RU", {
  style: "currency",
  currency: "RUB",
  maximumFractionDigits: 0,
});

export function $(selector, root = document) {
  return root.querySelector(selector);
}

export function $$(selector, root = document) {
  return [...root.querySelectorAll(selector)];
}

export function formatMoney(value) {
  return formatter.format(Number(value) || 0);
}

export function formatDate(value) {
  if (!value) return "—";

  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "—";

  return date.toLocaleString("ru-RU", {
    dateStyle: "short",
    timeStyle: "short",
  });
}

export function escapeHtml(value) {
  return String(value ?? "")
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#039;");
}

export function getTransactionTypeLabel(type) {
  if (type === TRANSACTION_TYPES.expense || String(type).toLowerCase().includes("expenditure")) {
    return "Расход";
  }

  if (type === TRANSACTION_TYPES.income || String(type).toLowerCase().includes("income")) {
    return "Доход";
  }

  return type || "—";
}

export function getTransactionTypeBadge(type) {
  const label = getTransactionTypeLabel(type);
  const className =
    label === "Расход"
      ? "badge badge-expense"
      : label === "Доход"
        ? "badge badge-income"
        : "badge badge-neutral";

  return `<span class="${className}">${escapeHtml(label)}</span>`;
}

export function showToast(message, type = "success") {
  const root = $("#toastRoot");
  if (!root) return;

  const toast = document.createElement("div");
  toast.className = `toast toast-${type}`;
  toast.textContent = message;

  root.querySelector(".toast-success")?.remove();
  if (root.childElementCount >= 2) root.firstElementChild.remove();
  root.append(toast);

  window.setTimeout(
    () => {
      toast.remove();
    },
    type === "success" ? 2100 : 5000,
  );
}

export function setLoading(element, isLoading) {
  if (!element) return;
  element.classList.toggle("loading", isLoading);
  $("main").inert = isLoading;
  $("main").setAttribute("aria-busy", String(isLoading));
}

export function updateThemeButton() {
  const button = $("#themeToggleBtn");
  if (!button) return;

  button.innerHTML = icon(state.theme === "dark" ? "sun" : "moon");
  button.setAttribute("aria-label", state.theme === "dark" ? "Светлая тема" : "Тёмная тема");
  button.setAttribute("aria-pressed", String(state.theme === "dark"));
}

export function renderCategorySelects() {
  const selects = [
    $("#transactionCategoryId"),
    $("#filterCategoryId"),
    $("#statsCategoryId"),
    $("#budgetCategoryId"),
  ].filter(Boolean);

  selects.forEach((select) => {
    const currentValue = select.value;
    const firstOptionText =
      select.id === "transactionCategoryId" || select.id === "budgetCategoryId"
        ? "Выберите категорию"
        : "Все категории";

    select.innerHTML = `<option value="">${firstOptionText}</option>`;

    state.categories.forEach((category) => {
      const categoryId = getCategoryId(category);
      if (!categoryId) return;

      const option = document.createElement("option");
      option.value = categoryId;
      option.textContent = getCategoryTitle(category) ?? `Категория #${categoryId}`;
      select.append(option);
    });

    if ([...select.options].some((option) => option.value === currentValue)) {
      select.value = currentValue;
    }
  });
}

const plural = new Intl.PluralRules("ru-RU");
function countLabel(n) {
  return n + " " + { one: "запись", few: "записи", many: "записей" }[plural.select(n)];
}

function appendRow(tbody, row) {
  const headers = tbody.closest("table").querySelectorAll("th");
  [...row.cells].forEach((cell, i) => (cell.dataset.label = headers[i].textContent));
  tbody.append(row);
}

export function renderCategories() {
  const tbody = $("#categoriesTbody");
  const count = $("#categoriesCount");
  const template = $("#categoryRowTemplate");

  const categories = Array.isArray(state.categories) ? state.categories : [];

  if (count) count.textContent = countLabel(categories.length);
  if (!tbody || !template) return;

  tbody.innerHTML = "";

  if (!categories.length) {
    tbody.innerHTML = `<tr><td colspan="3" class="empty-cell">Категории пока не созданы.</td></tr>`;
    return;
  }

  categories.forEach((category) => {
    const categoryId = getCategoryId(category);
    const row = template.content.firstElementChild.cloneNode(true);
    row.dataset.id = categoryId ?? "";
    row.querySelector('[data-cell="id"]').textContent = categoryId ?? "—";
    row.querySelector('[data-cell="category_name"]').textContent = getCategoryTitle(category) ?? "—";
    appendRow(tbody, row);
  });
}

export function renderTransactions(transactions = state.transactions) {
  const tbody = $("#transactionsTbody");
  const count = $("#transactionsCount");
  const template = $("#transactionRowTemplate");

  const list = Array.isArray(transactions) ? transactions : transactions ? [transactions] : [];

  if (count) count.textContent = countLabel(list.length);
  if (!tbody || !template) return;

  tbody.innerHTML = "";

  if (!list.length) {
    tbody.innerHTML = `<tr><td colspan="8" class="empty-cell">Операции не найдены.</td></tr>`;
    return;
  }

  list.forEach((transaction) => {
    const transactionId = transaction.id ?? transaction.ID ?? transaction.Id;
    const categoryId =
      transaction.category_id ?? transaction.categoryId ?? transaction.CategoryID ?? transaction.CategoryId;
    const timeChange = transaction.time_change ?? transaction.timeChange ?? transaction.TimeChange;

    const row = template.content.firstElementChild.cloneNode(true);
    row.dataset.id = transactionId ?? "";
    row.querySelector('[data-cell="id"]').textContent = transactionId ?? "—";
    row.querySelector('[data-cell="date"]').textContent = formatDate(transaction.date ?? transaction.Date);
    row.querySelector('[data-cell="type"]').innerHTML = getTransactionTypeBadge(
      transaction.type ?? transaction.Type,
    );
    row.querySelector('[data-cell="category"]').textContent = getCategoryName(categoryId);
    row.querySelector('[data-cell="sum"]').textContent = formatMoney(transaction.sum ?? transaction.Sum);
    row.querySelector('[data-cell="comments"]').textContent =
      transaction.comments ?? transaction.Comments ?? "—";
    row.querySelector('[data-cell="time_change"]').textContent = formatDate(timeChange);
    appendRow(tbody, row);
  });
}

function getInitials(name) {
  const parts = String(name || "")
    .trim()
    .split(/\s+/)
    .filter(Boolean);

  if (!parts.length) return "?";

  return parts
    .slice(0, 2)
    .map((part) => part[0]?.toUpperCase() ?? "")
    .join("");
}

export function renderProfile() {
  const user = state.currentUser;
  const profileName = $("#profileName");
  const profileEmail = $("#profileEmail");
  const profileEmailMeta = $("#profileEmailMeta");
  const profilePhone = $("#profilePhone");
  const profileCreated = $("#profileCreated");
  const profileAvatar = $("#profileAvatar");
  const profileBadge = $("#profileActiveBadge");
  const headerAvatar = $("#headerAvatar");

  if (!user) {
    if (profileName) profileName.textContent = "Профиль не загружен";
    if (profileEmail) profileEmail.textContent = "Войдите в аккаунт, чтобы увидеть личную информацию.";
    if (profileEmailMeta) profileEmailMeta.textContent = "—";
    if (profilePhone) profilePhone.textContent = "—";
    if (profileCreated) profileCreated.textContent = "—";
    if (profileAvatar) profileAvatar.textContent = "?";
    if (headerAvatar) headerAvatar.textContent = "?";
    if (profileBadge) {
      profileBadge.textContent = "Нет сессии";
      profileBadge.className = "badge badge-warning";
    }
    return;
  }

  const name = getUserFullName(user) ?? "Пользователь";
  const email = getUserEmail(user) ?? "Email не указан";
  const initials = getInitials(name);

  if (profileName) profileName.textContent = name;
  if (profileEmail) profileEmail.textContent = email;
  if (profileEmailMeta) profileEmailMeta.textContent = email;
  if (profilePhone) profilePhone.textContent = getUserPhone(user) ?? "—";
  if (profileCreated) profileCreated.textContent = formatDate(getUserTimeAdd(user));
  if (profileAvatar) profileAvatar.textContent = initials;
  if (headerAvatar) {
    headerAvatar.textContent = initials;
    headerAvatar.title = name + " · " + email;
  }
  if (profileBadge) {
    profileBadge.textContent = "Активный";
    profileBadge.className = "badge badge-positive";
  }
}

export function renderUsers() {
  renderProfile();
}

function recentIcon(name, income) {
  if (income) return "in";
  if (/ед[аы]|кофе|кафе|ресторан/i.test(name)) return "cup";
  if (/транспорт|такси|авто/i.test(name)) return "car";
  if (/дом|жиль|аренд/i.test(name)) return "home";
  if (/покуп|продукт|одежд/i.test(name)) return "bag";
  return "categories";
}

function renderRecent(rows) {
  const root = $("#recent");
  root.replaceChildren();
  if (!rows.length) {
    root.innerHTML = '<p class="empty-state">Нет операций за выбранный период</p>';
    return;
  }
  for (const item of rows.slice(0, 5)) {
    const category = getCategoryName(item.category_id);
    const income = item.type === TRANSACTION_TYPES.income;
    const node = document.createElement("div");
    node.className = "recent-row " + (income ? "income" : "expense");
    node.innerHTML = `<span>${icon(recentIcon(category, income))}</span>
    <div><b>${escapeHtml(item.comments || category)}</b><small>${escapeHtml(category)}</small></div>
    <div><b>${income ? "+" : "−"}${formatMoney(item.sum)}</b><small>${new Date(item.date).toLocaleDateString("ru-RU", { day: "numeric", month: "short" })}</small></div>`;
    root.append(node);
  }
}

export function renderStats(rows) {
  const stats = state.stats;
  updateLandscape(stats);
  const fields = {
    Income: stats.sum_income,
    Expense: stats.sum_expenditure,
    Difference: stats.difference,
    AvgIncome: stats.avg_income,
    AvgExpense: stats.avg_expenditure,
    MaxIncome: stats.max_income,
    MaxExpense: stats.max_expenditure,
  };
  for (const [key, value] of Object.entries(fields)) {
    const el = $("#stat" + key);
    const next = formatMoney(value);
    if (el.textContent !== next) {
      el.textContent = next;
      el.classList.add("changed");
      el.onanimationend = () => el.classList.remove("changed");
    }
  }
  $("#statCount").textContent = stats.count_operation;
  $("#statCostCategory").textContent = stats.cost_category || "—";
  const { from, to, category_id } = state.filters.stats;
  const date = (value) => value.split("-").reverse().join(".");
  const range = [from && "с " + date(from), to && "по " + date(to)].filter(Boolean).join(" ");
  $("#period").textContent =
    [range, category_id && getCategoryName(category_id)].filter(Boolean).join(" · ") || "Всё время";
  drawShares($("#categoryShareList"), stats, formatMoney);
  drawTrend($("#incomePlot"), rows, TRANSACTION_TYPES.income, formatMoney);
  drawTrend($("#expensePlot"), rows, TRANSACTION_TYPES.expense, formatMoney);
  renderRecent(rows);
}

export function fillTransactionForm(transaction) {
  $("#transactionId").value = transaction.id ?? transaction.ID ?? transaction.Id ?? "";
  $("#transactionType").value = transaction.type ?? transaction.Type ?? "Expenditure";
  $("#transactionSum").value = transaction.sum ?? transaction.Sum ?? "";
  $("#transactionDate").value = toLocalDateTimeInputValue(transaction.date ?? transaction.Date);
  $("#transactionCategoryId").value =
    transaction.category_id ??
    transaction.categoryId ??
    transaction.CategoryID ??
    transaction.CategoryId ??
    "";
  $("#transactionComments").value = transaction.comments ?? transaction.Comments ?? "";
  $("#saveTransactionBtn").textContent = "Сохранить изменения";
}

export function fillCategoryForm(category) {
  $("#categoryId").value = getCategoryId(category) ?? "";
  $("#categoryName").value = getCategoryTitle(category) ?? "";
}

export function fillUserForm(user) {
  $("#userId").value = getUserId(user) ?? "";
  $("#userFullName").value = getUserFullName(user) ?? "";
  $("#userEmail").value = getUserEmail(user) ?? "";
  $("#userPhone").value = getUserPhone(user) ?? "";
  $("#saveUserBtn").textContent = "Сохранить профиль";
}

export function resetTransactionForm() {
  $("#transactionForm").reset();
  $("#transactionId").value = "";
  $("#saveTransactionBtn").textContent = "Сохранить";
  $("#transactionDate").value = nowToLocalDateTimeInputValue();
}

export function resetCategoryForm() {
  $("#categoryForm").reset();
  $("#categoryId").value = "";
}
