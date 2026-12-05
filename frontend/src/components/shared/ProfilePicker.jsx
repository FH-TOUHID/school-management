import { useState } from 'react';
import { filterProfiles } from '../../utils/profileLinking.mjs';

export default function ProfilePicker({role, students, teachers, links, accountId='', value, onChange, disabled=false, optionalLabel='No profile (unlink)', fieldClass}) {
  const [query,setQuery]=useState('');
  const [className,setClassName]=useState('');
  const [section,setSection]=useState('');
  const source=role==='teacher'?teachers:students;
  const eligible=filterProfiles(source,{links,accountId});
  const classes=[...new Set(eligible.map(p=>p.className).filter(Boolean))].sort((a,b)=>a.localeCompare(b,undefined,{numeric:true}));
  const sections=[...new Set(eligible.filter(p=>!className||p.className===className).map(p=>p.section).filter(Boolean))].sort();
  const matches=filterProfiles(eligible,{query,className:role==='student'?className:'',section:role==='student'?section:''});
  const selected=eligible.find(p=>p.id===value);
  const retained=selected&&!matches.some(p=>p.id===value);
  const label=p=>`${p.name} · ${p.className?`Class ${p.className}${p.section}, roll ${p.roll}`:p.designation||'Teacher'} · ${p.id}`;
  return <fieldset disabled={disabled} className="grid gap-3 min-w-0 disabled:opacity-60">
    <label className="text-sm font-medium">Search school profiles<input className={fieldClass} type="search" placeholder={role==='teacher'?'Name, teacher ID or designation':'Name, student ID or roll'} value={query} onChange={e=>setQuery(e.target.value)}/></label>
    {role==='student'&&<div className="grid grid-cols-2 gap-3">
      <label className="text-sm font-medium">Class<select className={fieldClass} value={className} onChange={e=>{setClassName(e.target.value);setSection('');}}><option value="">All classes</option>{classes.map(c=><option key={c} value={c}>Class {c}</option>)}</select></label>
      <label className="text-sm font-medium">Section<select className={fieldClass} value={section} onChange={e=>setSection(e.target.value)}><option value="">All sections</option>{sections.map(s=><option key={s} value={s}>Section {s}</option>)}</select></label>
    </div>}
    <div className="flex flex-wrap items-center justify-between gap-2 text-xs text-zinc-500"><span role="status">{matches.length} matching of {eligible.length} available profiles</span><button type="button" className="underline" onClick={()=>{setQuery('');setClassName('');setSection('');}}>Clear filters</button></div>
    <label className="text-sm font-medium">School profile<select className={fieldClass} value={value} onChange={e=>onChange(e.target.value)}><option value="">{optionalLabel}</option>{value&&!selected&&<option value={value} disabled>Selected profile unavailable — choose another</option>}{retained&&<option value={selected.id}>{label(selected)} (selected, outside filters)</option>}{matches.map(p=><option value={p.id} key={p.id}>{label(p)}</option>)}</select></label>
    {matches.length===0&&<p className="text-xs text-zinc-500">No matching profiles. Clear or change your filters.</p>}
    {selected&&<div className="rounded-xl bg-[#F7FEE7] p-3 text-xs text-[#3F6212] break-all">Selected: {label(selected)}</div>}
  </fieldset>;
}
