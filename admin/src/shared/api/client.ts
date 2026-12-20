import axios from "axios";
import {
  adminCSRFToken,
  clearAdminSession,
  getAdminAccessToken,
} from "../../modules/identity/session";
import { parseAPIError } from "./error";

const api = axios.create({
  baseURL: "/api/v1",
  timeout: 10000,
  withCredentials: true,
  headers: {
    "Content-Type": "application/json",
    "X-CampusOS-Client": "browser",
  },
});

api.interceptors.request.use((config) => {
  const token = getAdminAccessToken();
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  const method = (config.method || "get").toLowerCase();
  if (!["get", "head", "options"].includes(method)) {
    const csrf = adminCSRFToken();
    if (csrf) config.headers["X-Admin-CSRF-Token"] = csrf;
  }
  return config;
});

api.interceptors.response.use(
  (response) => response.data,
  async (error) => {
    // Binary exports still return the standard JSON envelope on failure.
    if (error.response?.data instanceof Blob && error.response.data.size <= 65536 && error.response.data.type.includes("application/json")) {
      try { error.response.data = JSON.parse(await error.response.data.text()); } catch { /* retain the original error */ }
    }
    const requestPath = String(error.config?.url || "");
    const isBootstrapAuthRequest = [
      "/admin/identity/login",
      "/admin/identity/refresh",
      "/admin/identity/me",
    ].includes(requestPath);
    const requiresStepUp =
      error.response?.data?.error?.code === "identity.mfa.step_up_required" &&
      !requestPath.includes("/admin/identity/mfa/step-up") &&
      !requestPath.includes("/identity/mfa-policy");
    if (requiresStepUp)
      window.dispatchEvent(new Event("campusos:admin-mfa-step-up-required"));
    if (error.response?.status === 401 && !isBootstrapAuthRequest) {
      clearAdminSession();
      window.dispatchEvent(new Event("campusos:admin-session-expired"));
      if (window.location.pathname !== "/login")
        window.location.assign("/login");
    }
    return Promise.reject(
      parseAPIError(error.response?.data || error, error.response?.status),
    );
  },
);

export default api;
