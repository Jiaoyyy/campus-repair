// 新功能验收：派单即默认分配（去掉接单）、预计上门时间、管理员最早可排期。
// 用法：PLAYWRIGHT_MODULE=/Users/hy/projects/campus-repair/tmp/ui-runner/node_modules/playwright \
//       node apitest/verify_auto_assign_expected_visit.cjs
// 在 18087 验收环境新建一张虚构工单并完成审核→派单→设预计上门时间→三方核对。
// 绝不打印密码。
const fs=require('fs'),path=require('path');
const {chromium}=require(process.env.PLAYWRIGHT_MODULE||'playwright');
const root=path.resolve(__dirname,'..');
const creds=Object.fromEntries(fs.readFileSync(path.join(root,'tmp/review-check/accounts.txt'),'utf8').split('\n').map(l=>l.trim().split(/\s+/)).filter(p=>p.length===2&&!p[0].startsWith('http')).map(p=>[p[0],p[1]]));
const base='http://127.0.0.1:18087';
const results=[];const stamp=Date.now();
function record(id,name,ok,detail){results.push({id,case:name,result:ok?'通过':'失败',detail});console.log(`${ok?'PASS':'FAIL'} ${id} ${name} | ${detail}`)}
let browser;
async function session(user){
 const context=await browser.newContext({viewport:{width:1440,height:960}});
 const page=await context.newPage();
 page.on('pageerror',e=>results.push({id:'PAGEERROR',case:'页面错误',result:'失败',detail:String(e.message).slice(0,100)}));
 await page.goto(base,{waitUntil:'domcontentloaded'});
 await page.getByLabel('账号',{exact:true}).fill(user);
 await page.getByLabel('密码',{exact:true}).fill(creds[user]);
 await page.getByRole('button',{name:'登录',exact:true}).click();
 await page.locator('button').filter({hasText:/退出/}).first().waitFor({timeout:20000});
 return page;
}
async function main(){
 browser=await chromium.launch({channel:'chrome',headless:true});
 // ===== 1. 管理员候选列表显示最早可排期 =====
 const a=await session('admin');
 const cand=await a.evaluate(async()=>{
  const t=sessionStorage.getItem('campus-repair-token');
  const g=async u=>(await fetch(u,{headers:{Authorization:'Bearer '+t}})).json();
  const tech=await g('/api/technicians?category=lighting');
  return {items:tech.items||[],keys:tech.items&&tech.items[0]?Object.keys(tech.items[0]):[]};
 });
 record('AA-01','管理员候选列表返回 earliest_available',cand.items.length>0&&cand.keys.includes('earliest_available'),
  `候选${cand.items.length}人，字段=${JSON.stringify(cand.keys)}`);
 // ===== 2. 报修学生新建工单 =====
 const location='自动派单验收 · 图书馆三楼 '+stamp;
 const r=await session('requester');
 await r.getByRole('button',{name:'新建报修'}).last().click();
 await r.locator('select[aria-label="问题类型"]').selectOption({label:'照明'});
 await r.getByLabel('具体位置').fill(location);
 await r.getByLabel('故障描述').fill('靠窗照明灯不亮，请安排检查。');
 await r.getByRole('button',{name:'确认提交报修'}).click();
 await r.waitForFunction(()=>/^#\/orders\/\d+/.test(location.hash),null,{timeout:15000});
 const id=await r.evaluate(()=>Number(location.hash.match(/^#\/orders\/(\d+)/)[1]));
 record('AA-02','报修学生新建工单',id>0,`工单id=${id}`);
 // ===== 3. 管理员审核并派单 =====
 await a.goto(base+'/#/orders/'+id,{waitUntil:'networkidle'});
 // 等待详情实际加载（审核按钮出现）再判断
 await a.getByRole('button',{name:'审核通过',exact:true}).first().waitFor({state:'attached',timeout:15000}).catch(()=>{});
 const hasReview=await a.getByRole('button',{name:'审核通过',exact:true}).count();
 if(hasReview){await a.getByRole('button',{name:'审核通过',exact:true}).click();}
 // 等待审核落库（状态变待派单），再等派单表单加载人选
 await a.waitForFunction(async(id)=>{const t=sessionStorage.getItem('campus-repair-token');const g=await (await fetch('/api/work-orders/'+id,{headers:{Authorization:'Bearer '+t}})).json();return g.order.status==='unassigned';},id,{timeout:15000});
 await a.waitForTimeout(800);
 const sel=a.locator('select[aria-label="维修人员"]');
 await sel.locator('option[value]:not([value=""])').first().waitFor({state:'attached',timeout:15000});
 await a.waitForTimeout(300);
 const idx=await sel.evaluate(sel=>[...sel.options].findIndex(o=>o.textContent.startsWith('维修人员一')));
 await sel.selectOption({index:idx});
 await a.getByRole('button',{name:'派单',exact:true}).click();
 await a.waitForTimeout(1000);
 const afterAssign=await a.evaluate(async(id)=>{const t=sessionStorage.getItem('campus-repair-token');const g=await (await fetch('/api/work-orders/'+id,{headers:{Authorization:'Bearer '+t}})).json();return {status:g.order.status,assignee:g.order.assignee_name};},id);
 record('AA-03','派单后直接进入处理中（无需接单）',afterAssign.status==='in_progress'&&!!afterAssign.assignee,
  `状态=${afterAssign.status} 维修人员=${afterAssign.assignee}`);
 // ===== 4. 维修人员工作台“待处理”出现新单且无“接单”按钮 =====
 const t=await session('tech');
 await t.goto(base+'/#/workbench',{waitUntil:'networkidle'});
 await t.waitForTimeout(1000);
 const bodyText=await t.locator('body').innerText();
 const hasAccept=await t.getByRole('button',{name:'接单',exact:true}).count();
 const pendingTab=await t.locator('button:has-text("待处理")').first().count();
 record('AA-04','维修人员工作台默认“待处理”队列且无“接单”按钮',pendingTab>0&&hasAccept===0&&!bodyText.includes('等待维修人员接单'),
  `待处理入口=${pendingTab>0} 接单按钮=${hasAccept}`);
 // 打开新单（按位置定位卡片，点卡片里的“查看”按钮）
 const card=t.locator('article.technician-task',{hasText:location}).first();
 await card.getByRole('button',{name:/查看/}).click().catch(async()=>{await card.locator('button').last().click()});
 await t.waitForTimeout(1000);
 // ===== 5. 维修人员设置预计上门时间 =====
 const hasTimeInput=await t.locator('input[type="datetime-local"]').count();
 let setInfo='未找到预计上门时间控件';
 if(hasTimeInput){
  const future=new Date(Date.now()+2*3600*1000);
  const pad=n=>String(n).padStart(2,'0');
  const local=future.getFullYear()+'-'+pad(future.getMonth()+1)+'-'+pad(future.getDate())+'T'+pad(future.getHours())+':'+pad(future.getMinutes());
  await t.locator('input[type="datetime-local"]').fill(local);
  await t.getByRole('button',{name:'保存预计上门时间'}).click();
  await t.waitForTimeout(1000);
  const afterSet=await t.evaluate(async(id)=>{const s=sessionStorage.getItem('campus-repair-token');const g=await (await fetch('/api/work-orders/'+id,{headers:{Authorization:'Bearer '+s}})).json();return g.order.expected_visit_at;},id);
  setInfo=`已保存 expected_visit_at=${afterSet}`;
  record('AA-05','维修人员设置预计上门时间',!!afterSet,setInfo);
 } else record('AA-05','维修人员设置预计上门时间',false,setInfo);
 // ===== 6. 报修学生详情看到预计上门时间 =====
 await r.goto(base+'/#/orders/'+id,{waitUntil:'networkidle'});await r.waitForTimeout(800);
 const requesterText=await r.locator('body').innerText();
 record('AA-06','报修学生详情显示预计上门时间',/预计上门时间/.test(requesterText)&&/\d{2}\/\d{2} \d{2}:\d{2}/.test(requesterText),
  `含“预计上门时间”=${/预计上门时间/.test(requesterText)} 含时间=${/\d{2}\/\d{2} \d{2}:\d{2}/.test(requesterText)}`);
 // ===== 7. 管理员详情同步看到预计上门时间 =====
 await a.goto(base+'/#/orders/'+id,{waitUntil:'networkidle'});await a.waitForTimeout(800);
 const adminText=await a.locator('body').innerText();
 record('AA-07','管理员详情同步显示预计上门时间',/预计上门时间/.test(adminText)&&/\d{2}\/\d{2} \d{2}:\d{2}/.test(adminText),
  `含“预计上门时间”=${/预计上门时间/.test(adminText)}`);
 const failed=results.filter(x=>x.result==='失败');
 fs.writeFileSync(path.join(root,'tmp/acceptance-evidence','auto-assign-expected-visit-'+stamp+'.json'),JSON.stringify(results,null,2));
 console.log('\n结果：'+results.length+' 项，失败 '+failed.length+' 项');
 if(failed.length)process.exit(1);
}
main().catch(async err=>{console.error('脚本失败：'+String(err&&err.stack||err).slice(0,800));if(browser)await browser.close();process.exit(1)});
