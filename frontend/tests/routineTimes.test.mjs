import test from 'node:test';
import assert from 'node:assert/strict';
import {routineTimeLabel, routineDuration, compareRoutineTime, defaultRoutineTimes} from '../src/utils/routineTimes.mjs';
test('legacy and custom timings display accurately',()=>{assert.equal(routineTimeLabel({period:3}),'10:45 – 11:30');assert.equal(routineTimeLabel({period:8,startTime:'14:10',endTime:'14:35'}),'14:10 – 14:35');assert.equal(routineTimeLabel({period:8}),'Time not set');});
test('strict valid same-day times and duration',()=>{assert.equal(routineDuration('09:00','09:45'),45);for(const [a,b] of [['9:00','10:00'],['10:00','09:00'],['24:00','24:30'],['09:00','09:00'],['09:00','']])assert.equal(routineDuration(a,b),null);});
test('sort by actual time instead of period number',()=>{assert.deepEqual([{period:1,startTime:'11:00',endTime:'12:00'},{period:8,startTime:'09:00',endTime:'10:00'}].sort(compareRoutineTime).map(r=>r.period),[8,1]);});
test('legacy times retained; extra periods need input',()=>{assert.deepEqual(defaultRoutineTimes(5),{startTime:'12:45',endTime:'13:30'});assert.deepEqual(defaultRoutineTimes(6),{startTime:'',endTime:''});});
