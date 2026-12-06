import DemoModeSwitch from '../components/shared/DemoModeSwitch';
import { useSchool } from '../context/useSchool';
import { useEffect, useRef, useState } from 'react';
import { NavLink, Outlet, useLocation, useNavigate } from 'react-router-dom';
import { Bell, CalendarCheck2, CalendarDays, ChevronRight, ClipboardList, GraduationCap, LayoutDashboard, LogOut, Megaphone, Menu, School, UserRound, UsersRound, X } from 'lucide-react';
import { useAuth } from '../context/useAuth';

const menus = {
  teacher: [
    {key:'dashboard',title:'Dashboard',icon:LayoutDashboard},
    {key:'classes',title:'My classes',icon:UsersRound},
    {key:'attendance',title:'Attendance',icon:CalendarCheck2},
    {key:'marks',title:'Marks entry',icon:ClipboardList},
    {key:'routine',title:'My routine',icon:CalendarDays},
    {key:'notices',title:'Notices',icon:Megaphone},
    {key:'profile',title:'My profile',icon:UserRound},
  ],
  student: [
    {key:'dashboard',title:'Dashboard',icon:LayoutDashboard},
    {key:'profile',title:'My profile',icon:UserRound},
    {key:'attendance',title:'My attendance',icon:CalendarCheck2},
    {key:'routine',title:'Class routine',icon:CalendarDays},
    {key:'results',title:'My results',icon:GraduationCap},
    {key:'notices',title:'Notices',icon:Megaphone},
  ],
};

export default function PortalLayout() {
  const { academics } = useSchool();
  const {user, signOut} = useAuth();
  const role=user?.role === 'teacher' ? 'teacher' : 'student';
  const location=useLocation();
  const navigate=useNavigate();
  const [open,setOpen]=useState(false);
  const [logoutBusy,setLogoutBusy]=useState(false);
  const [logoutError,setLogoutError]=useState('');
  const [notificationOpen,setNotificationOpen]=useState(false);
  const notificationRef=useRef(null);
  const menuTriggerRef=useRef(null);
  const menuCloseRef=useRef(null);
  const wasOpenRef=useRef(false);
  const current=menus[role].find(m=>location.pathname.endsWith('/'+m.key));
  const [previousPath, setPreviousPath] = useState(location.pathname);
  if (previousPath !== location.pathname) { setPreviousPath(location.pathname); setOpen(false); setNotificationOpen(false); }
  useEffect(()=>{window.scrollTo(0,0);document.title=`${current?.title||'Dashboard'} · SMS`;},[location.pathname,current?.title]);
  useEffect(()=>{
    const onKey=e=>{if(e.key==='Escape'){setOpen(false);setNotificationOpen(false);}};
    const onPointer=e=>{if(!notificationRef.current?.contains(e.target))setNotificationOpen(false);};
    window.addEventListener('keydown',onKey);
    document.addEventListener('pointerdown',onPointer);
    return ()=>{window.removeEventListener('keydown',onKey);document.removeEventListener('pointerdown',onPointer);};
  },[]);
  useEffect(()=>{
    if(!open) return undefined;
    const previous=document.body.style.overflow;
    document.body.style.overflow='hidden';
    return ()=>{document.body.style.overflow=previous;};
  },[open]);
  useEffect(()=>{
    if(open) menuCloseRef.current?.focus({preventScroll:true});
    else if(wasOpenRef.current) menuTriggerRef.current?.focus({preventScroll:true});
    wasOpenRef.current=open;
  },[open]);
  const logout=async()=>{setLogoutBusy(true);setLogoutError('');try{await signOut();navigate('/login',{replace:true});}catch(err){setLogoutError(err.message);}finally{setLogoutBusy(false);}};
  return <div className="min-h-screen bg-[#F4F4F5] text-[#18181B]">
    {open&&<button aria-label="Close mobile navigation" onClick={()=>setOpen(false)} className="fixed inset-0 z-40 bg-black/60 backdrop-blur-[2px] lg:hidden"/>}
    <aside id="portal-sidebar" aria-label={`${role} navigation`} className={`fixed inset-y-0 left-0 z-50 flex w-[272px] flex-col bg-[#18181B] text-white transition-transform duration-300 lg:translate-x-0 ${open?'translate-x-0 visible':'-translate-x-full invisible lg:visible'}`}>
      <div className="flex h-[88px] shrink-0 items-center justify-between px-6">
        <NavLink to={`/${role}/dashboard`} onClick={()=>setOpen(false)} className="flex min-w-0 items-center gap-3">
          <span className="flex size-11 items-center justify-center rounded-[14px] bg-[#A3E635] text-[#18181B]"><School size={25}/></span>
          <span><span className="block text-[19px] font-extrabold tracking-tight">S<span className="text-[#A3E635]">MS</span></span><span className="block text-[10px] uppercase tracking-[.08em] text-zinc-500">School Management System</span></span>
        </NavLink>
        <button ref={menuCloseRef} aria-label="Close menu" onClick={()=>setOpen(false)} className="p-2 text-zinc-400 lg:hidden"><X size={21}/></button>
      </div>
      <p className="px-6 pt-4 pb-3 text-[10px] font-extrabold uppercase tracking-[.18em] text-zinc-500">My workspace</p>
      <nav className="sidebar-scroll min-h-0 flex-1 space-y-1 overflow-y-auto px-3.5 pb-4">
        {menus[role].map(({key,title,icon:Icon})=><NavLink key={key} to={`/${role}/${key}`} onClick={()=>setOpen(false)} className={({isActive})=>`group flex min-h-11 items-center gap-3 rounded-xl px-3.5 py-2.5 text-[13px] font-semibold transition-colors ${isActive?'bg-[#A3E635] text-[#18181B]':'text-zinc-400 hover:bg-white/10 hover:text-white'}`}><Icon size={18}/><span className="flex-1">{title}</span><ChevronRight size={14} className="opacity-40"/></NavLink>)}
      </nav>
      <div className="m-4 rounded-2xl border border-white/10 bg-[#242428] p-4">
        <div className="flex items-center gap-3"><span className="flex size-10 shrink-0 items-center justify-center rounded-xl bg-[#A3E635] text-xs font-extrabold text-[#18181B]">{user?.initials}</span><div className="min-w-0"><p className="truncate text-xs font-bold">{user?.name}</p><p className="mt-1 text-[10px] capitalize text-zinc-400">{role} · School account</p></div></div>
        <NavLink to="/change-password" className="mt-3 block text-center text-xs font-semibold text-zinc-300 hover:text-white">Change password</NavLink>
        <button disabled={logoutBusy} onClick={logout} className="mt-4 flex w-full items-center justify-center gap-2 rounded-xl border border-white/15 px-3 py-2.5 text-xs font-bold text-zinc-200 hover:bg-white/10"><LogOut size={15}/> {logoutBusy?'Signing out…':'Sign out'}</button>
        {logoutError&&<p role="alert" className="mt-2 text-xs text-red-300">{logoutError}</p>}
      </div>
    </aside>
    <div className="min-h-screen lg:pl-[272px]">
      <header className="sticky top-0 z-30 flex h-[78px] items-center justify-between gap-3 border-b border-[#E4E4E7] bg-[#F4F4F5]/95 px-4 backdrop-blur-xl sm:px-7 xl:px-10">
        <div className="flex min-w-0 items-center gap-3"><button ref={menuTriggerRef} onClick={()=>setOpen(true)} aria-label="Open navigation menu" aria-controls="portal-sidebar" aria-expanded={open} className="rounded-xl p-2.5 hover:bg-white lg:hidden"><Menu size={23}/></button><div className="min-w-0 max-[400px]:hidden"><p className="truncate text-[11px] font-medium text-zinc-500">{role==='teacher'?'Teaching':'Learning'} workspace / <span className="font-bold text-zinc-800">{current?.title||'Dashboard'}</span></p><p className="mt-1 hidden text-xs text-zinc-400 sm:block">{academics.activeYear ? `Academic session ${academics.activeYear}` : "No active session"}</p></div></div>
        <div className="flex shrink-0 items-center gap-2 sm:gap-4"><DemoModeSwitch/><span className="hidden rounded-full border border-[#E4E4E7] bg-white px-3 py-2 text-[11px] font-bold text-zinc-500 xl:block">● Connected workspace</span><div ref={notificationRef} className="relative"><button onClick={()=>setNotificationOpen(x=>!x)} aria-label="Notifications" aria-expanded={notificationOpen} className="flex size-10 items-center justify-center rounded-xl border border-[#E4E4E7] bg-white hover:bg-[#F7FEE7]"><Bell size={18}/></button>{notificationOpen&&<div className="absolute right-0 top-12 z-50 w-[min(290px,calc(100vw-28px))] rounded-2xl border border-zinc-200 bg-white p-4 shadow-xl"><p className="text-xs font-extrabold">Notifications</p><p className="mt-2 text-xs leading-5 text-zinc-500">Open the notice board for school announcements.</p><button className="mt-3 text-xs font-bold text-lime-700" onClick={()=>setNotificationOpen(false)}>Close</button></div>}</div><NavLink to={`/${role}/profile`} aria-label="Open my profile" className="flex size-10 items-center justify-center rounded-xl bg-[#18181B] text-xs font-extrabold text-[#A3E635]">{user?.initials}</NavLink></div>
      </header>
      <main id="main-content" tabIndex={-1} className="mx-auto w-full max-w-[1660px] px-4 pb-12 pt-7 sm:px-7 sm:pt-9 xl:px-10"><Outlet/></main>
    </div>
  </div>;
}
