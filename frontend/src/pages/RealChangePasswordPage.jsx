import DemoModeSwitch from '../components/shared/DemoModeSwitch';
import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { useRealAuth } from '../context/useRealAuth';

export default function RealChangePasswordPage() {
  const [currentPassword, setCurrentPassword] = useState("");
  const [newPassword, setNewPassword] = useState("");
  const [confirm, setConfirm] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const { user, changePassword, logout } = useRealAuth();
  const navigate = useNavigate();
  async function onSubmit(e) {
    e.preventDefault();setError("");
    if (newPassword.length < 12 || newPassword.length > 128) return setError("Use 12–128 characters.");
    if (newPassword !== confirm) return setError("New passwords do not match.");
    setBusy(true);
    try {
      await changePassword(currentPassword, newPassword);
      navigate("/login", { replace: true, state: { notice: "Password changed. Sign in with your new password." } });
    } catch (err) {setError(err.message);} finally {setBusy(false);}
  }
  return (
    <main id="main-content" tabIndex={-1} className="relative min-h-screen bg-[#F4F4F5] flex items-center justify-center p-4 has-[[role=switch]]:pt-16">
      <div className="absolute right-4 top-4 sm:right-8"><DemoModeSwitch/></div>
      <form onSubmit={onSubmit} className="w-full max-w-md bg-white border border-[#E4E4E7] rounded-3xl p-6 sm:p-9 shadow-sm space-y-5">
        <span className="inline-block bg-[#A3E635] text-[#18181B] text-sm font-semibold px-3 py-2 rounded-lg">SMS</span>
        <h1 className="text-2xl font-bold">Change your password</h1>
        <p className="text-[#71717A] text-sm">{user?.mustChangePassword ? "Before accessing your dashboard, replace your temporary password." : "Choose a new password for your school account."}</p>
        <label className="block text-sm font-medium">Current password<input type="password" autoComplete="current-password" required value={currentPassword} onChange={e=>setCurrentPassword(e.target.value)} className="mt-2 w-full border rounded-xl p-3"/></label>
        <label className="block text-sm font-medium">New password<input type="password" autoComplete="new-password" required value={newPassword} onChange={e=>setNewPassword(e.target.value)} className="mt-2 w-full border rounded-xl p-3"/></label>
        <label className="block text-sm font-medium">Confirm new password<input type="password" autoComplete="new-password" required value={confirm} onChange={e=>setConfirm(e.target.value)} className="mt-2 w-full border rounded-xl p-3"/></label>
        {error && <p role="alert" className="text-red-700 bg-red-50 p-3 rounded-lg text-sm">{error}</p>}
        <button disabled={busy} className="w-full bg-[#18181B] text-white rounded-xl p-3 font-semibold disabled:opacity-60">{busy?"Updating…":"Update password"}</button>
      <button type="button" disabled={busy} onClick={async()=>{setBusy(true);setError("");try{await logout();navigate("/login",{replace:true});}catch(err){setError(err.message);}finally{setBusy(false);}}} className="w-full text-sm font-semibold text-zinc-600 hover:text-zinc-900">Sign out</button>
      </form>
    </main>
  );
}
