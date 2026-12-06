import { useCallback, useEffect, useRef, useState } from 'react';
import { useAuth } from './useAuth';
import { apiRequest } from '../services/authApi';
import { SchoolContext } from './useSchool';
const empty = () => ({revision:0, academics:{activeYear:'',years:[],classes:[],subjects:[],classSubjects:{}}, students:[], teachers:[], links:{}});
function Workspace({children,user}) {
  const {signOut}=useAuth();
  const [data,setData]=useState(empty);
  const [loading,setLoading]=useState(Boolean(user));
  const [error,setError]=useState('');
  const [busy,setBusy]=useState(false);
  const current=useRef(data), locked=useRef(false), live=useRef(true);
  const fetchRecords=useCallback(async(signal)=>{
    try {const next=await apiRequest('/api/school',{signal}); if(!signal?.aborted&&live.current){current.current=next;setData(next);}}
    catch(e){if(!signal?.aborted&&live.current)setError(e.message);}
    finally{if(!signal?.aborted&&live.current)setLoading(false);}
  },[]);
  useEffect(()=>{
    live.current=true;
    const controller=new AbortController();
    if(user)void Promise.resolve().then(()=>{if(!controller.signal.aborted)void fetchRecords(controller.signal);});
    return()=>{controller.abort();live.current=false;};
  },[user,fetchRecords]);
  const load=()=>{setLoading(true);setError('');void fetchRecords();};
  async function mutate(change){
    if(!user||user.role!=='admin')throw new Error('Only administrators can change school records.');
    if(locked.current)throw new Error('A save is already in progress.');
    locked.current=true;setBusy(true);
    try {const draft=structuredClone(current.current);const result=change(draft);const next=await apiRequest('/api/school',{method:'PUT',body:draft});if(live.current){current.current=next;setData(next);}return result;}
    finally{locked.current=false;if(live.current)setBusy(false);}
  }
  if(user&&loading)return <main id="main-content" className="min-h-screen grid place-items-center text-zinc-600" role="status">Loading school records…</main>;
  if(user&&error)return <main id="main-content" className="min-h-screen grid place-items-center p-5"><div className="max-w-md rounded-2xl border bg-white p-6"><h1 className="font-bold text-lg">Could not load school records</h1><p role="alert" className="my-3 text-sm text-red-700">{error}</p><button onClick={load} className="rounded-xl bg-[#18181B] px-4 py-3 text-white">Retry</button><button onClick={async()=>{try{await signOut();location.assign('/login');}catch(e){setError(e.message);}}} className="ml-3 text-sm underline">Return to login</button></div></main>;
  return <SchoolContext.Provider value={{...data,mutate,busy,linkedProfileId:data.links[user?.id]||null}}>{children}</SchoolContext.Provider>;
}
export function SchoolProvider({children}){const {user}=useAuth();const active=user&&!user.mustChangePassword&&user.role!=='super_admin'?user:null;return <Workspace key={active?.id||'guest'} user={active}>{children}</Workspace>;}
