package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
)

var indexHTML = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>项目展示与互评</title>
<style>
*{margin:0;padding:0;box-sizing:border-box}
body{font-family:-apple-system,BlinkMacSystemFont,"Segoe UI","PingFang SC","Hiragino Sans GB","Microsoft YaHei",sans-serif;background:#f0f2f5;color:#333;min-height:100vh}
.header{background:linear-gradient(135deg,#667eea 0%,#764ba2 100%);color:#fff;padding:24px 0;text-align:center;box-shadow:0 2px 8px rgba(0,0,0,.15)}
.header h1{font-size:28px;font-weight:700;margin-bottom:4px}
.header p{font-size:14px;opacity:.85}
.container{max-width:960px;margin:0 auto;padding:20px 16px}
.tabs{display:flex;gap:8px;margin-bottom:20px;flex-wrap:wrap}
.tab-btn{padding:10px 20px;border:none;border-radius:8px;background:#fff;color:#555;cursor:pointer;font-size:14px;font-weight:500;box-shadow:0 1px 3px rgba(0,0,0,.1);transition:all .2s}
.tab-btn:hover{background:#f5f5f5}
.tab-btn.active{background:linear-gradient(135deg,#667eea,#764ba2);color:#fff}
.card{background:#fff;border-radius:12px;padding:24px;margin-bottom:16px;box-shadow:0 1px 4px rgba(0,0,0,.08)}
.card h2{font-size:18px;margin-bottom:16px;color:#444;border-left:4px solid #667eea;padding-left:12px}
.form-group{margin-bottom:14px}
.form-group label{display:block;font-size:13px;color:#666;margin-bottom:4px;font-weight:500}
.form-group input,.form-group select,.form-group textarea{width:100%;padding:8px 12px;border:1px solid #ddd;border-radius:6px;font-size:14px;transition:border-color .2s}
.form-group input:focus,.form-group select:focus,.form-group textarea:focus{outline:none;border-color:#667eea}
.form-group textarea{resize:vertical;min-height:60px}
.btn{padding:10px 24px;border:none;border-radius:8px;cursor:pointer;font-size:14px;font-weight:500;transition:all .2s}
.btn-primary{background:linear-gradient(135deg,#667eea,#764ba2);color:#fff}
.btn-primary:hover{opacity:.9;transform:translateY(-1px)}
.btn-sm{padding:6px 14px;font-size:12px}
table{width:100%;border-collapse:collapse;font-size:14px}
th{background:#f7f8fc;text-align:left;padding:10px 12px;font-weight:600;color:#555;border-bottom:2px solid #eee}
td{padding:10px 12px;border-bottom:1px solid #f0f0f0}
tr:hover td{background:#fafbff}
.score{display:inline-block;background:#f0f2ff;color:#667eea;padding:2px 8px;border-radius:10px;font-size:12px;font-weight:600;margin-right:4px}
.score-top{background:#fff3e0;color:#ff9800;font-size:13px;padding:3px 10px}
.rank{display:inline-flex;align-items:center;justify-content:center;width:26px;height:26px;border-radius:50%;font-weight:700;font-size:13px;color:#fff}
.rank-1{background:#ffd700}
.rank-2{background:#c0c0c0}
.rank-3{background:#cd7f32}
.rank-n{background:#aaa}
.toast{position:fixed;top:20px;right:20px;padding:14px 24px;border-radius:8px;color:#fff;font-size:14px;z-index:9999;animation:slideIn .3s;box-shadow:0 4px 12px rgba(0,0,0,.15)}
.toast-ok{background:#52c41a}
.toast-err{background:#ff4d4f}
@keyframes slideIn{from{transform:translateX(100%);opacity:0}to{transform:translateX(0);opacity:1}}
.stat-bar{display:flex;align-items:center;gap:10px;margin-bottom:10px}
.stat-label{width:50px;font-weight:600;font-size:14px;color:#555}
.stat-fill{flex:1;height:24px;background:#f0f0f0;border-radius:12px;overflow:hidden;position:relative}
.stat-fill-inner{height:100%;background:linear-gradient(90deg,#667eea,#764ba2);border-radius:12px;transition:width .4s;display:flex;align-items:center;justify-content:flex-end;padding-right:8px;color:#fff;font-size:12px;font-weight:600;min-width:30px}
.empty{text-align:center;color:#aaa;padding:40px 0;font-size:14px}
.panel{display:none}
.panel.active{display:block}
select.exhibition-select{margin-bottom:16px;padding:8px 12px;border:1px solid #ddd;border-radius:6px;font-size:14px;min-width:200px}
</style>
</head>
<body>
<div class="header">
  <h1>🎯 项目展示与互评</h1>
  <p>中学生编程兴趣班 — 项目管理 & 互评系统</p>
</div>
<div class="container">
  <div class="tabs">
    <button class="tab-btn active" onclick="switchTab('students')">学生档案</button>
    <button class="tab-btn" onclick="switchTab('exhibitions')">展览管理</button>
    <button class="tab-btn" onclick="switchTab('projects')">项目提交</button>
    <button class="tab-btn" onclick="switchTab('reviews')">互评打分</button>
    <button class="tab-btn" onclick="switchTab('stats')">数据统计</button>
  </div>

  <div id="panel-students" class="panel active">
    <div class="card">
      <h2>添加学生</h2>
      <div class="form-group"><label>昵称</label><input id="s-nick" placeholder="输入昵称"></div>
      <div class="form-group"><label>年级</label><select id="s-grade"><option value="初一">初一</option><option value="初二">初二</option><option value="初三">初三</option></select></div>
      <div class="form-group"><label>班级</label><input id="s-class" placeholder="如 1班"></div>
      <button class="btn btn-primary" onclick="addStudent()">添加学生</button>
    </div>
    <div class="card">
      <h2>学生列表</h2>
      <table><thead><tr><th>ID</th><th>昵称</th><th>年级</th><th>班级</th></tr></thead><tbody id="student-list"></tbody></table>
    </div>
  </div>

  <div id="panel-exhibitions" class="panel">
    <div class="card">
      <h2>创建展览</h2>
      <div class="form-group"><label>展览名称</label><input id="ex-name" placeholder="如 第一期编程展"></div>
      <button class="btn btn-primary" onclick="addExhibition()">创建展览</button>
    </div>
    <div class="card">
      <h2>展览列表</h2>
      <table><thead><tr><th>ID</th><th>名称</th><th>创建时间</th></tr></thead><tbody id="exhibition-list"></tbody></table>
    </div>
  </div>

  <div id="panel-projects" class="panel">
    <div class="card">
      <h2>提交项目</h2>
      <div class="form-group"><label>选择学生</label><select id="p-student"></select></div>
      <div class="form-group"><label>选择展览</label><select id="p-exhibition"></select></div>
      <div class="form-group"><label>项目名称</label><input id="p-name" placeholder="项目名称"></div>
      <div class="form-group"><label>项目描述</label><textarea id="p-desc" placeholder="简要描述你的项目"></textarea></div>
      <div class="form-group"><label>GitHub 链接</label><input id="p-github" placeholder="https://github.com/..."></div>
      <button class="btn btn-primary" onclick="addProject()">提交项目</button>
    </div>
    <div class="card">
      <h2>项目列表</h2>
      <select class="exhibition-select" id="p-filter-ex" onchange="loadProjects()"><option value="">当前展览</option></select>
      <table><thead><tr><th>项目</th><th>学生</th><th>年级</th><th>创意</th><th>技术</th><th>完成度</th><th>综合</th><th>评价数</th></tr></thead><tbody id="project-list"></tbody></table>
    </div>
  </div>

  <div id="panel-reviews" class="panel">
    <div class="card">
      <h2>给项目打分</h2>
      <div class="form-group"><label>你是谁（选择评分手）</label><select id="r-reviewer"></select></div>
      <div class="form-group"><label>选择项目</label><select id="r-project"></select></div>
      <div class="form-group"><label>创意 (1-5)</label><input type="number" id="r-creativity" min="1" max="5" value="3"></div>
      <div class="form-group"><label>技术 (1-5)</label><input type="number" id="r-technical" min="1" max="5" value="3"></div>
      <div class="form-group"><label>完成度 (1-5)</label><input type="number" id="r-completeness" min="1" max="5" value="3"></div>
      <button class="btn btn-primary" onclick="addReview()">提交评分</button>
    </div>
  </div>

  <div id="panel-stats" class="panel">
    <div class="card">
      <h2>各年级项目数量</h2>
      <select class="exhibition-select" id="stat-ex" onchange="loadStats()"><option value="">当前展览</option></select>
      <div id="grade-stats"></div>
    </div>
    <div class="card">
      <h2>得分 Top 5</h2>
      <select class="exhibition-select" id="top5-ex" onchange="loadTop5()"><option value="">当前展览</option></select>
      <table><thead><tr><th>排名</th><th>项目</th><th>学生</th><th>年级</th><th>创意</th><th>技术</th><th>完成度</th><th>综合得分</th></tr></thead><tbody id="top5-list"></tbody></table>
    </div>
  </div>
</div>
<script>
var api='/api';
function toast(msg,ok){var d=document.createElement('div');d.className='toast '+(ok?'toast-ok':'toast-err');d.textContent=msg;document.body.appendChild(d);setTimeout(function(){d.remove()},2500)}
function get(id){return document.getElementById(id)}
function opt(sel,v,t){var o=document.createElement('option');o.value=v;o.textContent=t;sel.appendChild(o)}

function switchTab(name){
  document.querySelectorAll('.tab-btn').forEach(function(b){b.classList.remove('active')});
  document.querySelectorAll('.panel').forEach(function(p){p.classList.remove('active')});
  event.target.classList.add('active');
  get('panel-'+name).classList.add('active');
  if(name==='students')loadStudents();
  if(name==='exhibitions')loadExhibitions();
  if(name==='projects'){loadSelects();loadProjects()}
  if(name==='reviews'){loadReviewSelects()}
  if(name==='stats'){loadStatSelects();loadStats();loadTop5()}
}

async function apiPost(url,data){
  var r=await fetch(api+url,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(data)});
  var j=await r.json();
  if(!r.ok){toast(j.error||'操作失败',false);return null}
  return j;
}
async function apiGet(url){
  var r=await fetch(api+url);
  return await r.json();
}

async function addStudent(){
  var nick=get('s-nick').value.trim(),grade=get('s-grade').value,cls=get('s-class').value.trim();
  if(!nick||!cls){toast('请填写昵称和班级',false);return}
  var s=await apiPost('/students',{nickname:nick,grade:grade,class:cls});
  if(s){toast('学生添加成功',true);get('s-nick').value='';get('s-class').value='';loadStudents()}
}
async function loadStudents(){
  var list=await apiGet('/students');
  var tb=get('student-list');tb.innerHTML='';
  if(!list.length){tb.innerHTML='<tr><td colspan="4" class="empty">暂无学生</td></tr>';return}
  list.forEach(function(s){tb.innerHTML+='<tr><td>'+s.id+'</td><td>'+s.nickname+'</td><td>'+s.grade+'</td><td>'+s.class+'</td></tr>'});
}

async function addExhibition(){
  var name=get('ex-name').value.trim();
  if(!name){toast('请填写展览名称',false);return}
  var e=await apiPost('/exhibitions',{name:name});
  if(e){toast('展览创建成功',true);get('ex-name').value='';loadExhibitions()}
}
async function loadExhibitions(){
  var list=await apiGet('/exhibitions');
  var tb=get('exhibition-list');tb.innerHTML='';
  if(!list.length){tb.innerHTML='<tr><td colspan="3" class="empty">暂无展览</td></tr>';return}
  list.forEach(function(e){tb.innerHTML+='<tr><td>'+e.id+'</td><td>'+e.name+'</td><td>'+e.created_at+'</td></tr>'});
}

async function loadSelects(){
  var students=await apiGet('/students');
  var exhibitions=await apiGet('/exhibitions');
  var ss=get('p-student');ss.innerHTML='<option value="">选择学生</option>';
  students.forEach(function(s){opt(ss,s.id,s.nickname+' ('+s.grade+s.class+')')});
  var es=get('p-exhibition');es.innerHTML='<option value="">选择展览</option>';
  var fes=get('p-filter-ex');fes.innerHTML='<option value="">当前展览</option>';
  exhibitions.forEach(function(e){opt(es,e.id,e.name);opt(fes,e.id,e.name)});
}
async function addProject(){
  var sid=get('p-student').value,eid=get('p-exhibition').value,name=get('p-name').value.trim(),desc=get('p-desc').value.trim(),gh=get('p-github').value.trim();
  if(!sid||!eid||!name){toast('请填写必填项',false);return}
  var p=await apiPost('/projects',{student_id:Number(sid),exhibition_id:Number(eid),name:name,description:desc,github_link:gh});
  if(p){toast('项目提交成功',true);get('p-name').value='';get('p-desc').value='';get('p-github').value='';loadProjects()}
}
async function loadProjects(){
  var exid=get('p-filter-ex').value;
  var url='/projects';if(exid)url+='?exhibition_id='+exid;
  var list=await apiGet(url);
  var tb=get('project-list');tb.innerHTML='';
  if(!list.length){tb.innerHTML='<tr><td colspan="8" class="empty">暂无项目</td></tr>';return}
  list.forEach(function(p){
    tb.innerHTML+='<tr><td><b>'+p.name+'</b><br><small style="color:#999">'+p.description+'</small>'+(p.github_link?'<br><a href="'+p.github_link+'" target="_blank" style="font-size:12px">GitHub</a>':'')+'</td><td>'+p.student_name+'</td><td>'+p.student_grade+'</td><td><span class="score">'+p.avg_creativity.toFixed(1)+'</span></td><td><span class="score">'+p.avg_technical.toFixed(1)+'</span></td><td><span class="score">'+p.avg_completeness.toFixed(1)+'</span></td><td><span class="score score-top">'+p.avg_score.toFixed(2)+'</span></td><td>'+p.review_count+'</td></tr>';
  });
}

async function loadReviewSelects(){
  var students=await apiGet('/students');
  var rs=get('r-reviewer');rs.innerHTML='<option value="">选择评分手</option>';
  students.forEach(function(s){opt(rs,s.id,s.nickname+' ('+s.grade+s.class+')')});
  var projects=await apiGet('/projects');
  var ps=get('r-project');ps.innerHTML='<option value="">选择项目</option>';
  projects.forEach(function(p){opt(ps,p.id,p.name+' — '+p.student_name)});
}
async function addReview(){
  var rid=get('r-reviewer').value,pid=get('r-project').value;
  var c=Number(get('r-creativity').value),t=Number(get('r-technical').value),co=Number(get('r-completeness').value);
  if(!rid||!pid){toast('请选择评分手和项目',false);return}
  if(c<1||c>5||t<1||t>5||co<1||co>5){toast('评分必须在1-5之间',false);return}
  var rv=await apiPost('/reviews',{reviewer_id:Number(rid),project_id:Number(pid),creativity:c,technical:t,completeness:co});
  if(rv){toast('评分提交成功',true)}
}

async function loadStatSelects(){
  var exhibitions=await apiGet('/exhibitions');
  var es=get('stat-ex');es.innerHTML='<option value="">当前展览</option>';
  var ts=get('top5-ex');ts.innerHTML='<option value="">当前展览</option>';
  exhibitions.forEach(function(e){opt(es,e.id,e.name);opt(ts,e.id,e.name)});
}
async function loadStats(){
  var exid=get('stat-ex').value;
  var url='/stats/grade';if(exid)url+='?exhibition_id='+exid;
  var list=await apiGet(url);
  var div=get('grade-stats');div.innerHTML='';
  if(!list.length){div.innerHTML='<div class="empty">暂无数据</div>';return}
  var mx=0;list.forEach(function(g){if(g.count>mx)mx=g.count});
  list.forEach(function(g){
    var pct=mx>0?Math.round(g.count/mx*100):0;
    div.innerHTML+='<div class="stat-bar"><span class="stat-label">'+g.grade+'</span><div class="stat-fill"><div class="stat-fill-inner" style="width:'+pct+'%">'+g.count+'</div></div></div>';
  });
}
async function loadTop5(){
  var exid=get('top5-ex').value;
  var url='/stats/top5';if(exid)url+='?exhibition_id='+exid;
  var list=await apiGet(url);
  var tb=get('top5-list');tb.innerHTML='';
  if(!list.length){tb.innerHTML='<tr><td colspan="8" class="empty">暂无数据</td></tr>';return}
  list.forEach(function(p,i){
    var rc=i<3?'rank-'+(i+1):'rank-n';
    tb.innerHTML+='<tr><td><span class="rank '+rc+'">'+(i+1)+'</span></td><td><b>'+p.name+'</b></td><td>'+p.student_name+'</td><td>'+p.student_grade+'</td><td><span class="score">'+p.avg_creativity.toFixed(1)+'</span></td><td><span class="score">'+p.avg_technical.toFixed(1)+'</span></td><td><span class="score">'+p.avg_completeness.toFixed(1)+'</span></td><td><span class="score score-top">'+p.avg_score.toFixed(2)+'</span></td></tr>';
  });
}

loadStudents();
</script>
</body>
</html>
`

func main() {
	port := flag.Int("port", 4729, "服务端口")
	flag.Parse()

	if err := InitDB("showcase.db"); err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}

	mux := http.NewServeMux()
	RegisterRoutes(mux)

	addr := fmt.Sprintf(":%d", *port)
	log.Printf("🚀 服务启动于 http://localhost%s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
