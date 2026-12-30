import { BASE_SLOT_TIMES, getSlotTimeRange, parseTimeToMinutes } from './periodTimes.js';
import { resolveCustomCourseSchedule } from './timetableOverrides.js';
import { isCourseActiveInWeek } from './courseWeeks.js';
import { parseExamDateTime } from './examTime.js';
import { expandOccupancy } from '../services/academic/classroomSchedule.js';

const clock=m=>String(Math.floor(m/60)).padStart(2,'0')+':'+String(m%60).padStart(2,'0');
const compact=s=>String(s||'').replace(/\s+/g,'');
export function campusClock(now = new Date()) {
  const parts=Object.fromEntries(new Intl.DateTimeFormat('en-CA',{timeZone:'Asia/Shanghai',year:'numeric',month:'2-digit',day:'2-digit',hour:'2-digit',minute:'2-digit',hourCycle:'h23'}).formatToParts(now).map(p=>[p.type,p.value]));
  return {date:`${parts.year}-${parts.month}-${parts.day}`,minutes:Number(parts.hour)*60+Number(parts.minute)};
}
export function dateForStudyDay(semester,week,day){
  if(!semester?.startDate || !Number.isInteger(week)||week<1||week>semester.teachingWeeks||day<1||day>7)return '';
  const t=Date.parse(semester.startDate+'T00:00:00Z')+((week-1)*7+day-1)*86400000;
  return Number.isFinite(t)?new Date(t).toISOString().slice(0,10):'';
}
const season=s=>compact(s).match(/^(\d{4})(?:-\d{4})?(?:学年)?(春|秋)/)?.slice(1).join('')||'';
export function matchesStudySchedule(schedule,{week,day,date,semester,building}){
  const md=date?.slice(5).split('-').map(Number).join('-');
  const returned=String(schedule?.date||'').split('-').map(Number).join('-');
  return Boolean(date&&schedule?.dayVerified&&schedule.week===week&&schedule.day===day&&
    compact(schedule.buildingName)===compact(building)&&season(schedule.semester)&&season(schedule.semester)===season(semester)&&md===returned);
}
export function studyableRoom(room) {
  return room?.occupancyVerified===true && Number(room.scheduleCapacity)>0 &&
    /教室|自习室/.test(room.roomType||'') && !/实验|机房|专用|研究|设计/.test(room.roomType||'');
}
// A long lunch/dinner break is not automatically an available room interval.
export function classroomFreeWindows(room,day) {
  if(!studyableRoom(room))return [];
  const occupied=expandOccupancy(room.occupancy);
  const windows=[];
  for(const {period} of BASE_SLOT_TIMES){
    if(occupied.has(day+'-'+period))continue;
    const r=getSlotTimeRange(period,'base');
    const last=windows.at(-1);
    if(last&&period===last.last+1&&r.startMinutes-last.end<=20){last.end=r.endMinutes;last.last=period;}
    else windows.push({start:r.startMinutes,end:r.endMinutes,last:period});
  }
  return windows.map(({start,end})=>({start,end}));
}
// Portable intersection/subtraction rule; all endpoints are minutes in the school's local day.
export function studyWindows(roomWindows,busy,{buffer=15,minMinutes=45,notBefore=0}={}){
  const items=busy.filter(b=>Number.isFinite(b.start)&&Number.isFinite(b.end)&&b.end>b.start).sort((a,b)=>a.start-b.start);
  const results=[];
  for(const w of roomWindows){
    const lower=Math.max(w.start,notBefore);
    let cursor=lower;
    for(const c of items){
      const start=c.start-buffer,end=c.end+buffer;
      if(end<=cursor)continue;
      if(start>=w.end)break;
      if(start-cursor>=minMinutes)results.push({start:cursor,end:start});
      cursor=Math.max(cursor,end);
      if(cursor>=w.end)break;
    }
    if(w.end-cursor>=minMinutes)results.push({start:cursor,end:w.end});
  }
  return results.map(r=>({...r,duration:r.end-r.start})).sort((a,b)=>a.start-b.start||b.duration-a.duration);
}
function exactSource(cell,source) {
  if(!source || Number(cell.day)!==Number(source.originDay)||cell.courseName!==source.courseName)return false;
  const periods=source.originBaseSections?.length?source.originBaseSections.map(Number):[Number(source.originCombineSection)*2-1,Number(source.originCombineSection)*2];
  return periods.includes(Number(cell.sectionIndex))&&(source.courseSeq||source.originTeacher||source.originLocation)&&
    (!source.courseSeq||String(source.courseSeq)===String(cell.courseSeq))&&
    (!source.originTeacher||source.originTeacher===cell.teacher)&&(!source.originLocation||source.originLocation===cell.location);
}
function exactRange(a,b){
  const startMinutes=parseTimeToMinutes(a),endMinutes=parseTimeToMinutes(b);
  return startMinutes!==null&&endMinutes!==null&&endMinutes>startMinutes?{startMinutes,endMinutes}:null;
}
export function personalStudyBusy(context,week,day) {
  const busy=[];
  let unknownExam=false,uncertainCourse=false;
  const add=(t,name,location,exam=false)=>{
    if(!t||t.endMinutes<=t.startMinutes){if(exam)unknownExam=true;else uncertainCourse=true;return}
    busy.push({start:t.startMinutes,end:t.endMinutes,name,location:location||'',exam});
  };
  const moves=context.reschedules||[],cancelled=context.cancelledCourses||[];
  for(const cell of context.rawBase||[]){
    if(Number(cell.day)!==day||!isCourseActiveInWeek(cell,week))continue;
    if(moves.some(r=>Number(r.week)===week&&exactSource(cell,r.sourceMatch))||cancelled.some(r=>Number(r.week)===week&&exactSource(cell,r.sourceMatch)))continue;
    add(getSlotTimeRange(cell.sectionIndex,'base'),cell.courseName,cell.location);
  }
  for(const r of moves.filter(r=>Number(r.targetWeek||r.week)===week&&Number(r.targetDay)===day)){
    const base=r.targetSectionMode==='base';
    add(getSlotTimeRange(base?r.targetBaseSection:r.targetCombineSection,base?'base':'combine'),r.sourceMatch?.courseName,r.location);
  }
  for(const c of (context.customCourses||[]).filter(c=>Number(c.week)===week&&Number(c.day)===day)){
    if(c.timeMode==='custom'){add(exactRange(c.startTime,c.endTime),c.courseName,c.location);continue}
    const schedule=resolveCustomCourseSchedule(c);
    add(exactRange(schedule.startTime,schedule.endTime),c.courseName,c.location);
  }
  for(const e of context.exams||[]){
    const parsed=parseExamDateTime(e.time);
    if(!parsed||Number(context.weekForDate?.(parsed.date))!==week||(parsed.date.getDay()||7)!==day)continue;
    const m=String(e.time||'').match(/(\d{1,2})[:：](\d{2})\s*(?:[-–—~～]+|至|to)\s*(\d{1,2})[:：](\d{2})/);
    add(m?exactRange(m[1]+':'+m[2],m[3]+':'+m[4]):null,e.courseName,e.location,true);
  }
  return {busy,unknownExam,uncertainCourse};
}
export function studyCampusMismatch(campus,location){
  const names=['西区','南区','东区','北区'];
  const home=names.find(n=>String(campus||'').includes(n));
  return Boolean(home&&names.some(n=>n!==home&&String(location||'').includes(n)));
}
export function rankStudyRooms(rooms,day,busy,opts){
  const out=[];
  for(const room of rooms||[]){
    const best=studyWindows(classroomFreeWindows(room,day),busy,opts)[0];
    if(!best)continue;
    const previous=busy.filter(b=>b.end<=best.start).sort((a,b)=>b.end-a.end)[0];
    const next=busy.filter(b=>b.start>=best.end).sort((a,b)=>a.start-b.start)[0];
    out.push({...best,roomId:String(room.id||room.name),roomName:room.name,seats:room.seats,previous,next});
  }
  return out.sort((a,b)=>a.start-b.start||b.duration-a.duration||a.roomName.localeCompare(b.roomName,'zh-Hans-CN')).slice(0,3);
}
export function studyClockLabel(minutes){return clock(minutes);}
export function studyTimeLabel(start,end){return clock(start)+'–'+clock(end);}
