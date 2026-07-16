// govcloud-import.js — 一键导入 modal（全局可调用，不依赖 dashboard 页面加载）
import { Projects, Import } from './db.js';
import { showToast, showModal, closeModal } from './ui.js';

window.importGovcloudExcel = function() {
  Projects.list().then(projects => {
    const projOpts = projects.map(p => `<option value="${p.id}">${p.name}</option>`).join('');
    showModal(`
      <h3 style="font-size:16px;font-weight:700;color:#1e3a5f;margin-bottom:20px">一键导入云资源数据</h3>
      <div style="margin-bottom:14px">
        <label style="font-size:13px;font-weight:500;color:#374151;display:block;margin-bottom:6px">0. 导入到项目</label>
        <select id="gcTargetProj" style="width:100%" onchange="document.getElementById('gcNewProjName').style.display=this.value==='_new'?'block':'none'">
          <option value="">请选择项目</option>
          ${projOpts}
          <option value="_new">+ 新建项目</option>
        </select>
        <input id="gcNewProjName" type="text" placeholder="输入新项目名称" style="display:none;width:100%;margin-top:6px">
      </div>
      <div class="grid grid-cols-2 gap-4" style="margin-bottom:14px">
        <div>
          <label style="font-size:13px;font-weight:500;color:#374151;display:block;margin-bottom:6px">账单年份</label>
          <input id="gcYear" type="number" value="${new Date().getFullYear()}" style="width:100%">
        </div>
        <div>
          <label style="font-size:13px;font-weight:500;color:#374151;display:block;margin-bottom:6px">账单月份</label>
          <input id="gcMonth" type="number" min="1" max="12" value="${new Date().getMonth() + 1}" style="width:100%">
        </div>
      </div>
      <div style="margin-bottom:14px">
        <label style="font-size:13px;font-weight:500;color:#374151;display:block;margin-bottom:6px">1. 价格表 (.xls/.xlsx/.pdf)</label>
        <input id="gcPrice" type="file" accept=".xls,.xlsx,.pdf" style="width:100%">
      </div>
      <div style="margin-bottom:14px">
        <label style="font-size:13px;font-weight:500;color:#374151;display:block;margin-bottom:6px">2. 资源表 (.xlsx/.pdf)</label>
        <input id="gcResource" type="file" accept=".xlsx,.pdf" style="width:100%">
      </div>
      <div style="margin-bottom:14px">
        <label style="font-size:13px;font-weight:500;color:#374151;display:block;margin-bottom:6px">3. 手工录入表（可选）</label>
        <input id="gcManual" type="file" accept=".xlsx,.pdf" style="width:100%">
      </div>
      <div style="margin-bottom:14px">
        <label style="font-size:13px;font-weight:500;color:#374151;display:block;margin-bottom:6px">4. 账单映射配置（可选，仅政务云需要）</label>
        <input id="gcMapping" type="file" accept=".json" style="width:100%">
      </div>
      <p id="gcStatus" style="font-size:12px;color:#9ca3af;margin-bottom:14px"></p>
      <div class="flex justify-end gap-3 mt-6">
        <button class="btn-outline" onclick="closeModal()">取消</button>
        <button class="btn-primary" id="gcImportBtn" onclick="doGovcloudExcelImport()">开始导入</button>
      </div>
    `);
  }).catch(e => showToast('加载项目失败: ' + e.message, 'error'));
};

window.doGovcloudExcelImport = async function() {
  const targetProj = document.getElementById('gcTargetProj').value;
  const newProjName = document.getElementById('gcNewProjName').value.trim();
  const year = parseInt(document.getElementById('gcYear').value);
  const month = parseInt(document.getElementById('gcMonth').value);
  if (!targetProj) return alert('请选择目标项目');
  if (targetProj === '_new' && !newProjName) return alert('请输入新项目名称');
  if (!year || !month) return alert('请填写年月');
  const priceFile = document.getElementById('gcPrice').files[0];
  const resourceFile = document.getElementById('gcResource').files[0];
  if (!priceFile || !resourceFile) return alert('请选择价格表和资源表');
  const manualFile = document.getElementById('gcManual').files[0] || null;
  const mappingFile = document.getElementById('gcMapping').files[0] || null;
  const status = document.getElementById('gcStatus');
  const btn = document.getElementById('gcImportBtn');
  btn.disabled = true;
  status.textContent = '正在上传并解析...';
  try {
    const fd = new FormData();
    fd.append('priceFile', priceFile);
    fd.append('resourceFile', resourceFile);
    if (targetProj === '_new') fd.append('new_project_name', newProjName);
    else fd.append('project_id', targetProj);
    fd.append('year', String(year));
    fd.append('month', String(month));
    if (manualFile) fd.append('manualFile', manualFile);
    if (mappingFile) fd.append('mappingFile', mappingFile);
    const r = await Import.govcloud(fd);
    closeModal();
    showToast(`导入成功：${r.subProjects || 0} 个子项目，${r.usageCount || 0} 条用量，${(r.autoBills || []).length} 个账单已生成`);
    window.goPage('dashboard');
  } catch (err) {
    status.textContent = '导入失败：' + err.message;
    btn.disabled = false;
  }
};
