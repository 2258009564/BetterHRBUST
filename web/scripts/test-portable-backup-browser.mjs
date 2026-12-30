import assert from 'node:assert/strict';
import {readFile} from 'node:fs/promises';
import {createRequire} from 'node:module';
import {createServer} from 'vite';
const {chromium}=createRequire(import.meta.url)(process.env.PLAYWRIGHT_MODULE_PATH||'playwright');
const server=await createServer({server:{port:0,host:'127.0.0.1'},logLevel:'error'});
const file=JSON.parse(await readFile(new URL('../../shared/testdata/portable-backup.json',import.meta.url)));
let browser;
try {
 await server.listen();
 const url=server.resolvedUrls.local[0];
 browser=await chromium.launch({executablePath:process.env.CHROMIUM_PATH||undefined,args:['--no-sandbox','--disable-gpu']});
 const page=await browser.newPage({viewport:{width:390,height:844},acceptDownloads:true,reducedMotion:'reduce'});
 const errors=[];page.on('pageerror',e=>errors.push(e.message));
 await page.route('**/*',route=>{
  const r=new URL(route.request().url());return r.origin===new URL(url).origin&&!r.pathname.startsWith('/academic/')?route.continue():route.abort();
 });
 await page.addInitScript(()=>{
  if(localStorage.getItem('test-seeded'))return;
  localStorage.setItem('test-seeded','1');
  localStorage.setItem('better_hrbust_has_session','true');
  localStorage.setItem('better_hrbust_cached_profile',JSON.stringify({studentNumber:'sample-private-account',internalId:'private-id'}));
  localStorage.setItem('better_hrbust_ai_api_key','FAKE-SECRET-MUST-NOT-EXPORT');
  const d=new Date();
  localStorage.setItem('better_hrbust_cache_sync_meta',JSON.stringify({lastSyncDate:[d.getFullYear(),String(d.getMonth()+1).padStart(2,'0'),String(d.getDate()).padStart(2,'0')].join('-')}));
 });
 await page.goto(url);
 await page.evaluate(async()=>{
  const {useSession}=await import('/src/composables/useSession.js');
  const {useAcademicData}=await import('/src/composables/useAcademicData.js');
  const {academicApi:api}=await import('/src/services/academic/api.js');
  const session=useSession(),data=useAcademicData();let year='2026',term='2';
  Object.assign(api,{
   getPersonalInfo:async()=>({studentNumber:'sample-private-account'}),getStudentContext:async()=>({studentId:'private-id',year,term,courses:[]}),
   getScores:async()=>({scores:[]}),getCurriculumPlan:async()=>({groups:[]}),getExams:async()=>[],getCalendarInfo:async()=>({notices:[]}),
   getTimetable:async()=>({cells:[{courseName:'教务课',courseSeq:'2',day:1,sectionIndex:1,teacher:'甲',location:'A310',weeks:'1-16周'}],unarranged:[]}),
  });
  window.flow={data,term:v=>{term=v},sync:()=>data.refreshAll()};
  await data.refreshAll();
  data.upsertCustomCourse({id:'existing',courseName:'已有课',week:3,day:1,category:'lab',slotType:'combine',slotPeriod:1});
  session.navigateTo('settings');
 });
 const card=page.locator('h3').filter({hasText:'本地备份'}).locator('../..');
 await page.getByText('本地备份',{exact:true}).waitFor();
 const inputs=page.getByLabel(/本学期手动课程/);
 await inputs.check();
 await page.getByLabel(/外观模式/).check();
 const download=page.waitForEvent('download');
 await page.getByRole('button',{name:'导出所选内容'}).click();
 const d=await download;
 const raw=await readFile(await d.path(),'utf8');
 const exported=JSON.parse(raw);
 assert.equal(exported.semester,'2026-2');
 assert.equal(exported.courses.length,1);
 assert.equal(exported.courses[0].start,'08:10');assert.equal(exported.courses[0].end,'09:50');
 assert(!raw.includes('private-id')&&!raw.includes('sample-private-account')&&!raw.includes('FAKE-SECRET'));
 const upload=page.locator('input[accept=".json,application/json"]');
 const valid=file.cases.find(c=>c.name==='complete').raw;
 await upload.setInputFiles({name:'backup.json',mimeType:'application/json',buffer:Buffer.from(valid)});
 try{await page.getByText('新增 2 项，跳过重复 1 项。').waitFor({timeout:8000})}catch(e){console.log('PREVIEW',await page.locator('#main-content').innerText());console.log('ERRORS',errors);throw e;}
 for(const width of [390,1280]){
  await page.setViewportSize({width,height:900});
  for(const theme of ['light','dark']){
   await page.evaluate(async t=>{const {useTheme}=await import('/src/composables/useTheme.js');useTheme().setTheme(t)},theme);
   await page.waitForFunction(t=>document.documentElement.classList.contains('dark')===(t==='dark'),theme);
   assert(await page.getByRole('button',{name:'恢复手动课程'}).isEnabled());
   assert(await page.locator('h3').filter({hasText:'本地备份'}).locator('../../..').evaluate(el=>el.scrollWidth<=el.clientWidth+1));
  }
 }
 // Simulate real browser quota denial; no in-memory success, no data loss.
 await page.evaluate(()=>{
  window.originalSet=Storage.prototype.setItem;
  Storage.prototype.setItem=function(key,value){if(key==='better_hrbust_cache_timetable_custom')throw new DOMException('quota','QuotaExceededError');return window.originalSet.call(this,key,value)};
 });
 await page.getByRole('button',{name:'恢复手动课程'}).click();
 await page.getByText('未能恢复：quota').waitFor();
 assert.equal(await page.evaluate(()=>flow.data.timetableCustomCourses.value.length),1);
 await page.evaluate(()=>{Storage.prototype.setItem=window.originalSet});
 await page.getByRole('button',{name:'恢复手动课程'}).click();
 await page.getByText('已恢复 2 项手动课程，跳过重复 1 项。').waitFor();
 assert.equal(await page.evaluate(()=>flow.data.timetableCustomCourses.value.length),3);
 assert(!(await page.getByRole('button',{name:'恢复手动课程'}).isEnabled()));
 await page.getByRole('button',{name:'应用此外观'}).click();
 await page.getByText('外观已恢复。').waitFor();
 await page.getByRole('button',{name:'取消',exact:true}).click();
 await upload.setInputFiles({name:'bad.json',mimeType:'application/json',buffer:Buffer.from(file.cases.find(c=>c.name==='invalid apiKey').raw)});
 await page.getByText(/无法读取备份/).waitFor();
 assert.equal(await page.evaluate(()=>flow.data.timetableCustomCourses.value.length),3);
 await page.reload();
 await page.getByText('本地备份',{exact:true}).waitFor();
 assert.equal(await page.evaluate(()=>JSON.parse(localStorage.getItem('better_hrbust_cache_timetable_custom')).length),3);
 assert.deepEqual(errors,[]);
 console.log('Real Settings view: download, private field isolation, import preview, 390/1280 × light/dark, quota failure, verified restore, duplicate re-import, appearance, invalid file, reload passed');
}finally{if(browser)await browser.close();await server.close()}
