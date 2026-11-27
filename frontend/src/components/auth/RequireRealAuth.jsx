import { Navigate, Outlet, useLocation } from "react-router-dom";
import { useRealAuth } from "../../context/RealAuthContext";

export { getHomeRoute as homeForRole } from "../../auth/routes";
import { getHomeRoute as homeForRole } from "../../auth/routes";

export default function RequireRealAuth({ allowedRoles = [], children }) {
  const { user, loading } = useRealAuth();
  const location = useLocation();
  if (loading) return (
    <main className="min-h-screen grid place-items-center bg-[#F4F4F5] text-[#18181B]" role="status">
      Loading your workspace…
    </main>
  );
  if (!user) return <Navigate to="/login" replace state={{ from: location.pathname }} />;
  if (user.mustChangePassword && location.pathname !== "/change-password") {
    return <Navigate to="/change-password" replace />;
  }
  if (allowedRoles.length && !allowedRoles.includes(user.role)) {
    return <Navigate to={homeForRole(user.role)} replace />;
  }
  return children ?? <Outlet />;
}
