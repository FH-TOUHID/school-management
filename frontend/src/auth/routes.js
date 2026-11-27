export function getHomeRoute(role) {
  return ['admin', 'teacher', 'student'].includes(role) ? `/${role}/dashboard` : '/login';
}
