import { useEffect, useState } from "react";
import { authApi } from "../services/authApi";
import { useSchool } from '../context/useSchool';

// This is an isolated UI component. Mount it on an admin-only route.
// Student/Teacher profile linking is part of Phase 3 Checkpoint 3.
export default function AdminCreateAccountPanel() {
  const {students,teachers,links,mutate,busy:linkBusy}=useSchool();
  const [accounts,setAccounts]=useState([]), [accountId,setAccountId]=useState(''), [profileId,setProfileId]=useState(''), [linkMessage,setLinkMessage]=useState('');
  const refreshAccounts=async()=>{try{const r=await authApi.listAccounts();setAccounts(r.users.filter(u=>u.role!=='admin'));}catch(e){setLinkMessage(e.message);}};
  useEffect(()=>{
    let active = true;
    authApi.listAccounts().then(r=>{if(active)setAccounts(r.users.filter(u=>u.role!=='admin'));})
      .catch(e=>{if(active)setLinkMessage(e.message);});
    return ()=>{active=false;};
  },[]);
  const account=accounts.find(a=>a.id===accountId);
  const profiles=(account?.role==='teacher'?teachers:students).filter(p=>!Object.entries(links).some(([id,pid])=>pid===p.id&&id!==accountId));
  async function saveLink(e){e.preventDefault();setLinkMessage('');try{await mutate(s=>{if(profileId)s.links[accountId]=profileId;else delete s.links[accountId];});setLinkMessage(profileId?'Profile linked successfully.':'Profile unlinked.');}catch(e){setLinkMessage(e.message);}}
  const [form, setForm] = useState({ name: "", loginId: "", role: "student", password: "" });
  const [result, setResult] = useState(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const update = (key) => (event) => setForm(old => ({ ...old, [key]: event.target.value }));
  async function onSubmit(e) {
    e.preventDefault();setError("");setResult(null);setBusy(true);
    try {
      const response = await authApi.createAccount(form);
      setResult(response.user);
      await refreshAccounts();setAccountId(response.user.id);setProfileId('');
      setForm({ name:"", loginId:"", role:"student", password:"" });
    } catch (err) {setError(err.message)} finally {setBusy(false)}
  }
  const cls = "w-full rounded-xl border border-[#E4E4E7] bg-white p-3 outline-none focus:ring-2 focus:ring-[#A3E635]";
  return <section className="mx-auto max-w-2xl p-4 sm:p-8 text-[#18181B]">
    <div className="bg-white border border-[#E4E4E7] rounded-3xl p-6 sm:p-9 shadow-sm">
      <p className="font-semibold text-sm text-[#65A30D]">ACCOUNT MANAGEMENT</p>
      <h1 className="text-2xl font-bold mt-2">Create a school login</h1>
      <p className="text-sm text-[#71717A] mt-2">Only Admin can create Teacher and Student accounts. Users must change temporary passwords when signing in.</p>
      <form onSubmit={onSubmit} className="mt-6 grid gap-4">
        <label className="text-sm font-medium">Full name<input className={`${cls} mt-2`} required maxLength={100} value={form.name} onChange={update("name")}/></label>
        <label className="text-sm font-medium">Login ID or email<input className={`${cls} mt-2`} required minLength={3} maxLength={100} value={form.loginId} onChange={update("loginId")}/></label>
        <label className="text-sm font-medium">Role<select className={`${cls} mt-2`} value={form.role} onChange={update("role")}><option value="student">Student</option><option value="teacher">Teacher</option></select></label>
        <label className="text-sm font-medium">Temporary password (12–128 characters)<input className={`${cls} mt-2`} type="password" minLength={12} maxLength={128} required value={form.password} onChange={update("password")} autoComplete="new-password"/></label>
        {error && <p role="alert" className="text-sm text-red-700 bg-red-50 p-3 rounded-lg">{error}</p>}
        {result && <p role="status" className="text-sm text-green-900 bg-[#F7FEE7] p-3 rounded-lg">Created: {result.name} ({result.loginId}). Share the temporary credentials privately.</p>}
        <button disabled={busy} className="bg-[#18181B] text-white rounded-xl p-3 font-semibold disabled:opacity-60">{busy?"Creating…":"Create account"}</button>
      </form>
    </div>
    <div className="mt-5 bg-white border border-[#E4E4E7] rounded-3xl p-6 sm:p-9 shadow-sm">
      <h2 className="text-xl font-bold">Link a school profile</h2><p className="mt-2 text-sm text-zinc-500">Create the Student or Teacher profile first, then link an existing login account. Select No profile to unlink.</p>
      <form onSubmit={saveLink} className="mt-5 grid gap-4">
        <label className="text-sm font-medium">Login account<select required className={cls} value={accountId} onChange={e=>{setAccountId(e.target.value);setProfileId(links[e.target.value]||'');setLinkMessage('');}}><option value="">Choose account</option>{accounts.map(a=><option key={a.id} value={a.id}>{a.name} ({a.loginId}) · {a.role}</option>)}</select></label>
        <label className="text-sm font-medium">School profile<select className={cls} disabled={!account} value={profileId} onChange={e=>setProfileId(e.target.value)}><option value="">No profile (unlink)</option>{profiles.map(p=><option value={p.id} key={p.id}>{p.name} · {p.className ? `Class ${p.className}${p.section}, roll ${p.roll}` : p.designation} · {p.id.slice(0,12)}</option>)}</select></label>
        {linkMessage&&<p role="status" className="rounded-xl bg-zinc-100 p-3 text-sm">{linkMessage}</p>}
        <button disabled={!account||linkBusy} className="rounded-xl bg-[#A3E635] p-3 font-bold disabled:opacity-50">{linkBusy?'Saving…':'Save profile link'}</button>
      </form>
    </div>
  </section>;
}
