import { useSchool, uid } from './SchoolContext';
export function TeachersProvider({children}){return children;}
export function useTeachers(){const {teachers,mutate,busy}=useSchool();return {teachers,busy,
 addTeacher(data){return mutate(s=>{const record={...data,id:uid('TCH')};s.teachers.unshift(record);return record;});},
 editTeacher(id,data){return mutate(s=>{const row=s.teachers.find(x=>x.id===id);if(!row)throw new Error('Teacher not found');Object.assign(row,data,{id});});},
 deleteTeacher(id){return mutate(s=>{if(Object.values(s.links).includes(id))throw new Error('Unlink the login account from Accounts first.');s.teachers=s.teachers.filter(x=>x.id!==id);});}
};}
