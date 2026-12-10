
import { createContext, useContext, useState } from "react";
import api from "../services/api";

const AuthContext = createContext();

function getUserFromToken(token) {
  try {
    const payload = token.split(".")[1];
    const base64 = payload.replace(/-/g, "+").replace(/_/g, "/");
    const decoded = JSON.parse(atob(base64));

    return {
      id: decoded.user_id,
      email: decoded.email,
      role: decoded.role,
    };
  } catch {
    return null;
  }
}

export function AuthProvider({ children }) {
  const [token, setToken] = useState(
    () => localStorage.getItem("token")
  );

  const [user, setUser] = useState(() =>
    token ? getUserFromToken(token) : null
  );

  async function login(email, password) {
    const response = await api.post("/login", { email, password });

    const newToken = response.data.token;
    const loggedInUser = getUserFromToken(newToken);

    if (!loggedInUser) {
      throw new Error("Unable to read user details from token.");
    }

    localStorage.setItem("token", newToken);
    setToken(newToken);
    setUser(loggedInUser);

    return loggedInUser;
  }

  function logout() {
    localStorage.removeItem("token");
    setToken(null);
    setUser(null);
  }

  return (
    <AuthContext.Provider
      value={{
        user,
        token,
        isAuthenticated: Boolean(token && user),
        login,
        logout,
      }}
    >
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth() {
  return useContext(AuthContext);
}
