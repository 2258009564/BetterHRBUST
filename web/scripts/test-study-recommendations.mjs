import assert from 'node:assert/strict';
import test from 'node:test';
import {readFileSync} from 'node:fs';
import {studyWindows,classroomFreeWindows,matchesStudySchedule,personalStudyBusy,rankStudyRooms,campusClock,dateForStudyDay,studyCampusMismatch} from '../src/utils/studyRecommendations.js';
const vectors=JSON.parse(readFileSync(new URL('../../shared/testdata/study-windows.json',import.meta.url),'utf8'));
for(const v of vectors.cases)test(v.name,()=>assert.deepEqual(studyWindows(v.roomWindows,v.busy,v.options),v.expected));
const room=(p={})=>({name:'西1-301',id:'1',roomType:'多媒体教室',scheduleCapacity:40,seats:40,occupancyVerified:true,occupancy:[],...p});
test('只推荐有完整占用格、普通可用教室；连续空档避开占用和长午休',()=>{
 assert.deepEqual(classroomFreeWindows(room({occupancyVerified:false}),1),[]);
 assert.deepEqual(classroomFreeWindows(room({roomType:'建筑设计室'}),1),[]);
 assert.deepEqual(classroomFreeWindows(room({scheduleCapacity:0}),1),[]);
 const windows=classroomFreeWindows(room({occupancy:[{day:1,start:2,span:1}]}),1);
 assert.deepEqual(windows,[{start:490,end:535},{start:610,end:710},{start:810,end:1030},{start:1080,end:1290}]);
});
test('日期、校区楼名、周次、星期都要对应教务响应的明确标题',()=>{
 const options={week:10,day:1,date:'2026-11-02',semester:'2026 秋',building:'西区一号楼'};
 const s={week:10,day:1,date:'11-02',dayVerified:true,semester:'2026秋',buildingName:'西区一号楼'};
 assert.equal(matchesStudySchedule(s,options),true);
 for(const opts of [{dayVerified:false},{day:2},{week:11},{buildingName:'东区一号楼'},{date:'11-03'},{semester:'2027春'}])assert.equal(matchesStudySchedule({...s,...opts},options),false);
 assert.deepEqual(campusClock(new Date('2026-12-29T17:05:00Z')),{date:'2026-12-30',minutes:65});
 assert.equal(dateForStudyDay({startDate:'2026-08-31',teachingWeeks:19},10,1),'2026-11-02');
});
test('个人时间包括课表与真实考试，本地停课/调课覆盖生效，待定考试另行暴露',()=>{
 const c={id:'1-1',courseId:'a',courseName:'算法',courseSeq:'1',day:1,sectionIndex:1,weeks:'1-16周'};
 const context={rawBase:[c],reschedules:[],customCourses:[],cancelledCourses:[],exams:[{courseName:'考试',time:'2026-11-02 10:10-11:00'},{courseName:'待定',time:'2026-11-02'}],weekForDate:()=>10};
 const got=personalStudyBusy(context,10,1);
 assert.equal(got.unknownExam,true);assert.equal(got.busy.length,2);
 assert.equal(got.busy.find(x=>x.exam).start,610);
 const result=rankStudyRooms([room(),room({id:'2',name:'西1-302',occupancyVerified:false})],1,got.busy,{buffer:15,minMinutes:45,notBefore:540});
 assert.equal(result.length,1);assert.equal(result[0].start,550);assert.equal(result[0].end,595);
});

test('弱身份停课不能误删同名实际课程；准确调课使用完整大节且跨校区仅提示',()=>{
 const raw={courseName:'算法',courseSeq:'1',teacher:'甲',location:'西区A310',day:1,sectionIndex:1,weeks:'1-19周'};
 const weak={week:10,sourceMatch:{courseName:'算法',originDay:1,originBaseSections:[1,2]}};
 const context={rawBase:[raw],cancelledCourses:[weak],reschedules:[],exams:[]};
 assert.equal(personalStudyBusy(context,10,1).busy.length,1);
 const move={...weak,targetWeek:10,targetDay:1,targetSectionMode:'combine',targetCombineSection:3,targetBaseSection:5,location:'南区B407',
  sourceMatch:{...weak.sourceMatch,courseSeq:'1',originTeacher:'甲',originLocation:'西区A310'}};
 const got=personalStudyBusy({...context,cancelledCourses:[],reschedules:[move]},10,1);
 assert.deepEqual(got.busy.map(({start,end})=>[start,end]),[[810,910]]);
 assert.equal(studyCampusMismatch('西区','南区B407'),true);
 assert.equal(studyCampusMismatch('西区','A310'),false);
});
