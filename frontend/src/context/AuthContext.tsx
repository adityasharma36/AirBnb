import { createContext, useCallback, useContext, useEffect, useState, type ReactNode } from 'react';
import { authApi } from '../api/auth.api';
import { setUnauthorizedHandler, tokenStorage } from '../api/client';
import type { LoginPayload, RegisterPayload, Role, User } from '../types/auth';

interface AuthContextValue {
  user: User | null;
  roles: Role[];
  isAuthenticated: boolean;
  isAdmin: boolean;
  loading: boolean;
  login: (payload: LoginPayload) => Promise<void>;
  register: (payload: RegisterPayload) => Promise<User>;
  logout: () => Promise<void>;
  refreshSession: () => Promise<void>;
}

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(null);
  const [roles, setRoles] = useState<Role[]>([]);
  const [loading, setLoading] = useState(true);

  const clearSession = useCallback(() => {
    setUser(null);
    setRoles([]);
  }, []);

  const loadCurrentUser = useCallback(async () => {
    const profile = await authApi.getProfile();
    setUser(profile);
    try {
      const userRoles = await authApi.getMyRoles();
      setRoles(userRoles);
    } catch {
      setRoles([]);
    }
  }, []);

  const refreshSession = useCallback(async () => {
    const tokens = await authApi.refresh();
    if (!tokens) {
      clearSession();
      throw new Error('Session expired. Please sign in again.');
    }
    await loadCurrentUser();
  }, [clearSession, loadCurrentUser]);

  useEffect(() => {
    setUnauthorizedHandler(clearSession);
    return () => setUnauthorizedHandler(null);
  }, [clearSession]);

  useEffect(() => {
    let active = true;

    async function bootstrap() {
      const hasToken = tokenStorage.getAccessToken() || tokenStorage.getRefreshToken();
      if (!hasToken) {
        if (active) setLoading(false);
        return;
      }

      try {
        await loadCurrentUser();
      } catch {
        tokenStorage.clear();
        if (active) clearSession();
      } finally {
        if (active) setLoading(false);
      }
    }

    bootstrap();
    return () => {
      active = false;
    };
  }, [clearSession, loadCurrentUser]);

  const login = useCallback(
    async (payload: LoginPayload) => {
      await authApi.login(payload);
      await loadCurrentUser();
    },
    [loadCurrentUser]
  );

  const register = useCallback(async (payload: RegisterPayload) => {
    return await authApi.register(payload);
  }, []);

  const logout = useCallback(async () => {
    await authApi.logout();
    clearSession();
  }, [clearSession]);

  const isAdmin = roles.some((role) => role.Name?.toLowerCase() === 'admin');

  return (
    <AuthContext.Provider
      value={{
        user,
        roles,
        isAuthenticated: Boolean(user),
        isAdmin,
        loading,
        login,
        register,
        logout,
        refreshSession,
      }}
    >
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth() {
  const ctx = useContext(AuthContext);
  if (!ctx) {
    throw new Error('useAuth must be used within AuthProvider');
  }
  return ctx;
}
