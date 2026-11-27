import { createContext, useContext, useEffect, useState } from 'react';
import { authApi } from '../services/authApi';

const AuthContext = createContext(null);
function normalizeUser(user) {
  if (!user || !['admin', 'teacher', 'student'].includes(user.role)) throw new Error('Invalid account response');
  return { ...user, email: user.loginId, initials: (user.name || '').trim().split(/\s+/).slice(0, 2).map(word => word[0]?.toUpperCase()).join('') || 'U' };
}

export function AuthProvider({ children }) {
  const [user, setUser] = useState(null);
  const [loading, setLoading] = useState(true);
  useEffect(() => {
    let active = true;
    // Retire only the old demo login; academic demo records are retained.
    try { sessionStorage.removeItem('edusphere_demo_session_v1'); } catch { /* storage disabled */ }
    authApi.me().then(result => { if (active) setUser(normalizeUser(result.user)); })
      .catch(() => { if (active) setUser(null); })
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, []);
  async function signIn(loginId, password) {
    const result = await authApi.login(loginId.trim(), password);
    const profile = normalizeUser(result.user);
    setUser(profile);
    return profile;
  }
  async function signOut() {
    await authApi.logout();
    setUser(null);
  }
  async function changePassword(currentPassword, newPassword) {
    const result = await authApi.changePassword(currentPassword, newPassword);
    setUser(null);
    return result;
  }
  return <AuthContext.Provider value={{ user, loading, signIn, signOut, changePassword, login: signIn, logout: signOut }}>{children}</AuthContext.Provider>;
}
export function useAuth() {
  const context = useContext(AuthContext);
  if (!context) throw new Error('useAuth must be used inside AuthProvider');
  return context;
}
