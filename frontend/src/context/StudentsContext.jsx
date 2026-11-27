import { useSchool, uid } from './SchoolContext';
export function StudentsProvider({children}){return children;}
export function useStudents(){const {students,mutate,busy}=useSchool();return {students,busy,
 addStudent(data){return mutate(s=>{const record={...data,id:uid('STU'),academicYear:s.academics.activeYear};s.students.unshift(record);return record;});},
 editStudent(id,data){return mutate(s=>{const row=s.students.find(x=>x.id===id);if(!row)throw new Error('Student not found');Object.assign(row,data,{id,academicYear:row.academicYear});});},
 deleteStudent(id){return mutate(s=>{if(Object.values(s.links).includes(id))throw new Error('Unlink the login account from Accounts first.');s.students=s.students.filter(x=>x.id!==id);});}
};}
