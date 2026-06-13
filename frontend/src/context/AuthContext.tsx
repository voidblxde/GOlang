import { createContext, useContext, useMemo, useState, type ReactNode } from 'react';
import { api, setToken } from '@/api/client';
import type { AuthResponse, User } from '@/api/types';

interface AuthContextValue {
  user: User | null;
  isAuthenticated: boolean;
  login: (email: string, password: string) => Promise<void>;
  register: (username: string, email: string, password: string) => Promise<void>;
  logout: () => void;
}

const AuthContext = createContext<AuthContextValue | null>(null);

function loadUser(): User | null {
  const raw = localStorage.getItem('user');
  if (!raw) return null;
  try {
    return JSON.parse(raw) as User;
  } catch {
    return null;
  }
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(loadUser);

  const value = useMemo<AuthContextValue>(
    () => ({
      user,
      isAuthenticated: !!user && !!localStorage.getItem('token'),
      async login(email, password) {
        const res = await api.post<AuthResponse>('/login', { email, password });
        setToken(res.token);
        localStorage.setItem('user', JSON.stringify(res.user));
        setUser(res.user);
      },
      async register(username, email, password) {
        const res = await api.post<AuthResponse>('/register', { username, email, password });
        setToken(res.token);
        localStorage.setItem('user', JSON.stringify(res.user));
        setUser(res.user);
      },
      logout() {
        setToken(null);
        localStorage.removeItem('user');
        setUser(null);
      },
    }),
    [user],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error('useAuth outside AuthProvider');
  return ctx;
}
