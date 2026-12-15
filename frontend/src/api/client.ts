import axios from "axios";

type TokenGetter = () => string | null;
type RefreshHandler = () => Promise<string | null>;
type UnauthorizedHandler = () => void;

let getAccessToken: TokenGetter = () => null;
let refreshSession: RefreshHandler = async () => null;
let onUnauthorized: UnauthorizedHandler = () => undefined;
let refreshPromise: Promise<string | null> | null = null;

export function configureAuthClient(opts: {
  getAccessToken: TokenGetter;
  refreshSession: RefreshHandler;
  onUnauthorized: UnauthorizedHandler;
}) {
  getAccessToken = opts.getAccessToken;
  refreshSession = opts.refreshSession;
  onUnauthorized = opts.onUnauthorized;
}

export const apiClient = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL ?? "/api/v1",
  timeout: 10000,
});

apiClient.interceptors.request.use((config) => {
  const token = getAccessToken();
  if (token) {
    config.headers = config.headers ?? {};
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

apiClient.interceptors.response.use(
  (response) => response,
  async (error) => {
    const status = error?.response?.status;
    const original = error?.config;
    const url = String(original?.url ?? "");
    const isAuthEndpoint = url.includes("/auth/login") || url.includes("/auth/refresh");
    if (status !== 401 || !original || original._retry || isAuthEndpoint) {
      return Promise.reject(error);
    }
    original._retry = true;
    if (!refreshPromise) {
      refreshPromise = refreshSession().finally(() => {
        refreshPromise = null;
      });
    }
    const newToken = await refreshPromise;
    if (!newToken) {
      onUnauthorized();
      return Promise.reject(error);
    }
    original.headers = original.headers ?? {};
    original.headers.Authorization = `Bearer ${newToken}`;
    return apiClient(original);
  },
);
