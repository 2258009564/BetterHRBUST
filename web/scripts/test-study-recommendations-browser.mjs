import assert from 'node:assert/strict';
import {createRequire} from 'node:module';
import {createServer} from 'vite';
const {chromium}=createRequire(import.meta.url)(process.env.PLAYWRIGHT_MODULE_PATH||'playwright');
const server=await createServer({server:{port:0,host:'127.0.0.1'},logLevel:'error'});
let browser;
try{
 await server.listen();const url=server.resolvedUrls.local[0];
 browser=await chromium.launch({executablePath:process.env.CHROMIUM_PATH||undefined});
 const page=await browser.newPage({viewport:{width:390,height:900},reducedMotion:'reduce',timezoneId:'Asia/Shanghai'});
 await page.clock.setFixedTime(new Date('2026-11-01T04:00:00Z'));
 const errors=[];page.on('pageerror',e=>errors.push(e.message));
 await page.route('**/*',route=>{const r=new URL(route.request().url());return r.origin===new URL(url).origin&&!r.pathname.startsWith('/academic/')?route.continue():route.abort();});
 await page.addInitScript(()=>{
  localStorage.setItem('better_hrbust_has_session','true');
  localStorage.setItem('better_hrbust_cached_profile',JSON.stringify({studentNumber:'sample-a',internalId:'a'}));
  let d=new Date();localStorage.setItem('better_hrbust_cache_sync_meta',JSON.stringify({lastSyncDate:[d.getFullYear(),String(d.getMonth()+1).padStart(2,'0'),String(d.getDate()).padStart(2,'0')].join('-')}));
 });
 await page.goto(url);
 await page.evaluate(async()=>{
  const {useSession}=await import('/src/composables/useSession.js');
  const {useAcademicData}=await import('/src/composables/useAcademicData.js');
  const {academicApi:api}=await import('/src/services/academic/api.js');
  const {parseClassroomDaySchedule}=await import('/src/services/academic/parser.js');
  const {semesterOn}=await import('/src/utils/schoolCalendar.js');
  const {dateForStudyDay,campusClock}=await import('/src/utils/studyRecommendations.js');
  const s=useSession(),data=useAcademicData(),semester=semesterOn();
  const week=s.currentWeek.value;
  const tomorrow=new Date(campusClock().date+'T00:00:00Z');tomorrow.setUTCDate(tomorrow.getUTCDate()+1);
  const day=tomorrow.getUTCDay()||7;
  const targetWeek=day===1?week+1:week;
  const dayNames=['周一','周二','周三','周四','周五','周六','周日'];
  const a={id:day+'-1',courseId:'11',courseName:'算法',courseSeq:'2',teacher:'甲',day,sectionIndex:1,weeks:'1-26周',location:'西区新教学楼A310'};
  const b={...a,id:day+'-2',courseId:'12',courseName:'软件体系结构',courseSeq:'3',sectionIndex:3,location:'西区一号楼B110'};
  let wrong=false,partial=false,unknownExam=false;const term=semester.label.replace(' ','');
  function row(id,name,type,occupied=[],capacity=40,complete=true){
   const cells=Array.from({length:complete?12:8},(_,i)=>'<td>'+(occupied.includes(i+1)?'<font color="#FF0000">●</font>':'&nbsp;')+'</td>').join('');
   return '<tr id="tr'+id+'"><td>'+name+'</td><td>40</td><td>'+capacity+'</td><td>20</td><td>排椅</td><td>'+type+'</td><td><table><tr>'+Array.from({length:12},(_,i)=>'<td>第'+(i+1)+'节</td>').join('')+'</tr><tr>'+cells+'</tr></table></td></tr>';
  }
  Object.assign(api,{
   getPersonalInfo:async()=>({studentNumber:'sample-a'}),getStudentContext:async()=>({studentId:'a',year:'46',term:'2',courses:[]}),
   getScores:async()=>({scores:[]}),getCurriculumPlan:async()=>({groups:[]}),getExams:async()=>unknownExam?[{courseName:'日期明确时间待定的考试',time:dateForStudyDay(semester,targetWeek,day)}]:[],
   getCalendarInfo:async()=>({notices:[]}),
   getTimetable:async({sectionType})=>({completeGrid:!partial||sectionType==='COMBINE',cells:sectionType==='BASE'?[a,b]:[a,{...b,sectionIndex:2}],unarranged:[]}),
   getClassroomQueryOptions:async()=>({areas:[{id:'west',name:'西区'}],weeks:[...Array(26)].map((_,i)=>({id:i+1,name:'第'+(i+1)+'周'})),days:dayNames.map((name,i)=>({id:i+1,name}))}),
   getClassroomBuildings:async()=>({buildings:[{id:'b1',name:'西区一号楼'}]}),
   getClassroomDaySchedule:async({week,day})=>parseClassroomDaySchedule(
    '<table id="title"><tr><td><div>'+term+(wrong?'东区二号楼':'西区一号楼')+' 第'+week+'周 '+dayNames[day-1]+'('+dateForStudyDay(semester,week,day).slice(5)+') 教室占用维护</div></td></tr></table><table class="infolist_tab"><tr><th>名称</th></tr>'+
    row(1,'西1-301','多媒体教室')+row(2,'西1-302','普通教室',[2])+row(3,'缺格教室999','普通教室',[],40,false)+row(4,'专业实验室','实验室',[],40)+row(5,'不可排课','普通教室',[],0)+'</table>',day)
  });
  window.flow={data,s,week:targetWeek,day,dayName:dayNames[day-1],wrong:v=>wrong=v,partial:v=>partial=v,unknown:v=>unknownExam=v,sync:()=>data.refreshAll()};
  await data.refreshAll();s.navigateTo('classroom');
 });
 const recommendation=page.locator('details.study');await recommendation.waitFor();
 const {week,dayName}=await page.evaluate(()=>({week:flow.week,dayName:flow.dayName}));
 const weekSelect=page.getByRole('button',{name:'教学周',exact:true});await weekSelect.click();
 await page.getByRole('option',{name:'第 '+week+' 周',exact:true}).click();
 const weekday=page.getByRole('button',{name:'星期',exact:true});await weekday.click();
 await page.getByRole('option',{name:dayName,exact:true}).click();
 await recommendation.locator('summary').click();
 await recommendation.getByText('西1-301',{exact:true}).waitFor();
 assert.match(await recommendation.innerText(),/09:10–09:55/);
 assert.match(await recommendation.innerText(),/西区新教学楼A310/);
 assert.match(await recommendation.innerText(),/西区一号楼B110/);
 assert.equal(await recommendation.getByText('缺格教室999',{exact:true}).count(),0);
 assert.equal(await recommendation.getByText('专业实验室',{exact:true}).count(),0);
 assert.equal(await recommendation.getByText('不可排课',{exact:true}).count(),0);
 for(const width of [390,1280]){
  await page.setViewportSize({width,height:900});
  for(const theme of ['light','dark']){
   await page.evaluate(async t=>{const {useTheme}=await import('/src/composables/useTheme.js');useTheme().setTheme(t);},theme);
   await page.waitForFunction(t=>document.documentElement.classList.contains('dark')===(t==='dark'),theme);
   assert.equal(await recommendation.evaluate(el=>el.scrollWidth<=el.clientWidth),true);
   if(process.env.VISUAL_CHECK_DIR)await recommendation.screenshot({path:process.env.VISUAL_CHECK_DIR+'/'+width+'-'+theme+'.png',animations:'disabled'});
  }
 }
 await recommendation.getByLabel('最低自习时长').selectOption('60');
 assert.equal(await recommendation.getByText('09:10–09:55',{exact:true}).count(),0);
 assert.match(await recommendation.innerText(),/13:30/);
 await page.evaluate(()=>flow.wrong(true));await page.getByRole('button',{name:'查询',exact:true}).click();
 await recommendation.getByText('本次占用表未能核对所选教学楼和日期，请重新查询。',{exact:true}).waitFor();
 await page.getByText(/教务返回了其他教学楼/).waitFor();
 await page.evaluate(()=>flow.wrong(false));await page.getByRole('button',{name:'查询',exact:true}).click();
 await recommendation.getByText('西1-301',{exact:true}).waitFor();
 await page.evaluate(()=>{flow.partial(true);});await page.evaluate(()=>flow.sync());
 await recommendation.getByText('先同步完整的个人课表，再根据上课和考试时间找空档。',{exact:true}).waitFor();
 await page.evaluate(()=>flow.partial(false));await recommendation.getByRole('button',{name:'刷新个人课表'}).click();
 await recommendation.getByText('西1-301',{exact:true}).waitFor();
 await page.evaluate(async()=>{
  const {saveAcademicBase}=await import('/src/services/academic/base.js');
  saveAcademicBase('https://fixture.invalid/academic/');await flow.sync();
 });
 await recommendation.getByText('先同步完整的个人课表，再根据上课和考试时间找空档。',{exact:true}).waitFor();
 await page.evaluate(async()=>{const {resetAcademicBase}=await import('/src/services/academic/base.js');resetAcademicBase();await flow.sync();});
 await recommendation.getByText('西1-301',{exact:true}).waitFor();
 await page.evaluate(()=>flow.unknown(true));await page.evaluate(()=>flow.sync());
 await recommendation.getByText('当天有考试时间待定，请先核实考试时间。',{exact:true}).waitFor();
 await page.evaluate(async()=>{
   flow.unknown(false);const proto=Storage.prototype;const write=proto.setItem;
   proto.setItem=function(k,v){if(k==='better_hrbust_cache_timetable_base')throw new Error('synthetic write failed');return write.call(this,k,v)};
   await flow.sync();proto.setItem=write;
 });
 const pairIds=await page.evaluate(()=>[
   JSON.parse(localStorage.getItem('better_hrbust_cache_timetable')).verifiedStudyPair,
   JSON.parse(localStorage.getItem('better_hrbust_cache_timetable_base')).verifiedStudyPair
 ]);
 assert.notEqual(pairIds[0],pairIds[1],'mixed persisted tables have different pair tokens');
 await page.reload();
 assert.equal(await page.evaluate(async()=>{
   const {useSession}=await import('/src/composables/useSession.js');const {useAcademicData}=await import('/src/composables/useAcademicData.js');
   const s=useSession();s.studentNumber.value='sample-a';s.studentId.value='a';s.currentSemester.yearId='46';s.currentSemester.termId='2';
   return useAcademicData().verifiedStudySchedule.value;
 }),false,'cold start cannot accept mixed persisted pair');

 assert.deepEqual(errors,[]);
 console.log('通过：真实空教室入口结合个人课表、准确日期和楼名、时长选择、专业教室/缺格排除、坏响应、课表缺失及恢复、待定考试、双宽度浅深色。');
}finally{if(browser)await browser.close();await server.close();}
