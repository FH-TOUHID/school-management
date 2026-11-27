import { useSchool, uid } from './SchoolContext';
import { planStudentMoves,planTeacherMoves } from '../utils/sectionTransfer';
export function AcademicsProvider({children}){return children;}
export function useAcademics(){const {academics,mutate,busy}=useSchool();return {academics,busy,
 addClass(name){return mutate(s=>{s.academics.classes.push({id:uid('CLS'),name,sections:['A']});s.academics.classes.sort((a,b)=>Number(a.name)-Number(b.name)||a.name.localeCompare(b.name));s.academics.classSubjects[name]=[];});},
 removeClass(name){return mutate(s=>{s.academics.classes=s.academics.classes.filter(x=>x.name!==name);delete s.academics.classSubjects[name];});},
 addSection(name,section){return mutate(s=>{s.academics.classes.find(x=>x.name===name).sections.push(section);});},
 removeSection(name,section,target=''){return mutate(s=>{const c=s.academics.classes.find(x=>x.name===name);if(!c||c.sections.length<2||!c.sections.includes(section))throw new Error('Keep at least one section.');const used=s.students.some(x=>x.className===name&&x.section===section)||s.teachers.some(t=>t.assignments.some(a=>a.className===name&&a.section===section));if(used&&(!c.sections.includes(target)||target===section))throw new Error('Select another section.');if(used){for(const m of planStudentMoves(s.students,name,section,target)){Object.assign(s.students.find(x=>x.id===m.id),{section:m.section,roll:m.roll});}for(const m of planTeacherMoves(s.teachers,name,section,target)){s.teachers.find(x=>x.id===m.id).assignments=m.assignments;}}c.sections=c.sections.filter(x=>x!==section);});},
 addSubject(data){return mutate(s=>{s.academics.subjects.push({...data,id:uid('SUB')});});},
 editSubject(id,data){return mutate(s=>{Object.assign(s.academics.subjects.find(x=>x.id===id),data,{id});});},
 removeSubject(id){return mutate(s=>{s.academics.subjects=s.academics.subjects.filter(x=>x.id!==id);for(const key of Object.keys(s.academics.classSubjects))s.academics.classSubjects[key]=s.academics.classSubjects[key].filter(x=>x!==id);});},
 toggleClassSubject(name,id){return mutate(s=>{const arr=s.academics.classSubjects[name]||[];s.academics.classSubjects[name]=arr.includes(id)?arr.filter(x=>x!==id):[...arr,id];});},
 setAcademicYear(year){return mutate(s=>{if(s.students.length&&year!==s.academics.activeYear)throw new Error('Year switching with enrolled students needs the promotion/history module.');if(!s.academics.years.includes(year))s.academics.years.push(year);s.academics.activeYear=year;});}
};}
