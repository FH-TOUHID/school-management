import { createContext, useCallback, useContext, useMemo, useState, useEffect, useRef } from 'react';
import { useAuth } from './AuthContext';
import { apiRequest } from '../services/authApi';
import { offsetISO } from '../data/seedOperations';

const OperationsContext = createContext(null);

// CP5 will replace the remaining exam and notice previews.
function createSeed(){return {attendance:[],routine:[],exams:[],marks:{},notices:[]};}
function readSeed(){return createSeed();}
function persist(){} // Never retain real roster-linked preview data across accounts.
const uid = prefix => `${prefix}-${Date.now()}-${Math.random().toString(36).slice(2, 7)}`;

function Workspace({ children, user }) {
  const {signOut}=useAuth();
  const [data, setData] = useState(readSeed);
  const [remote, setRemote] = useState({revision:0,attendance:[],routine:[]});
  const [loading,setLoading]=useState(Boolean(user));
  const [error,setError]=useState('');
  const [busy,setBusy]=useState(false);
  const current=useRef(remote), locked=useRef(false), generation=useRef(0);
  const load=useCallback(async()=>{
    if(!user||locked.current)return;
    const ticket=++generation.current;setLoading(true);setError('');
    try{const next=await apiRequest('/api/operations');if(ticket===generation.current){current.current=next;setRemote(next);}}
    catch(e){if(ticket===generation.current)setError(e.message);}
    finally{if(ticket===generation.current)setLoading(false);}
  },[user]);
  useEffect(()=>{load();return()=>{generation.current++;};},[load]);
  const save=useCallback(async(path,method,body)=>{
    if(!user||loading||error||locked.current)throw new Error('Records are unavailable or another save is in progress.');
    locked.current=true;setBusy(true);
    const ticket=++generation.current;
    try{const next=await apiRequest(path,{method,body:{...body,revision:current.current.revision}});if(ticket===generation.current){current.current=next;setRemote(next);}}
    finally{locked.current=false;if(ticket===generation.current)setBusy(false);}
  },[user,loading,error]);
  const change = useCallback(fn => setData(current => {
    const next = fn(current);
    persist(next);
    return next;
  }), []);
  const value = useMemo(() => ({
    ...data, ...remote, operationsBusy:busy,
    saveAttendance(date, records, className, section) {return save('/api/operations/attendance','PUT',{date,records,className,section});},
    saveRoutine(entry) {return save('/api/operations/routine','PUT',{entry});},
    deleteRoutine(id) {return save('/api/operations/routine','DELETE',{id});},
    addExam(exam) { const id=uid('EX'); change(d=>({...d,exams:[{...exam,id,published:false,createdAt:offsetISO(0)},...d.exams]})); return id; },
    deleteExam(id) { change(d=>({ ...d, exams:d.exams.filter(e=>e.id!==id), marks:Object.fromEntries(Object.entries(d.marks).filter(([k])=>!k.startsWith(id+'|'))) })); },
    publishExam(id,published) { change(d=>({...d,exams:d.exams.map(e=>e.id===id?{...e,published}:e)})); },
    saveMarks(examId,updates) { change(d=>({...d,marks:{...d.marks,...Object.fromEntries(Object.entries(updates).map(([k,v])=>[`${examId}|${k}`,v]))}})); },
    saveNotice(notice) {
      const id = notice.id || uid('NT');
      change(d=>({...d, notices:notice.id ? d.notices.map(n=>n.id===id?{...notice,id}:n) : [{...notice,id,createdAt:offsetISO(0)},...d.notices]}));
    },
    deleteNotice(id) { change(d=>({...d,notices:d.notices.filter(n=>n.id!==id)})); },
    resetOperations() { const seed=createSeed();persist(seed);setData(seed); },
  }),[data,change,remote,busy,save]);
  if(user&&loading)return <main id="main-content" className="min-h-screen grid place-items-center text-zinc-600" role="status">Loading attendance and routine…</main>;
  if(user&&error)return <main id="main-content" className="min-h-screen grid place-items-center p-5"><div className="max-w-md rounded-2xl border bg-white p-6"><h1 className="font-bold">Could not load attendance and routine</h1><p role="alert" className="my-3 text-sm text-red-700">{error}</p><button onClick={load} className="rounded-xl bg-[#18181B] px-4 py-3 text-white">Retry</button><button onClick={async()=>{try{await signOut();location.assign('/login');}catch(e){setError(e.message);}}} className="ml-3 text-sm underline">Return to login</button></div></main>;
  return <OperationsContext.Provider value={value}>{children}</OperationsContext.Provider>;
}
export function OperationsProvider({children}){const {user}=useAuth();const active=user&&!user.mustChangePassword?user:null;return <Workspace key={active?.id||'guest'} user={active}>{children}</Workspace>;}
export function useOperations() {
  const ctx=useContext(OperationsContext);
  if (!ctx) throw new Error('useOperations requires OperationsProvider');
  return ctx;
}
