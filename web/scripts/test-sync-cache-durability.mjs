import assert from 'node:assert/strict';
import { createServer } from 'vite';
import { createRequire } from 'node:module';
const { chromium } = createRequire(import.meta.url)(process.env.PLAYWRIGHT_MODULE_PATH || 'playwright');
const server = await createServer({ server:{host:'127.0.0.1',port:0},logLevel:'error' });
let browser;
try {
  await server.listen();
  const url = server.resolvedUrls.local[0];
  browser = await chromium.launch({executablePath:process.env.CHROMIUM_PATH||undefined,args:['--no-sandbox','--disable-gpu']});
  for (const mode of ['web','gm']) {
    const page = await browser.newPage({viewport:{width:390,height:844},reducedMotion:'reduce'});
    try {
      await page.route('**/*', route => { const req=new URL(route.request().url()); return req.origin===new URL(url).origin && !req.pathname.startsWith('/academic/') ? route.continue() : route.abort(); });
      await page.addInitScript(mode => {
        const raw = Storage.prototype.setItem;
        const prefix = mode === 'gm' ? 'gm-fixture:' : '';
        window.failCacheKey = '';
        window.failCacheMode = 'throw';
        const physical = k => prefix+k;
        if (mode === 'gm') {
          window.GM_getValue = (k, otherwise) => localStorage.getItem(physical(k)) ?? otherwise;
          window.GM_setValue = (k,v) => {
            if(k===window.failCacheKey){if(window.failCacheMode==='noop')return;throw new DOMException('quota','QuotaExceededError');}
            raw.call(localStorage,physical(k),v);
          };
          window.GM_deleteValue = k => localStorage.removeItem(physical(k));
        } else {
          Storage.prototype.setItem = function(k,v) {
            if(k===window.failCacheKey){if(window.failCacheMode==='noop')return;throw new DOMException('quota','QuotaExceededError');}
            return raw.call(this,k,v);
          };
        }
        window.stored = k => JSON.parse(localStorage.getItem(physical(k)));
        if(localStorage.getItem('durability-seeded'))return;
        raw.call(localStorage,'durability-seeded','1');
        const seed={
          better_hrbust_has_session:'true',
          better_hrbust_cached_profile:JSON.stringify({studentNumber:'synthetic',internalId:'101',realName:'测试账户'}),
          better_hrbust_cache_scores:JSON.stringify([{courseId:'C',courseName:'旧成绩',score:'65',credit:2}]),
          better_hrbust_cache_timetable:JSON.stringify({cells:[{id:'old-combine',courseName:'旧大节',location:'旧教室',day:1,sectionIndex:1}],unarranged:[]}),
          better_hrbust_cache_timetable_base:JSON.stringify({cells:[{id:'old-base',courseName:'旧小节',location:'旧教室',day:1,sectionIndex:1}],unarranged:[]}),
          better_hrbust_cache_score_years:JSON.stringify([{value:'2025',label:'旧学年'}]),
          better_hrbust_cache_sync_meta:JSON.stringify({lastSyncAt:1600000000000,lastSyncDate:'2020-09-13',lastError:''})
        };
        for(const [k,v] of Object.entries(seed))raw.call(localStorage,physical(k),v);
      },mode);
      await page.goto(url);
      await page.evaluate(async()=>{
        const {useAcademicData}=await import('/src/composables/useAcademicData.js');
        const {useSession}=await import('/src/composables/useSession.js');
        const {academicApi:api}=await import('/src/services/academic/api.js');
        Object.assign(api,{
          getPersonalInfo:async()=>({studentNumber:'synthetic',internalId:'101',realName:window.profileName||'测试账户'}),
          getStudentContext:async()=>({studentId:'101',year:'2026',term:window.fixtureTerm||'2',courses:[]}),
          getScores:async()=>({scores:[{courseId:'C',courseName:'新成绩',score:'98',credit:2}],yearOptions:[{value:'2026',label:'新学年'}]}),
          getCurriculumPlan:async()=>({groups:[]}),getExams:async()=>[{courseId:window.fixtureExam||'SYNTHETIC-EXAM',courseName:'合成考试',time:'2027-01-05',location:''}],getCalendarInfo:async()=>({notices:[]}),
          getTimetable:async({sectionType})=>({completeGrid:true,cells:[{id:sectionType,courseName:'合成课程',courseSeq:'1',teacher:'合成教师',weeks:'1-16周',location:window.fixtureRoom||'新教室',day:1,sectionIndex:1}],unarranged:[]})
        });
        window.data=useAcademicData();
        const session=useSession();session.navigateTo('academic');
        window.profileRefresh=async()=>{
          window.profileName='新档案';window.failCacheKey='better_hrbust_cached_profile';
          try{await session.refreshPersonalProfile();return {success:true};}
          catch(error){return {success:false,name:session.userProfile.realName,disk:stored('better_hrbust_cached_profile').realName};}
          finally{window.failCacheKey='';window.profileName='';}
        };
        window.proofs=()=>({journal:stored('better_hrbust_cache_official_changes_v1'),overlay:stored('better_hrbust_cache_timetable_overlay_term'),changes:data.officialChanges.value.length});
        window.runSync=async (key,mode='throw')=>{
          window.failCacheKey=key;window.failCacheMode=mode;
          try {
            const result=await data.refreshAll();
            return {result,score:data.scores.value[0]?.score,year:data.yearOptions.value[0]?.value,syncText:data.lastSyncText.value,daily:data.needsDailySync.value,diskScore:stored('better_hrbust_cache_scores')[0].score,diskYear:stored('better_hrbust_cache_score_years')[0].value,diskMeta:stored('better_hrbust_cache_sync_meta'),combine:data.timetableCombine.value.cells[0]?.location,base:data.timetableBase.value.cells[0]?.location,diskCombine:stored('better_hrbust_cache_timetable').cells[0]?.location,diskBase:stored('better_hrbust_cache_timetable_base').cells[0]?.location,exam:data.exams.value[0]?.courseId,diskExam:stored('better_hrbust_cache_exams')?.[0]?.courseId};
          } catch(error) { return {thrown:String(error),diskMeta:stored('better_hrbust_cache_sync_meta')}; }
          finally {window.failCacheKey=''}
        }
      });
      const fail=await page.evaluate(()=>runSync('better_hrbust_cache_scores'));
      console.log(mode,'scores failure',JSON.stringify(fail));
      if(process.env.REPRODUCE_BASELINE==='1'){
        assert.equal(fail.result.success,true);assert.equal(fail.diskScore,'65');
        assert.equal(fail.diskYear,'2026');assert.notEqual(fail.diskMeta.lastSyncAt,1600000000000);
        continue;
      }
      assert.equal(fail.result.success,false);assert.match(fail.result.message,/成绩.*本机.*保存/);
      assert.equal(fail.score,'65');assert.equal(fail.year,'2025');assert.equal(fail.diskScore,'65');assert.equal(fail.diskYear,'2025');
      assert.equal(fail.daily,true);assert.equal(fail.diskMeta.lastSyncAt,1600000000000);
      const failPair=await page.evaluate(()=>runSync('better_hrbust_cache_score_years'));
      assert.equal(failPair.result.success,false);assert.equal(failPair.score,'65');assert.equal(failPair.diskScore,'65');assert.equal(failPair.diskYear,'2025');
      const noop=await page.evaluate(()=>runSync('better_hrbust_cache_scores','noop'));
      assert.equal(noop.result.success,false);assert.equal(noop.score,'65');assert.equal(noop.diskScore,'65');
      await page.evaluate(()=>{window.fixtureRoom='更换教室'});
      const timetable=await page.evaluate(()=>runSync('better_hrbust_cache_timetable_base'));
      assert.equal(timetable.result.success,false);assert.match(timetable.result.message,/课表.*本机.*保存/);
      assert.equal(timetable.combine,'新教室');assert.equal(timetable.base,'新教室');assert.equal(timetable.diskCombine,'新教室');assert.equal(timetable.diskBase,'新教室');
      assert.equal(timetable.diskMeta.lastSyncAt,1600000000000);
      await page.evaluate(()=>{window.fixtureExam='SYNTHETIC-NEW-EXAM'});
      const examFail=await page.evaluate(()=>runSync('better_hrbust_cache_exams'));
      assert.equal(examFail.result.success,false);assert.match(examFail.result.message,/考试.*本机.*保存/);
      assert.equal(examFail.exam,'SYNTHETIC-EXAM');assert.equal(examFail.diskExam,'SYNTHETIC-EXAM');
      assert.equal(examFail.diskMeta.lastSyncAt,1600000000000);
      const recovered=await page.evaluate(()=>runSync(''));
      assert.equal(recovered.result.success,true);assert.equal(recovered.diskExam,'SYNTHETIC-NEW-EXAM');assert.equal(recovered.score,'98');assert.equal(recovered.diskScore,'98');assert.equal(recovered.diskYear,'2026');
      assert(recovered.diskMeta.lastSyncAt>1600000000000);
      assert.equal(recovered.diskCombine,'更换教室');assert.equal(recovered.diskBase,'更换教室');
      const prior=await page.evaluate(()=>proofs());
      assert(prior.journal && prior.overlay && prior.changes===0,'first full sync must establish a real baseline and scope');
      await page.evaluate(()=>{window.fixtureRoom='变更故障测试'});
      const journalFail=await page.evaluate(()=>runSync('better_hrbust_cache_official_changes_v1'));
      assert.equal(journalFail.result.success,false);assert.equal(journalFail.diskCombine,'更换教室');assert.equal(journalFail.diskBase,'更换教室');
      assert.deepEqual(await page.evaluate(()=>proofs()),prior);
      await page.evaluate(()=>{window.fixtureTerm='1'});
      const overlayFail=await page.evaluate(()=>runSync('better_hrbust_cache_timetable_overlay_term'));
      assert.equal(overlayFail.result.success,false);assert.equal(overlayFail.diskCombine,'更换教室');
      assert.deepEqual((await page.evaluate(()=>proofs())).overlay,prior.overlay);
      await page.evaluate(()=>{window.fixtureTerm='2'});
      const visibleRetry=await page.evaluate(()=>runSync(''));
      assert.equal(visibleRetry.result.success,true);
      const confirmed=await page.evaluate(()=>proofs());
      assert.equal(confirmed.changes,1);assert.notDeepEqual(confirmed.journal,prior.journal);
      assert.equal(visibleRetry.diskCombine,'变更故障测试');assert.equal(visibleRetry.diskBase,'变更故障测试');
      assert.deepEqual(await page.evaluate(()=>profileRefresh()),{success:false,name:'测试账户',disk:'测试账户'});
      const metaFail=await page.evaluate(()=>runSync('better_hrbust_cache_sync_meta'));
      assert.equal(metaFail.result.success,false);assert.match(metaFail.result.message,/同步记录.*保存/);assert.equal(metaFail.diskMeta.lastSyncAt,visibleRetry.diskMeta.lastSyncAt);assert.equal(metaFail.syncText,visibleRetry.syncText);
      await page.reload();
      const reload=await page.evaluate(async()=>{const {useAcademicData}=await import('/src/composables/useAcademicData.js'); const s=useAcademicData();return {score:s.scores.value[0].score,syncText:s.lastSyncText.value}});
      assert.equal(reload.score,'98');assert.equal(reload.syncText,visibleRetry.syncText);
      console.log(mode,'score/year rollback, no-op, timetable and exam rollback, journal/scope rollback, profile refresh failure, successful retry, metadata failure and reload PASS');
    } finally{await page.close()}
  }
} finally{if(browser)await browser.close();await server.close()}
