import { useEffect, useState } from 'react';
import { useLocation } from 'react-router-dom';
import { apiRequest } from '../../services/authApi';
import { demoMode, workspacePagePath } from '../../utils/demoMode.mjs';

function SwitchBar() {
  const [status, setStatus] = useState(null);
  useEffect(() => {
    let active = true;
    apiRequest('/api/demo/status').then(value => {
      if (active) setStatus(value.enabled === true);
    }).catch(() => { if (active) setStatus(false); });
    return () => { active = false; };
  }, []);
  const hint = demoMode ? 'Fictional demo workspace. Switch off to return to normal mode.' : status === false ? 'Demo mode is unavailable on this server.' : status === null ? 'Checking demo availability…' : 'Switch to the separate demo workspace.';
  return <button type="button" role="switch" aria-label="Demo mode" aria-checked={demoMode} disabled={!demoMode && status !== true}
    title={hint} onClick={() => window.location.assign(workspacePagePath('/login', !demoMode))}
    className="inline-flex min-h-10 shrink-0 items-center gap-1.5 whitespace-nowrap rounded-full border border-zinc-200 bg-white px-2.5 text-[11px] font-semibold text-zinc-700 shadow-sm transition-colors hover:border-lime-400 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-lime-700 disabled:cursor-not-allowed disabled:opacity-50">
    <span>Demo mode</span>
    <span aria-hidden="true" className={`relative h-[18px] w-8 shrink-0 rounded-full transition-colors motion-reduce:transition-none ${demoMode ? 'bg-[#84CC16]' : 'bg-zinc-300'}`}>
      <span className={`absolute left-0.5 top-0.5 size-3.5 rounded-full bg-white shadow-sm transition-transform motion-reduce:transition-none ${demoMode ? 'translate-x-3.5' : 'translate-x-0'}`}/>
    </span>
    <span className={`w-5 text-center text-[10px] font-bold ${demoMode ? 'text-lime-700' : 'text-zinc-500'}`}>{demoMode ? 'ON' : 'OFF'}</span>
  </button>;
}
export default function DemoModeSwitch() {
  const { pathname } = useLocation();
  return demoMode || pathname === '/' || pathname === '/login' || /^\/(admin|super_admin|teacher|student)\/dashboard$/.test(pathname) ? <SwitchBar/> : null;
}
