import test from 'node:test';
import assert from 'node:assert/strict';
import { isDemoPath, workspaceApiPath, workspacePagePath } from '../src/utils/demoMode.mjs';

test('demo detection requires a distinct path segment', () => {
  for (const p of ['/demo', '/demo/login', '/demo/admin/dashboard']) assert.equal(isDemoPath(p), true);
  for (const p of ['/', '/login', '/demolition', '/admin/demo']) assert.equal(isDemoPath(p), false);
});
test('demo requests and redirects stay in demo workspace', () => {
  assert.equal(workspaceApiPath('/api/auth/login', true), '/api/demo/api/auth/login');
  assert.equal(workspaceApiPath('/api/operations/attendance', true), '/api/demo/api/operations/attendance');
  assert.equal(workspaceApiPath('/api/auth/login', false), '/api/auth/login');
  assert.equal(workspaceApiPath('/api/demo/status', true), '/api/demo/status');
  assert.equal(workspacePagePath('/login', true), '/demo/login');
  assert.equal(workspacePagePath('/login', false), '/login');
});
