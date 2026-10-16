import { useEffect, useRef, useState } from 'react';
import { authApi } from '../services/authApi';
import ResetPasswordPanel from '../components/shared/ResetPasswordPanel';
import { useSchool } from '../context/useSchool';
import ProfilePicker from '../components/shared/ProfilePicker';
import { filterAccounts, setProfileLink, createLinkedAccount } from '../utils/profileLinking.mjs';

const blankForm=()=>({name:'',loginId:'',role:'student',password:''});
const cls='w-full rounded-xl border border-[#E4E4E7] bg-white p-3 outline-none focus:ring-2 focus:ring-[#A3E635]';
export default function AdminCreateAccountPanel() {
  const {students,teachers,links,mutate,busy:linkBusy}=useSchool();
  const [accounts,setAccounts]=useState([]), [accountId,setAccountId]=useState(''), [profileId,setProfileId]=useState('');
  const [accountQuery,setAccountQuery]=useState(''), [roleFilter,setRoleFilter]=useState(''), [unlinkedOnly,setUnlinkedOnly]=useState(false);
  const [linkMessage,setLinkMessage]=useState(''), [linkError,setLinkError]=useState(false);
  const [form,setForm]=useState(blankForm), [newProfileId,setNewProfileId]=useState(''), [result,setResult]=useState(null), [error,setError]=useState(''), [busy,setBusy]=useState(false);
  const submitting=useRef(false);
  async function deleteSelectedAccount(){
    if(!account||links[account.id]||busy||linkBusy||submitting.current)return;
    if(!window.confirm(`Permanently delete login ${account.loginId} (${account.name})? This revokes login sessions. School profiles and academic history remain unchanged.`))return;
    submitting.current=true;setBusy(true);setLinkMessage('');setLinkError(false);
    try{await authApi.deleteAccount(account.id);setAccounts(old=>old.filter(a=>a.id!==account.id));setResult(old=>old?.id===account.id?null:old);setAccountId('');setProfileId('');setLinkMessage(`Login ${account.loginId} deleted.`);}
    catch(err){setLinkError(true);setLinkMessage(err.message);}
    finally{submitting.current=false;setBusy(false);}
  }
  useEffect(()=>{
    let active=true;
    authApi.listAccounts().then(r=>{if(active)setAccounts(r.users.filter(u=>u.role!=='admin'));}).catch(e=>{if(active){setLinkError(true);setLinkMessage(e.message);}});
    return ()=>{active=false;};
  },[]);
  const account=accounts.find(a=>a.id===accountId);
  const filteredAccounts=filterAccounts(accounts,accountQuery,roleFilter,links,unlinkedOnly,accountId);
  const retainAccount=account&&!filteredAccounts.some(a=>a.id===account.id);
  const accountLabel=a=>`${a.name} (${a.loginId}) · ${a.role}${links[a.id]?' · Linked':' · Unlinked'}`;
  const profileAvailable=(role,id,ownId='')=>!id||((role==='teacher'?teachers:students).some(p=>p.id===id)&&!Object.entries(links).some(([uid,pid])=>uid!==ownId&&pid===id));
  const update=key=>event=>setForm(old=>({...old,[key]:event.target.value}));
  async function saveLink(e){
    e.preventDefault();if(!account||linkBusy||submitting.current)return;
    setLinkMessage('');setLinkError(false);
    try{await mutate(s=>setProfileLink(s,account,profileId));setLinkMessage(profileId?'Profile linked successfully.':'Profile unlinked.');}
    catch(err){setLinkError(true);setLinkMessage(err.message);}
  }
  async function onSubmit(e){
    e.preventDefault();if(submitting.current||linkBusy)return;
    setError('');setResult(null);
    if(!profileAvailable(form.role,newProfileId)){setError('Selected profile is no longer available. Choose another.');return;}
    submitting.current=true;setBusy(true);
    const desiredProfile=newProfileId;
    try{
      const response=await createLinkedAccount({createAccount:authApi.createAccount,mutate,account:form,profileId:desiredProfile});
      setResult({...response.user,linked:Boolean(desiredProfile&&!response.linkError)});
      setAccounts(old=>[...old.filter(a=>a.id!==response.user.id),response.user]);
      setAccountId(response.user.id);setProfileId(desiredProfile);setAccountQuery('');setRoleFilter('');setUnlinkedOnly(false);
      setForm(blankForm());setNewProfileId('');
      setLinkError(Boolean(response.linkError));
      setLinkMessage(response.linkError?`Account created, but profile link failed: ${response.linkError}. Retry Save profile link below; do not create another account.`:desiredProfile?'Account and profile linked successfully.':'Account created. Select a profile below if needed.');
      try{const r=await authApi.listAccounts();setAccounts(r.users.filter(u=>u.role!=='admin'));}catch{/* Created account remains available locally. */}
    }catch(err){setError(err.message);}
    finally{submitting.current=false;setBusy(false);}
  }
  return <section className="mx-auto max-w-2xl p-4 sm:p-8 text-[#18181B]">
    <div className="bg-white border border-[#E4E4E7] rounded-3xl p-6 sm:p-9 shadow-sm">
      <p className="font-semibold text-sm text-[#65A30D]">ACCOUNT MANAGEMENT</p>
      <h1 className="text-2xl font-bold mt-2">Create a school login</h1>
      <p className="text-sm text-[#71717A] mt-2">Only Admin can create Teacher and Student accounts. Users must change temporary passwords when signing in.</p>
      <form onSubmit={onSubmit} className="mt-6 grid gap-4">
        <fieldset disabled={busy||linkBusy} className="grid gap-4 min-w-0">
          <label className="text-sm font-medium">Full name<input className={`${cls} mt-2`} required maxLength={100} value={form.name} onChange={update('name')}/></label>
          <label className="text-sm font-medium">Login ID or email<input className={`${cls} mt-2`} required minLength={3} maxLength={100} value={form.loginId} onChange={update('loginId')}/></label>
          <label className="text-sm font-medium">Role<select className={`${cls} mt-2`} value={form.role} onChange={e=>{update('role')(e);setNewProfileId('');}}><option value="student">Student</option><option value="teacher">Teacher</option></select></label>
          <label className="text-sm font-medium">Temporary password (12–128 characters)<input className={`${cls} mt-2`} type="password" minLength={12} maxLength={128} required value={form.password} onChange={update('password')} autoComplete="new-password"/></label>
          <div className="rounded-xl border border-zinc-200 p-3 grid gap-3"><h2 className="text-sm font-bold">Link an existing profile now (optional)</h2><ProfilePicker key={`new-${form.role}-${result?.id||''}`} role={form.role} students={students} teachers={teachers} links={links} value={newProfileId} onChange={setNewProfileId} optionalLabel="Create account without linking" fieldClass={cls}/></div>
        </fieldset>
        {error&&<p role="alert" className="text-sm text-red-700 bg-red-50 p-3 rounded-lg">{error}</p>}
        {result&&<p role="status" className="text-sm text-green-900 bg-[#F7FEE7] p-3 rounded-lg">Created: {result.name} ({result.loginId}). {result.linked?'Profile linked. ':''}Share the temporary credentials privately.</p>}
        <button disabled={busy||linkBusy||!profileAvailable(form.role,newProfileId)} className="bg-[#18181B] text-white rounded-xl p-3 font-semibold disabled:opacity-60">{busy?'Creating…':newProfileId?'Create account & link profile':'Create account'}</button>
      </form>
    </div>
    <div className="mt-5 bg-white border border-[#E4E4E7] rounded-3xl p-6 sm:p-9 shadow-sm">
      <h2 className="text-xl font-bold">Manage login accounts &amp; profile links</h2>
      <p className="mt-2 text-sm text-zinc-500">Search for an existing account to link, unlink or delete it. To delete a linked login, first choose No profile (unlink) and save the change.</p>
      <form onSubmit={saveLink} className="mt-5 grid gap-4">
        <fieldset disabled={busy||linkBusy} className="grid gap-3 min-w-0">
          <label className="text-sm font-medium">Search login accounts<input type="search" className={cls} value={accountQuery} onChange={e=>setAccountQuery(e.target.value)} placeholder="Name, login ID or account ID"/></label>
          <label className="text-sm font-medium">Account role<select className={cls} value={roleFilter} onChange={e=>setRoleFilter(e.target.value)}><option value="">All roles</option><option value="student">Student</option><option value="teacher">Teacher</option></select></label>
          <label className="flex items-center gap-2 text-sm"><input type="checkbox" checked={unlinkedOnly} onChange={e=>setUnlinkedOnly(e.target.checked)}/> Unlinked accounts only</label>
          <p className="text-xs text-zinc-500" role="status">{filteredAccounts.length} matching accounts</p>
          <label className="text-sm font-medium">Login account<select required className={cls} value={accountId} onChange={e=>{setAccountId(e.target.value);setProfileId(links[e.target.value]||'');setLinkMessage('');setLinkError(false);}}><option value="">Choose account</option>{retainAccount&&<option value={account.id}>{accountLabel(account)} (selected, outside filters)</option>}{filteredAccounts.map(a=><option key={a.id} value={a.id}>{accountLabel(a)}</option>)}</select></label>
          {account?<ProfilePicker key={account.id} role={account.role} students={students} teachers={teachers} links={links} accountId={account.id} value={profileId} onChange={setProfileId} fieldClass={cls}/>:<p className="text-sm text-zinc-500">Choose a login account to search profiles.</p>}
        </fieldset>
        {linkMessage&&<p role={linkError?'alert':'status'} className={`rounded-xl p-3 text-sm ${linkError?'bg-red-50 text-red-700':'bg-[#F7FEE7] text-[#3F6212]'}`}>{linkMessage}</p>}
        <button disabled={!account||busy||linkBusy||!profileAvailable(account?.role,profileId,accountId)} className="rounded-xl bg-[#A3E635] p-3 font-bold disabled:opacity-50">{linkBusy?'Saving…':'Save profile link'}</button>
        {account&&<div className="border-t border-zinc-200 pt-4 grid gap-2"><p className="text-xs text-zinc-500">{links[account.id]?'Unlink and save first to enable account deletion.':'Delete only this login account. Student or teacher records will not be removed.'}</p><button type="button" disabled={busy||linkBusy||Boolean(links[account.id])} onClick={deleteSelectedAccount} className="rounded-xl border border-rose-200 text-rose-700 p-3 font-bold hover:bg-rose-50 disabled:opacity-50">Delete login account</button></div>}
      </form>
    </div>
    <ResetPasswordPanel key={account?.id || 'none'} account={account} disabled={busy || linkBusy}/>
  </section>;
}
