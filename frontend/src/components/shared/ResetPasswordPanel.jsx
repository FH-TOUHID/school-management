import { useRef, useState } from 'react';
import { apiRequest } from '../../services/authApi';

const field = 'w-full rounded-xl border border-zinc-200 bg-white p-3 outline-none focus:ring-2 focus:ring-[#A3E635]';

export default function ResetPasswordPanel({ account, disabled }) {
  const [password, setPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState('');
  const [failed, setFailed] = useState(false);
  const pending = useRef(false);
  async function reset(event) {
    event.preventDefault();
    if (pending.current || disabled || !account || !['student','teacher'].includes(account.role)) return;
    setMessage(''); setFailed(false);
    if (password.length < 12 || password.length > 128 || password !== confirmPassword) {
      setFailed(true); setMessage('Use 12–128 characters and matching passwords.'); return;
    }
    if (!window.confirm(`Reset password for ${account.name} (${account.loginId})? Previous sessions will be invalidated.`)) return;
    pending.current = true; setBusy(true);
    try {
      await apiRequest('/api/admin/users/reset-password', { method: 'POST', body: {userId: account.id, password, confirmPassword} });
      setPassword(''); setConfirmPassword('');
      setMessage('Password reset. Share the temporary password privately. The user must change it at next login.');
    } catch (err) {
      setFailed(true); setMessage(err.message);
    } finally { pending.current = false; setBusy(false); }
  }
  return <section className="mt-5 rounded-3xl border border-zinc-200 bg-white p-6 shadow-sm sm:p-9">
    <h2 className="text-xl font-bold">Reset account password</h2>
    {!account ? <p className="mt-2 text-sm text-zinc-500">Choose a Teacher or Student login in Manage login accounts above.</p> : <form onSubmit={reset} className="mt-4 grid gap-4">
      <p className="break-words text-sm font-medium">Selected account: {account.name} ({account.loginId}) · {account.role}</p>
      <fieldset disabled={disabled || busy} className="grid min-w-0 gap-3">
        <label className="grid gap-2 text-sm font-medium">New temporary password<input className={field} type="password" autoComplete="new-password" required minLength={12} maxLength={128} value={password} onChange={e=>setPassword(e.target.value)}/></label>
        <label className="grid gap-2 text-sm font-medium">Confirm temporary password<input className={field} type="password" autoComplete="new-password" required minLength={12} maxLength={128} value={confirmPassword} onChange={e=>setConfirmPassword(e.target.value)}/></label>
        <p className="text-xs leading-5 text-zinc-600">Verify the user's identity first. Existing profiles and academic records will be preserved. Old passwords and sessions will stop working.</p>
        <button type="submit" className="rounded-xl bg-[#A3E635] p-3 font-bold disabled:opacity-50">{busy?'Resetting…':'Reset password'}</button>
      </fieldset>
      {message && <p role={failed?'alert':'status'} className={`rounded-xl p-3 text-sm ${failed?'bg-red-50 text-red-700':'bg-[#F7FEE7] text-[#3F6212]'}`}>{message}</p>}
    </form>}
  </section>;
}
