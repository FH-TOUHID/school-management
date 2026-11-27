import { Navigate, Outlet, useLocation } from 'react-router-dom';
import { getHomeRoute } from '../auth/routes';
import { useAuth } from '../context/AuthContext';

export default function RequireRole({ role, allowPasswordChange = false }) {
  const { user, loading } = useAuth();
  const location = useLocation();
  if (loading) return <main id="main-content" role="status" className="min-h-screen grid place-items-center bg-[#F4F4F5]">Checking your session…</main>;
  if (!user) return <Navigate to="/login" state={{ from: location.pathname }} replace />;
  if (user.mustChangePassword && !allowPasswordChange) return <Navigate to="/change-password" replace />;
  if (role && user.role !== role) return <Navigate to={getHomeRoute(user.role)} replace />;
  return <Outlet />;
}
