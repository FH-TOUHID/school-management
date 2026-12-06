import { useCallback, useMemo, useState, useEffect, useRef } from 'react';
import { useAuth } from './useAuth';
import { apiRequest } from '../services/authApi';

import { OperationsContext } from './useOperations';

const emptyAssessment = {revision:0, exams:[], marks:{}, notices:[], results:{}};

function Workspace({ children, user }) {
  const {signOut}=useAuth();
  const [data, setData] = useState(emptyAssessment);
  const [remote, setRemote] = useState({revision:0,attendance:[],routine:[]});
  const [loading,setLoading]=useState(Boolean(user));
  const [error,setError]=useState('');
  const [busy,setBusy]=useState(false);
  const assessments=useRef(data), current=useRef(remote), locked=useRef(false), generation=useRef(0);
  const fetchRecords=useCallback(async(signal)=>{
    if(!user||locked.current)return;
    const ticket=++generation.current;
    try{const [next,academic]=await Promise.all([apiRequest('/api/operations',{signal}),apiRequest('/api/assessments',{signal})]);if(!signal?.aborted&&ticket===generation.current){current.current=next;setRemote(next);assessments.current=academic;setData(academic);}}
    catch(e){if(!signal?.aborted&&ticket===generation.current)setError(e.message);}
    finally{if(!signal?.aborted&&ticket===generation.current)setLoading(false);}
  },[user]);
  useEffect(()=>{
    const controller = new AbortController();
    void Promise.resolve().then(()=>{if(!controller.signal.aborted)void fetchRecords(controller.signal);});
    return ()=>controller.abort();
  },[fetchRecords]);
  const load=()=>{if(!user||locked.current)return;setLoading(true);setError('');void fetchRecords();};
  const save=useCallback(async(path,method,body)=>{
    if(path==='/api/operations/attendance'&&user?.role!=='teacher')throw new Error('Only assigned teachers can mark or update attendance.');
    if(!user||loading||error||locked.current)throw new Error('Records are unavailable or another save is in progress.');
    locked.current=true;setBusy(true);
    const ticket=++generation.current;
    try{const next=await apiRequest(path,{method,body:{...body,revision:current.current.revision}});if(ticket===generation.current){current.current=next;setRemote(next);}}
    finally{locked.current=false;if(ticket===generation.current)setBusy(false);}
  },[user,loading,error]);
  const saveAssessment=useCallback(async(body)=>{
    if(!user||loading||error||locked.current)throw new Error('Records are unavailable or another save is in progress.');
    locked.current=true;setBusy(true);
    const ticket=++generation.current;
    try{const next=await apiRequest('/api/assessments',{method:'POST',body:{...body,revision:assessments.current.revision}});if(ticket===generation.current){assessments.current=next;setData(next);}return next;}
    finally{locked.current=false;if(ticket===generation.current)setBusy(false);}
  },[user,loading,error]);
  const value = useMemo(() => ({
    ...data, ...remote, operationsBusy:busy,
    saveAttendance(date, records, className, section) {return save('/api/operations/attendance','PUT',{date,records,className,section});},
    saveRoutine(entry) {return save('/api/operations/routine','PUT',{entry});},
    deleteRoutine(id) {return save('/api/operations/routine','DELETE',{id});},
    async addExam(exam) {const next=await saveAssessment({action:'createExam',exam});return next.exams[0].id;},
    deleteExam(id) {return saveAssessment({action:'deleteExam',id});},
    publishExam(id,published) {return saveAssessment({action:'publishExam',id,published});},
    saveMarks(id,updates) {return saveAssessment({action:'marks',id,updates:Object.fromEntries(Object.entries(updates).map(([k,v])=>[k,v===''?'':String(Number(v))]))});},
    saveNotice(notice) {return saveAssessment({action:'saveNotice',id:notice.id||'',notice});},
    deleteNotice(id) {return saveAssessment({action:'deleteNotice',id});},
  }),[data,remote,busy,save,saveAssessment]);
  if(user&&loading)return <main id="main-content" className="min-h-screen grid place-items-center text-zinc-600" role="status">Loading school operations…</main>;
  if(user&&error)return <main id="main-content" className="min-h-screen grid place-items-center p-5"><div className="max-w-md rounded-2xl border bg-white p-6"><h1 className="font-bold">Could not load school operations</h1><p role="alert" className="my-3 text-sm text-red-700">{error}</p><button onClick={load} className="rounded-xl bg-[#18181B] px-4 py-3 text-white">Retry</button><button onClick={async()=>{try{await signOut();location.assign('/login');}catch(e){setError(e.message);}}} className="ml-3 text-sm underline">Return to login</button></div></main>;
  return <OperationsContext.Provider value={value}>{children}</OperationsContext.Provider>;
}
export function OperationsProvider({children}){const {user}=useAuth();const active=user&&!user.mustChangePassword&&user.role!=='super_admin'?user:null;return <Workspace key={active?.id||'guest'} user={active}>{children}</Workspace>;}
