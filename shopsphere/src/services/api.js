
import axios from "axios";

const api = axios.create({
  // baseURL: "http://localhost:8080/api",
  baseURL: import.meta.env.VITE_API_URL,
  headers: {
    "Content-Type": "application/json",
  },
});

// Attach JWT token to requests
api.interceptors.request.use((config) => {
  const token = localStorage.getItem("token");

  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }

  return config;
});

// Automatically retry failed GET requests
api.interceptors.response.use(
  (response) => response,
  async (error) => {
    const config = error.config;

    if (!config || config.method?.toLowerCase() !== "get") {
      return Promise.reject(error);
    }

    config.retryCount = config.retryCount || 0;

    const shouldRetry =
      !error.response ||
      [502, 503, 504].includes(error.response.status);

    const maxRetries = 5;

    if (shouldRetry && config.retryCount < maxRetries) {
      config.retryCount++;

      const delay = config.retryCount * 5000;

      await new Promise((resolve) => setTimeout(resolve, delay));

      return api(config);
    }

    return Promise.reject(error);
  }
);

export default api;
