import { demoMode, workspaceApiPath } from '../utils/demoMode.mjs';

// Checkpoint 2: all requests include the HttpOnly session cookie automatically.
// Do not store authentication tokens or passwords in localStorage/sessionStorage.
const BASE_URL = (import.meta.env.VITE_API_BASE_URL || "http://localhost:8080").replace(/\/$/, "");

export async function apiRequest(path, options = {}) {
  const method = (options.method || "GET").toUpperCase();
  const headers = { ...options.headers };
  if (options.body !== undefined) headers["Content-Type"] = "application/json";
  if (method !== "GET" && method !== "HEAD") headers["X-Requested-With"] = "XMLHttpRequest";

  let response;
  try {
    response = await fetch(`${BASE_URL}${workspaceApiPath(path, demoMode)}`, {
      ...options,
      method,
      credentials: "include",
      headers,
      body: options.body === undefined ? undefined : JSON.stringify(options.body),
    });
  } catch {
    throw new Error("Cannot reach the Go backend. Is it running on port 8080?");
  }
  const result = await response.json().catch(() => ({}));
  if (!response.ok) throw new Error(result.error || `Request failed (${response.status})`);
  return result;
}

export const authApi = {
  me: () => apiRequest("/api/auth/me"),
  login: (loginId, password) => apiRequest("/api/auth/login", { method: "POST", body: { loginId, password } }),
  logout: () => apiRequest("/api/auth/logout", { method: "POST", body: {} }),
  changePassword: (currentPassword, newPassword) => apiRequest("/api/auth/change-password", {
    method: "POST", body: { currentPassword, newPassword },
  }),
  createAccount: (account) => apiRequest("/api/admin/users", { method: "POST", body: account }),
  listAccounts: () => apiRequest("/api/admin/users"),
  deleteAccount: (id) => apiRequest(`/api/admin/users/${encodeURIComponent(id)}`, { method: "DELETE" }),
};
