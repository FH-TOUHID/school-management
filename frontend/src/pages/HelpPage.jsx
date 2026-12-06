import { ArrowRight, BookOpenText, CalendarCheck2, GraduationCap, ShieldCheck, UsersRound } from 'lucide-react';
import { Link } from 'react-router-dom';
const steps = [
  {icon:BookOpenText, title:'Set up academics', text:'Choose an academic session, then create classes, sections and subject mappings.', to:'/admin/academics'},
  {icon:UsersRound, title:'Build the school directory', text:'Add students and teachers. Assign teachers to the correct subjects and sections.', to:'/admin/students'},
  {icon:ShieldCheck, title:'Create and link accounts', text:'Create each login and link it to the corresponding profile. Share temporary passwords privately.', to:'/admin/accounts'},
  {icon:CalendarCheck2, title:'Manage the school day', text:'View attendance and check the class routine. Only assigned teachers can record or update attendance.', to:'/admin/attendance'},
  {icon:GraduationCap, title:'Publish examination results', text:'Complete every subject mark, review results, then publish for students.', to:'/admin/exams'},
];
export default function HelpPage(){
  return <div className="animate-enter mx-auto max-w-5xl space-y-6">
    <header className="rounded-[24px] bg-[#18181B] p-6 text-white sm:p-8"><p className="text-xs font-bold uppercase tracking-widest text-[#A3E635]">SMS guide</p><h1 className="mt-3 text-3xl font-extrabold sm:text-4xl">Help &amp; support<span className="text-[#A3E635]">.</span></h1><p className="mt-3 max-w-xl text-sm leading-6 text-zinc-300">A practical guide to the school workspace. All academic records are managed through the Go server.</p></header>
    <section className="grid gap-4 sm:grid-cols-2">{steps.map(({icon:Icon,title,text,to})=><Link key={to} to={to} className="group flex flex-col rounded-2xl border border-[#E4E4E7] bg-white p-5 hover:border-[#84CC16] focus-visible:outline-2 focus-visible:outline-lime-500"><span className="flex size-11 items-center justify-center rounded-xl bg-[#F7FEE7] text-[#4D7C0F]"><Icon size={21}/></span><h2 className="mt-4 text-base font-bold">{title}</h2><p className="mt-2 flex-1 text-sm leading-6 text-zinc-500">{text}</p><span className="mt-4 inline-flex items-center gap-2 text-xs font-bold text-[#4D7C0F]">Open workspace <ArrowRight size={15}/></span></Link>)}</section>
    <section className="rounded-2xl border border-[#E4E4E7] bg-white p-6"><h2 className="text-lg font-bold">Troubleshooting</h2><div className="mt-4 space-y-4 text-sm leading-6 text-zinc-600"><p><strong className="text-[#18181B]">Cannot sign in?</strong> Confirm the Go server is running and use the school-issued login ID.</p><p><strong className="text-[#18181B]">Record not linked?</strong> Open Accounts and link the user to their school profile.</p><p><strong className="text-[#18181B]">Save conflict?</strong> Refresh for the latest records before editing again. Data from another device may have changed.</p><p><strong className="text-[#18181B]">Need a backup?</strong> Stop the backend before copying its local data folder to a private backup location. Never upload private school data or session files to GitHub.</p></div></section>
  </div>;
}
