import test from 'node:test';
import assert from 'node:assert/strict';
import { attendanceSections, buildAttendanceOverview } from '../src/utils/attendanceOverview.mjs';

const academics={activeYear:'2026',classes:[{name:'9',sections:['A','B']}]};
const students=[
  {id:'one',name:'One',roll:'1',status:'Active',academicYear:'2026',className:'9',section:'A'},
  {id:'two',name:'Two',roll:'2',status:'Active',academicYear:'2026',className:'9',section:'A'},
  {id:'moved',name:'Moved',roll:'3',status:'Active',academicYear:'2026',className:'9',section:'B'},
  {id:'inactive',name:'Inactive',roll:'4',status:'Inactive',academicYear:'2026',className:'9',section:'A'},
];
const record=(studentId,status,date='2026-06-01',section='A')=>({studentId,status,date,className:'9',section,academicYear:date.slice(0,4)});
const attendance=[record('one','present'),record('moved','late'),record('inactive','leave'),record('one','absent','2026-06-02'),record('two','present','2025-06-01','C')];

test('saved records include former and inactive students; current roster has a separate unmarked count',()=>{
  const result=buildAttendanceOverview(academics,students,attendance,'9','A','2026-06-01');
  assert.equal(result.rosterCount,2);
  assert.equal(result.unmarked,1);
  assert.deepEqual(result.counts,{present:1,absent:0,late:1,leave:1});
  assert.deepEqual(result.rows.map(r=>[r.id,r.status,r.historical]),[['one','present',false],['two','',false],['moved','late',true],['inactive','leave',true]]);
  assert.equal(result.savedCount,3);
});
test('former sections remain selectable and past years do not invent a historical roster',()=>{
  assert.deepEqual(attendanceSections(academics,attendance),[{name:'9',sections:['A','B','C']}]);
  const result=buildAttendanceOverview(academics,students,attendance,'9','C','2025-06-01');
  assert.equal(result.rosterCount,0);
  assert.equal(result.unmarked,0);
  assert.equal(result.rows.length,1);
  assert.equal(result.rows[0].name,'Two');
  assert.equal(result.rows[0].roll,'');
});
test('history summarizes only the selected section, including leave and chronological ordering',()=>{
  const result=buildAttendanceOverview(academics,students,attendance,'9','A','2026-06-01');
  assert.deepEqual(result.history.map(h=>[h.date,h.present,h.absent,h.late,h.leave,h.total]),[['2026-06-02',0,1,0,0,1],['2026-06-01',1,0,1,1,3]]);
});
