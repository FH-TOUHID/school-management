// Dates follow the school's Bangladesh timezone, not the browser's timezone.
function schoolISO(date) {
  const parts = new Intl.DateTimeFormat('en-CA', {timeZone:'Asia/Dhaka',year:'numeric',month:'2-digit',day:'2-digit'}).formatToParts(date);
  const values = Object.fromEntries(parts.map(p=>[p.type,p.value]));
  return `${values.year}-${values.month}-${values.day}`;
}
export const todayISO = (now = new Date()) => schoolISO(now);
export const offsetISO = (days, now = new Date()) => schoolISO(new Date(now.getTime()+days*86400000));
