import { API_BASE } from "./config.js?v=14";

function buildUrl(path, query = {}) {
  const url = new URL(`${API_BASE}${path}`, window.location.origin);

  Object.entries(query).forEach(([key, value]) => {
    if (value === undefined || value === null || value === "") return;
    url.searchParams.set(key, value);
  });

  return url.toString();
}

function normalizeArray(payload) {
  if (Array.isArray(payload)) return payload;
  if (!payload) return [];

  const candidates = [
    payload.items,
    payload.data,
    payload.results,
    payload.rows,
    payload.list,
    payload.transactions,
    payload.categories,
    payload.budgets,
    payload.users,
  ];

  const arrayCandidate = candidates.find(Array.isArray);
  return arrayCandidate ?? [payload];
}

function getErrorMessage(payload, fallback) {
  if (!payload) return fallback;
  return payload.message || payload.massage || payload.error || payload.detail || fallback;
}

function looksLikeHtml(text) {
  return /^\s*<!doctype html/i.test(text) || /^\s*<html/i.test(text);
}

function parseResponseBody(text, response) {
  if (!text) return null;

  try {
    return JSON.parse(text);
  } catch (error) {
    if (response.redirected || looksLikeHtml(text)) {
      throw new Error("Сессия не найдена или истекла. Войдите в аккаунт заново.");
    }

    console.error("Backend вернул невалидный JSON");
    console.error("URL:", response.url);
    console.error("STATUS:", response.status);

    throw new Error("Не удалось прочитать ответ сервера.");
  }
}

async function request(path, options = {}) {
  const { query, body, headers, ...fetchOptions } = options;

  const response = await fetch(buildUrl(path, query), {
    credentials: "include",
    ...fetchOptions,
    headers: {
      ...(body ? { "Content-Type": "application/json" } : {}),
      ...headers,
    },
    body: body ? JSON.stringify(body) : undefined,
  }).catch(() => {
    throw new Error("Сервер недоступен. Проверьте подключение и повторите попытку.");
  });

  if (response.redirected && !response.url.includes(API_BASE)) {
    window.location.href = "/login";
    throw new Error("Нужно войти в аккаунт");
  }

  if (response.status === 204) return null;

  const text = await response.text();
  const payload = parseResponseBody(text, response);

  if (!response.ok) {
    if (path === "/users/login" && response.status === 401) throw new Error("Проверьте почту и пароль.");
    if (!path.startsWith("/users/") && (response.status === 401 || response.status === 403)) {
      window.location.href = "/login";
    }
    if (path.startsWith("/budget")) {
      if (response.status === 409) throw new Error("Бюджет для этой категории и периода уже существует.");
      if (response.status >= 500)
        throw new Error("Сервис бюджетов временно недоступен. Повторите попытку позже.");
    }
    throw new Error(getErrorMessage(payload, `Ошибка запроса: ${response.status}`));
  }

  return payload;
}

export const usersApi = {
  logout() {
    return request("/users/logout", { method: "POST" });
  },
  async list(query = {}) {
    return normalizeArray(await request("/users", { query }));
  },

  async create(data) {
    return request("/users/register", {
      method: "POST",
      body: data,
    });
  },

  async login(data) {
    return request("/users/login", {
      method: "POST",
      body: data,
    });
  },

  async get() {
    return request(`/users`);
  },

  async update(data) {
    return request(`/users`, {
      method: "PATCH",
      body: data,
    });
  },

  async delete(id) {
    return request(`/users`, {
      method: "DELETE",
    });
  },
};

export const categoriesApi = {
  async list() {
    return normalizeArray(await request("/category"));
  },

  async create(data) {
    return request("/category", {
      method: "POST",
      body: data,
    });
  },

  async get(id) {
    return request(`/category/${id}`);
  },

  async update(id, data) {
    return request(`/category/${id}`, {
      method: "PATCH",
      body: data,
    });
  },

  async delete(id) {
    return request(`/category/${id}`, {
      method: "DELETE",
    });
  },
};

export const transactionsApi = {
  async list(query = {}) {
    return normalizeArray(await request("/transactions", { query }));
  },

  async create(data) {
    return request("/transactions", {
      method: "POST",
      body: data,
    });
  },

  async get(id) {
    return request(`/transactions/${id}`);
  },

  async update(id, data) {
    return request(`/transactions/${id}`, {
      method: "PATCH",
      body: data,
    });
  },

  async delete(id) {
    return request(`/transactions/${id}`, {
      method: "DELETE",
    });
  },
};

export const budgetsApi = {
  async status(id) {
    return (await request("/budget/status", { query: { id } })).status;
  },
  async list(query = {}) {
    return normalizeArray(await request("/budget", { query }));
  },

  async create(data) {
    return request("/budget", {
      method: "POST",
      body: data,
    });
  },

  async get(id) {
    return request(`/budget/${encodeURIComponent(id)}`);
  },

  async update(id, data) {
    return request(`/budget/${encodeURIComponent(id)}`, {
      method: "PATCH",
      body: data,
    });
  },

  async delete(id) {
    return request(`/budget/${encodeURIComponent(id)}`, {
      method: "DELETE",
    });
  },
};

export const statsApi = {
  async get(query = {}) {
    return request("/static", { query });
  },
};
