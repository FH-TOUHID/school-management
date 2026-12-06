export function isDemoPath(pathname) {
  return pathname === '/demo' || pathname.startsWith('/demo/');
}
export function workspaceApiPath(path, demo) {
  return demo && path !== '/api/demo/status' ? `/api/demo${path}` : path;
}
export function workspacePagePath(path, demo) {
  return demo ? `/demo${path}` : path;
}
// Fixed for this document. Switching workspaces always reloads the page.
export const demoMode = typeof window !== 'undefined' && isDemoPath(window.location.pathname);
