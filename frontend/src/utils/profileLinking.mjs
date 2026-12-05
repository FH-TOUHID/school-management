const normalize = value => String(value ?? '').toLowerCase().trim();
export function filterAccounts(accounts, query='', role='', links={}, unlinkedOnly=false, accountId='') {
  const q=normalize(query);
  return accounts.filter(a => (!role || a.role===role) && (!unlinkedOnly || !links[a.id] || a.id===accountId) && normalize(`${a.name} ${a.loginId} ${a.id}`).includes(q));
}
export function filterProfiles(profiles, {query='', className='', section='', links={}, accountId=''}={}) {
  const q=normalize(query);
  const unavailable=new Set(Object.entries(links).filter(([id])=>id!==accountId).map(([,pid])=>pid));
  return profiles.filter(p=>!unavailable.has(p.id) && (!className || p.className===className) && (!section || p.section===section) && (!q || (/^\d+$/.test(q) ? normalize(p.roll)===q : normalize(`${p.name} ${p.id} ${p.designation??''} ${p.email??''} ${p.className??''}${p.section??''}`).includes(q))));
}
export function setProfileLink(snapshot, account, profileId) {
  if (!account?.id || !['student','teacher'].includes(account.role)) throw Error('Select a valid login account.');
  if (!profileId) { delete snapshot.links[account.id]; return; }
  const profiles=account.role==='student'?snapshot.students:snapshot.teachers;
  if (!profiles.some(p=>p.id===profileId)) throw Error('The selected profile is not available for this role.');
  if (Object.entries(snapshot.links).some(([id,pid])=>id!==account.id && pid===profileId)) throw Error('This profile is already linked to another account.');
  snapshot.links[account.id]=profileId;
}
export async function createLinkedAccount({createAccount,mutate,account,profileId}) {
  const {user}=await createAccount(account);
  let linkError='';
  if (profileId) {
    try { await mutate(s=>setProfileLink(s,user,profileId)); }
    catch(e) { linkError=e.message || 'Could not save profile link.'; }
  }
  return {user,linkError};
}
