import { useEffect, useMemo, useState } from 'react';
import { CheckCheck, Clock3, CalendarCheck2, Search, UserRoundX, UsersRound } from 'lucide-react';
import { useAcademics } from '../context/useAcademics';
import { useStudents } from '../context/useStudents';
import { useOperations } from '../context/useOperations';
import { InfoNotice, EmptyState, MetricCard, PageHeading } from '../components/operations/OperationsUI';
import { dateDisplay } from '../components/operations/operationConstants';
import { todayISO } from '../utils/schoolDates';
import { inputClass } from '../components/shared/ModalShell';
import { attendanceSections, buildAttendanceOverview } from '../utils/attendanceOverview.mjs';

const statusStyle={
  present:['Present','border-[#D5F3A0] bg-[#F7FEE7] text-[#4D7C0F]'],
  absent:['Absent','border-rose-100 bg-rose-50 text-rose-600'],
  late:['Late','border-amber-100 bg-amber-50 text-amber-700'],
  leave:['Leave','border-sky-100 bg-sky-50 text-sky-700'],
};
function StatusLabel({status}) {
  const [label,style]=statusStyle[status]||['Not marked','border-zinc-200 bg-zinc-50 text-zinc-500'];
  return <span className={`inline-flex rounded-lg border px-3 py-2 text-[11px] font-bold ${style}`}>{label}</span>;
}

export default function AttendancePage() {
  const {academics}=useAcademics();
  const {students}=useStudents();
  const {attendance}=useOperations();
  const [requestedClass,setClassName]=useState('');
  const [requestedSection,setSection]=useState('');
  const [date,setDate]=useState(todayISO());
  const [query,setQuery]=useState('');
  const [tab,setTab]=useState('overview');
  const classes=useMemo(()=>attendanceSections(academics,attendance),[academics,attendance]);
  const className=classes.some(c=>c.name===requestedClass)?requestedClass:(classes[0]?.name||'');
  const sections=classes.find(c=>c.name===className)?.sections||[];
  const section=sections.includes(requestedSection)?requestedSection:(sections[0]||'');
  const view=buildAttendanceOverview(academics,students,attendance,className,section,date);
  const listed=view.rows.filter(s=>`${s.id} ${s.name} ${s.roll}`.toLowerCase().includes(query.trim().toLowerCase()));
  useEffect(()=>{document.title='Attendance overview · SMS';},[]);
  return <div className="animate-enter space-y-6 pb-4 sm:space-y-7">
    <PageHeading eyebrow="DAILY OPERATIONS" title="Attendance overview" subtitle="Monitor teacher-recorded student attendance across the school."/>
    <InfoNotice>Read-only access: only assigned teachers can mark or correct attendance. Refresh this page to see their latest saved records.</InfoNotice>
    <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
      <MetricCard dark label="Saved records" value={view.savedCount} caption={date?dateDisplay(date):'Choose a date'} icon={UsersRound}/>
      <MetricCard label="Present" value={view.counts.present} caption="Saved for selected date" icon={CheckCheck}/>
      <MetricCard label="Absent" value={view.counts.absent} caption="Saved for selected date" icon={UserRoundX}/>
      <MetricCard label="Late" value={view.counts.late} caption="Saved for selected date" icon={Clock3}/>
      <MetricCard label="Leave" value={view.counts.leave} caption="Saved for selected date" icon={CalendarCheck2}/>
      <MetricCard label="Unmarked (current roster)" value={view.currentYear?view.unmarked:'—'} caption={view.currentYear?`${view.rosterCount} currently active students`:'Historical roster unavailable'} icon={UsersRound}/>
    </div>
    <section className="rounded-[22px] border border-[#E4E4E7] bg-white">
      <div className="flex flex-wrap items-start justify-between gap-3 border-b border-zinc-100 p-5 sm:p-6"><div><p className="text-[10px] font-extrabold uppercase tracking-[.16em] text-[#65A30D]">CLASS ATTENDANCE · READ ONLY</p><h2 className="mt-1 text-lg font-extrabold">Attendance register</h2><p className="mt-1 text-xs text-zinc-500">View saved attendance by class and section.</p></div><div className="flex gap-2 rounded-xl bg-zinc-100 p-1">{[['overview','Daily overview'],['history','History']].map(([id,label])=><button type="button" key={id} aria-pressed={tab===id} onClick={()=>setTab(id)} className={`rounded-lg px-3 py-2 text-[11px] font-bold ${tab===id?'bg-white text-zinc-900 shadow-sm':'text-zinc-500'}`}>{label}</button>)}</div></div>
      <div className="grid gap-3 p-5 sm:grid-cols-2 sm:p-6 lg:grid-cols-4">
        <label className="text-[11px] font-semibold text-zinc-500">Academic class<select className={`${inputClass} mt-1.5`} value={className} onChange={e=>setClassName(e.target.value)}>{classes.map(c=><option key={c.name} value={c.name}>Class {c.name}</option>)}</select></label>
        <label className="text-[11px] font-semibold text-zinc-500">Section<select className={`${inputClass} mt-1.5`} value={section} onChange={e=>setSection(e.target.value)}>{sections.map(s=><option key={s} value={s}>Section {s}</option>)}</select></label>
        {tab==='overview'&&<><label className="text-[11px] font-semibold text-zinc-500">Attendance date<input type="date" className={`${inputClass} mt-1.5`} value={date} max={todayISO()} onChange={e=>setDate(e.target.value||todayISO())}/></label><label className="text-[11px] font-semibold text-zinc-500">Student search<span className="mt-1.5 flex h-11 items-center gap-2 rounded-xl border border-zinc-200 px-3"><Search size={16} className="text-zinc-400"/><input className="w-full min-w-0 bg-transparent text-xs outline-none" placeholder="Name, ID or roll" value={query} onChange={e=>setQuery(e.target.value)}/></span></label></>}
      </div>
      {tab==='overview'?<>
        <div className="border-y border-zinc-100 bg-[#FAFAFA] px-5 py-3 sm:px-6"><p className="text-xs font-semibold text-zinc-700">{view.savedCount} saved records · {listed.length} students shown</p><p className="mt-1 text-[11px] text-zinc-500">Current roster is not a historical enrollment snapshot. Former-section or inactive students appear when a saved record exists.</p></div>
        {listed.length?<div className="divide-y divide-zinc-100">{listed.map(s=><div key={s.id} className="flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:justify-between sm:px-6"><div className="flex items-center gap-3"><span className="flex size-10 shrink-0 items-center justify-center rounded-xl bg-[#F1F5E9] text-xs font-extrabold text-[#4D7C0F]">{s.roll?String(s.roll).padStart(2,'0'):'—'}</span><div><p className="text-xs font-bold text-zinc-900">{s.name}</p><p className="mt-1 text-[10px] text-zinc-500">{s.id}{s.roll?` · Roll ${s.roll}`:''}{s.historical?' · Historical record':''}</p></div></div><div><StatusLabel status={s.status}/></div></div>)}</div>:<EmptyState title="No attendance to show" description="Choose a different class, section, date or search term. Teachers record attendance from their own portal."/>}
      </>:<div className="px-5 pb-6 sm:px-6"><p className="mb-3 text-xs text-zinc-500">All saved dates for this section. Select a date to open its daily overview.</p>{view.history.length?<div className="overflow-x-auto rounded-xl border border-zinc-100"><table className="w-full min-w-[440px] text-left text-xs"><thead className="bg-zinc-50 text-[10px] uppercase text-zinc-500"><tr>{['Date','Present','Absent','Late','Leave','Total'].map(label=><th key={label} scope="col" className="px-3 py-3">{label}</th>)}</tr></thead><tbody>{view.history.map(day=><tr key={day.date} className="border-t border-zinc-100"><td className="px-3 py-3"><button type="button" className="font-bold text-lime-700 underline" onClick={()=>{setDate(day.date);setQuery('');setTab('overview');}}>{dateDisplay(day.date)}</button></td><td className="px-3 py-3 text-lime-800">{day.present}</td><td className="px-3 py-3 text-rose-600">{day.absent}</td><td className="px-3 py-3 text-amber-700">{day.late}</td><td className="px-3 py-3 text-sky-700">{day.leave}</td><td className="px-3 py-3 font-bold">{day.total}</td></tr>)}</tbody></table></div>:<EmptyState title="No saved history" description="Attendance will appear here when an assigned teacher saves it."/>}</div>}
    </section>
  </div>;
}
