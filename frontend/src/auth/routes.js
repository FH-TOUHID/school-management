export function getHomeRoute(role) {
  return ['super_admin', 'admin', 'teacher', 'student'].includes(role) ? `/${role}/dashboard` : '/login';
}
