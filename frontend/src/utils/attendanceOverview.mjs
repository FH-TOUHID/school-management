const statuses=['present','absent','late','leave'];
const blankCounts=()=>Object.fromEntries(statuses.map(status=>[status,0]));

export function attendanceSections(academics,attendance){
  const groups=new Map();
  function add(name,section){if(!groups.has(name))groups.set(name,new Set());if(section)groups.get(name).add(section);}
  for(const item of academics.classes){add(item.name);for(const section of item.sections)add(item.name,section);}
  for(const record of attendance)add(record.className,record.section);
  return [...groups].map(([name,sections])=>({name,sections:[...sections]}));
}

export function buildAttendanceOverview(academics,students,attendance,className,section,date){
  const currentYear=date.slice(0,4)===academics.activeYear;
  const roster=currentYear?students.filter(s=>s.status==='Active'&&s.academicYear===academics.activeYear&&s.className===className&&s.section===section).sort((a,b)=>Number(a.roll)-Number(b.roll)):[];
  const people=new Map(students.map(s=>[s.id,s]));
  const sectionRows=attendance.filter(r=>r.className===className&&r.section===section);
  const selected=sectionRows.filter(r=>r.date===date);
  const saved=new Map(selected.map(r=>[r.studentId,r.status]));
  const rosterIDs=new Set(roster.map(s=>s.id));
  const rows=roster.map(s=>({id:s.id,name:s.name,roll:s.roll,status:saved.get(s.id)||'',historical:false}));
  for(const record of selected){if(!rosterIDs.has(record.studentId))rows.push({id:record.studentId,name:people.get(record.studentId)?.name||record.studentId,roll:'',status:record.status,historical:true});}
  const counts=blankCounts();
  const dates=new Map();
  for(const record of selected){if(statuses.includes(record.status))counts[record.status]++;}
  for(const record of sectionRows){
    if(!dates.has(record.date))dates.set(record.date,{date:record.date,...blankCounts(),total:0});
    const day=dates.get(record.date);day.total++;if(statuses.includes(record.status))day[record.status]++;
  }
  return {rows,counts,rosterCount:roster.length,unmarked:roster.filter(s=>!saved.has(s.id)).length,savedCount:selected.length,currentYear,history:[...dates.values()].sort((a,b)=>b.date.localeCompare(a.date))};
}
