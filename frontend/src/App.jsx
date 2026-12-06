import { lazy, Suspense } from 'react';
import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom';
import { getHomeRoute } from './auth/routes';
import RequireRole from './components/RequireRole';
import { demoMode } from './utils/demoMode.mjs';
import { AuthProvider } from './context/AuthContext';
import { useAuth } from './context/useAuth';
import DashboardLayout from './layouts/DashboardLayout';
import PortalLayout from './layouts/PortalLayout';
import { SchoolProvider } from './context/SchoolContext';
import { OperationsProvider } from './context/OperationsContext';



const AuthorityDashboard = lazy(() => import('./pages/AuthorityPages').then(m => ({default:m.AuthorityDashboard})));
const AuthoritySetupPage = lazy(() => import('./pages/AuthorityPages').then(m => ({default:m.AuthoritySetupPage})));
const AuthorityRecoveryPage = lazy(() => import('./pages/AuthorityPages').then(m => ({default:m.AuthorityRecoveryPage})));
const AdminDashboard = lazy(() => import('./pages/AdminDashboard'));
const LoginPage = lazy(() => import('./pages/LoginPage'));
const RealChangePasswordPage = lazy(() => import('./pages/RealChangePasswordPage'));
const AdminCreateAccountPanel = lazy(() => import('./pages/AdminCreateAccountPanel'));
const TeacherPortal = lazy(() => import('./pages/portal/TeacherPortal'));
const StudentPortal = lazy(() => import('./pages/portal/StudentPortal'));
const StudentsPage = lazy(() => import('./pages/StudentsPage'));
const TeachersPage = lazy(() => import('./pages/TeachersPage'));
const AcademicsPage = lazy(() => import('./pages/AcademicsPage'));
const AttendancePage = lazy(() => import('./pages/AttendancePage'));
const RoutinePage = lazy(() => import('./pages/RoutinePage'));
const ExamsPage = lazy(() => import('./pages/ExamsPage'));
const NoticesPage = lazy(() => import('./pages/NoticesPage'));
const HelpPage = lazy(() => import('./pages/HelpPage'));

function Page({children}) {
  return <Suspense fallback={<div role="status" className="flex min-h-[45vh] items-center justify-center gap-3 p-6 text-sm font-medium text-zinc-600"><span aria-hidden="true" className="size-5 animate-spin rounded-full border-2 border-zinc-300 border-t-[#65A30D] motion-reduce:animate-none"/>Loading workspace…</div>}>{children}</Suspense>;
}

function HomeRedirect() {
  const { user, loading } = useAuth();
  if (loading) return <main id="main-content" role="status" className="min-h-screen grid place-items-center">Checking your session…</main>;
  return <Navigate to={user ? (user.mustChangePassword ? "/change-password" : getHomeRoute(user.role)) : '/login'} replace />;
}

function AppRoutes() {
  return (
    <Routes>
      <Route path="/login" element={<Page><LoginPage/></Page>}/>
      <Route path="/authority/setup" element={<Page><AuthoritySetupPage/></Page>}/>
      <Route path="/authority/recovery" element={<Page><AuthorityRecoveryPage/></Page>}/>
      <Route element={<RequireRole role="super_admin"/>}>
        <Route path="/super_admin/dashboard" element={<Page><AuthorityDashboard/></Page>}/>
      </Route>
      <Route element={<RequireRole allowPasswordChange/>}>
        <Route path="/change-password" element={<Page><RealChangePasswordPage/></Page>}/>
      </Route>
      <Route element={<RequireRole role="admin"/>}>
        <Route element={<DashboardLayout/>}>
          <Route path="/admin/dashboard" element={<Page><AdminDashboard/></Page>}/>
          <Route path="/admin/accounts" element={<Page><AdminCreateAccountPanel/></Page>}/>
          <Route path="/admin/students" element={<Page><StudentsPage/></Page>}/>
          <Route path="/admin/teachers" element={<Page><TeachersPage/></Page>}/>
          <Route path="/admin/academics" element={<Page><AcademicsPage/></Page>}/>
          <Route path="/admin/attendance" element={<Page><AttendancePage/></Page>}/>
          <Route path="/admin/routine" element={<Page><RoutinePage/></Page>}/>
          <Route path="/admin/exams" element={<Page><ExamsPage/></Page>}/>
          <Route path="/admin/notices" element={<Page><NoticesPage/></Page>}/>
          <Route path="/admin/settings" element={<Navigate to="/admin/academics" replace/>}/>
          <Route path="/admin/help" element={<Page><HelpPage/></Page>}/>
        </Route>
      </Route>
      <Route element={<RequireRole role="teacher"/>}>
        <Route element={<PortalLayout/>}>
          {['dashboard','classes','attendance','marks','routine','notices','profile'].map(view =>
            <Route key={view} path={`/teacher/${view}`} element={<Page><TeacherPortal view={view}/></Page>}/>
          )}
        </Route>
      </Route>
      <Route element={<RequireRole role="student"/>}>
        <Route element={<PortalLayout/>}>
          {['dashboard','profile','attendance','routine','results','notices'].map(view =>
            <Route key={view} path={`/student/${view}`} element={<Page><StudentPortal view={view}/></Page>}/>
          )}
        </Route>
      </Route>
      <Route path="*" element={<HomeRedirect/>}/>
    </Routes>
  );
}

export default function App() {
  return <BrowserRouter basename={demoMode ? "/demo" : "/"}><a
    href="#main-content"
    className="sr-only focus:not-sr-only focus:fixed focus:left-4 focus:top-4 focus:z-[200] focus:rounded-xl focus:bg-[#A3E635] focus:px-4 focus:py-3 focus:text-sm focus:font-bold focus:text-[#18181B] focus:shadow-xl"
  >
    Skip to main content
  </a><AuthProvider><SchoolProvider><OperationsProvider><AppRoutes/></OperationsProvider></SchoolProvider></AuthProvider></BrowserRouter>;
}
