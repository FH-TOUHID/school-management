import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
const source = path => readFileSync(new URL(`../src/${path}`, import.meta.url), 'utf8');
test('demo mode uses a compact switch within existing page layouts, not a global banner', () => {
  const toggle = source('components/shared/DemoModeSwitch.jsx');
  assert.doesNotMatch(toggle, /<aside|Explore a separate demonstration workspace/);
  assert.match(toggle, /role="switch"/);
  assert.match(toggle, /aria-checked=\{demoMode\}/);
  assert.doesNotMatch(source('App.jsx'), /<DemoModeSwitch/);
  for (const path of ['pages/LoginPage.jsx', 'components/Topbar.jsx', 'layouts/PortalLayout.jsx', 'pages/AuthorityPages.jsx', 'pages/RealChangePasswordPage.jsx']) {
    assert.match(source(path), /<DemoModeSwitch\b/, path);
  }
});
