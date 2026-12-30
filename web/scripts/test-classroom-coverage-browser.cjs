const assert = require('node:assert/strict');
const fs = require('node:fs/promises');
const path = require('node:path');
const {test} = require('node:test');
const {chromium} = require(process.env.PLAYWRIGHT_MODULE_PATH || 'playwright');
const dist = path.resolve(process.env.BTH_ROOM_DIST || path.join(__dirname,'../dist'));
const site='https://coverage.fixture.test';
const mime={'.html':'text/html','.js':'application/javascript','.css':'text/css','.svg':'image/svg+xml'};
const select=(name,value,label=value)=>`<select name="${name}"><option value="${value}">${label}</option></select>`;
const options=select('aid','A','西区')+select('buildingid','B','示例楼')+select('whichweek','18','18')+
 '<select name="week">'+['周一','周二','周三','周四','周五','周六','周日'].map((label,i)=>`<option value="${i+1}">${label}</option>`).join('')+'</select>';
function room(id,sections=12,occupied=0){
 const header=Array.from({length:12},(_,i)=>`<td>第${i+1}节</td>`).join('');
 const body=Array.from({length:sections},(_,i)=>i<occupied?'<td><font color="#FF0000">●</font></td>':'<td>&nbsp;</td>').join('');
 return `<tr id="tr${id}"><td>${id}</td><td>40</td><td>40</td><td>20</td><td>排椅</td><td>普通教室</td><td><table><tr>${header}</tr><tr>${body}</tr></table></td></tr>`;
}
function response(day,wrongBuilding=false){
 const label=['周一','周二','周三','周四','周五','周六','周日'][day-1];
 const rows=wrongBuilding?[room('其他楼教室')]:[room('完整教室'),room('已满教室',12,12)];
 if(day===1)rows.push(room('部分教室',12,2),room('缺格教室',8));
 if(day===2)rows.push(room('缺格教室'));
 if(day===3)rows.push(room('部分教室',12,12));
 return `<table id="title"><tr><td><div>2026秋${wrongBuilding?'其他楼':'示例楼'} 第18周 ${label}(11-${String(2+day).padStart(2,'0')}) 教室占用维护</div></td></tr></table><table class="infolist_tab"><tr><th>名称</th></tr>${rows.join('')}</table>`;
}
test('real classroom entry marks truncated and absent room-day data unknown rather than free',async()=>{
 const browser=await chromium.launch({executablePath:process.env.CHROMIUM_PATH||undefined});
 try{
  for(const [width,theme] of [[390,'light'],[390,'dark'],[1280,'light'],[1280,'dark']]){
   let wrongBuilding=false;
   const ctx=await browser.newContext({viewport:{width,height:900},colorScheme:theme,reducedMotion:'reduce',serviceWorkers:'block'});
   await ctx.addInitScript(()=>{localStorage.setItem('better_hrbust_has_session','true');localStorage.setItem('better_hrbust_cache_sync_meta',JSON.stringify({lastSyncDate:new Date().toLocaleDateString('en-CA')}));});
   await ctx.route('**/*',async route=>{
    const url=new URL(route.request().url());if(url.origin!==site)return route.abort(); const send=body=>route.fulfill({contentType:'text/html; charset=utf-8',body});
    if(url.pathname.endsWith('currcourse.jsdo'))return send('<script>var studentid="101";var year="2026";</script><select name="term"><option selected value="1">1</option></select>');
    if(url.pathname.endsWith('showPersonalInfo.do'))return send('<table class="form"></table>');
    if(url.pathname.endsWith('roomschedulequery.jsdo'))return send(options);
    if(url.pathname.endsWith('roomschedule_week.jsdo'))return send(response(Number(new URLSearchParams(route.request().postData()).get('week')),wrongBuilding));
    const relative=url.pathname==='/classroom'?'index.html':url.pathname.slice(1);
    try{return await route.fulfill({body:await fs.readFile(path.join(dist,relative)),contentType:mime[path.extname(relative)]||'application/octet-stream'});}catch{return route.fulfill({status:404,body:'Fixture'});}
   });
   const page=await ctx.newPage();page.setDefaultTimeout(4000);await page.goto(site+'/classroom');
   async function day(name){await page.getByRole('button',{name:'星期',exact:true}).click();await page.getByRole('option',{name,exact:true}).click();}
   await day('周一');const short=page.getByRole('listitem').filter({hasText:'缺格教室'});await short.waitFor();
   await short.getByText('占用未查',{exact:true}).waitFor();
   assert.equal(await page.getByLabel('缺格教室 第1节 未查').count()>0,true);
   await page.getByRole('button',{name:'加载整周空闲'}).click();await page.getByRole('button',{name:'整周已加载'}).waitFor();
   await page.getByText(/整周无课 1 间/).waitFor();
   const partial=page.getByRole('listitem').filter({hasText:'部分教室'});assert.equal(await partial.getByText(/周二/).count(),0);
   await day('周二');assert.ok(await page.getByLabel('部分教室 第1节 未查').count()>0);
   assert.equal(await page.getByLabel('完整教室 第1节 空闲').count()>0,true);
   assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),true);
   wrongBuilding=true;
   await page.getByRole('button',{name:'查询',exact:true}).click();
   await page.getByText(/教务返回.*教学楼/).waitFor();
   assert.equal(await page.getByRole('listitem').filter({hasText:'其他楼教室'}).count(),0);
   await ctx.close();
  }
 }finally{await browser.close();}
});
