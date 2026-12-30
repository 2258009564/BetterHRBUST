import assert from 'node:assert/strict';
import test from 'node:test';
import { summarizeClassroomCoverage } from '../src/services/academic/classroomSchedule.js';

const room=(name,day,verified=true,busy=0)=>({name,id:name,occupancyVerified:verified,occupancy:busy?[{day,start:1,span:busy}]:[]});
const entry=(day,rooms,week=10,dayVerified=true)=>({day,schedule:{day,week,dayVerified,rooms}});
test('verified days, missing room and truncated occupied rows stay distinct',()=>{
 const entries=[entry(1,[room('A',1,true,2),room('B',1,false)]),entry(2,[room('B',2)]),entry(3,[room('A',3,true,12)])];
 const all=Object.fromEntries(summarizeClassroomCoverage(entries,10).map(r=>[r.name,r]));
 assert.deepEqual(all.A.knownDays,[1,3]);assert.equal(all.A.freeSpan,10);assert.deepEqual(all.A.unknownDays,[2,4,5,6,7]);
 assert.equal(all.B.freeSpan,12);assert.deepEqual(all.B.knownDays,[2]);
 const monday=Object.fromEntries(summarizeClassroomCoverage(entries,10,1).map(r=>[r.name,r]));
 assert.equal(monday.B.freeSpan,0);assert.deepEqual(monday.B.unknownDays,[1]);
});
test('all seven verified days can be empty, unseen/mismatched heading cannot',()=>{
 const entries=Array.from({length:7},(_,i)=>entry(i+1,[room('C',i+1)]));
 const [known]=summarizeClassroomCoverage(entries,10);assert.equal(known.freeSpan,84);assert.equal(known.unknownDays.length,0);
 const [wrong]=summarizeClassroomCoverage(entries,11);assert.equal(wrong.freeSpan,0);assert.equal(wrong.unknownDays.length,7);
 const [noHeading]=summarizeClassroomCoverage([entry(1,[room('C',1)],10,false)],10,1);assert.equal(noHeading.freeSpan,0);
});
