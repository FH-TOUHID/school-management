import { BookOpenText, CalendarCheck2, CalendarDays, ClipboardList, GraduationCap, LayoutDashboard, Megaphone, ShieldCheck, UsersRound } from 'lucide-react';

export const navigation = [
  { label: 'Dashboard', to: '/admin/dashboard', icon: LayoutDashboard },
  { label: 'Students', to: '/admin/students', icon: GraduationCap },
  { label: 'Accounts', to: '/admin/accounts', icon: ShieldCheck },
  { label: 'Teachers', to: '/admin/teachers', icon: UsersRound },
  { label: 'Classes & subjects', to: '/admin/academics', icon: BookOpenText },
  { label: 'Attendance', to: '/admin/attendance', icon: CalendarCheck2 },
  { label: 'Class routine', to: '/admin/routine', icon: CalendarDays },
  { label: 'Exams & results', to: '/admin/exams', icon: ClipboardList },
  { label: 'Notices', to: '/admin/notices', icon: Megaphone },
];
