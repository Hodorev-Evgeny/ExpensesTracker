import { STORAGE_KEYS, THEMES } from "./config.js?v=14";

function readThemeFromStorage() {
  const savedTheme = localStorage.getItem(STORAGE_KEYS.theme);
  return Object.values(THEMES).includes(savedTheme) ? savedTheme : THEMES.light;
}

export const state = {
  userId: null,
  currentUser: null,
  theme: readThemeFromStorage(),
  categories: [],
  transactions: [],
  budgets: [],
  stats: null,
  filters: {
    transactions: {},
    stats: {},
  },
};

export function setCurrentUser(userId, user = null) {
  const nextId = Number(userId);
  if (!Number.isFinite(nextId) || nextId <= 0) {
    throw new Error("Не удалось определить пользователя из сессии");
  }

  state.userId = nextId;
  state.currentUser = user;
}

export function setTheme(theme) {
  state.theme = theme === THEMES.dark ? THEMES.dark : THEMES.light;
  localStorage.setItem(STORAGE_KEYS.theme, state.theme);
  document.documentElement.dataset.theme = state.theme;
}

export function toggleTheme() {
  setTheme(state.theme === THEMES.dark ? THEMES.light : THEMES.dark);
  return state.theme;
}

export function getCategoryId(category) {
  return category?.id ?? category?.ID ?? category?.Id;
}

export function getCategoryTitle(category) {
  return (
    category?.category_name ??
    category?.categoryName ??
    category?.CategoryName ??
    category?.title ??
    category?.Title ??
    category?.name ??
    category?.Name
  );
}

export function getCategoryUserId(category) {
  return category?.user_id ?? category?.userId ?? category?.UserID ?? category?.UserId;
}

export function getCategoryName(categoryId) {
  const category = state.categories.find((item) => Number(getCategoryId(item)) === Number(categoryId));
  return getCategoryTitle(category) ?? (categoryId ? `Категория #${categoryId}` : "—");
}

export function getUserId(user) {
  return user?.id ?? user?.ID ?? user?.Id;
}

export function getUserFullName(user) {
  return user?.full_name ?? user?.fullName ?? user?.FullName ?? user?.name ?? user?.Name;
}

export function getUserEmail(user) {
  return user?.email ?? user?.Email;
}

export function getUserPhone(user) {
  return user?.phone ?? user?.Phone;
}

export function getUserTimeAdd(user) {
  return user?.time_add ?? user?.timeAdd ?? user?.TimeAdd;
}
