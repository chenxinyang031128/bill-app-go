// pages/usage.js
import { Usage, Projects, Catalog, Import } from '../db.js';
import { showToast, showModal, closeModal } from '../ui.js';
import { fmtMoney } from '../util.js';

let _projects = [];
let _catalog = [];
let _usage = [];

async function load() {
  [_projects, _catalog] = await Promise.all([
    Projects.list(),
    Catalog.list(''),
  ]);
}

export async function render() {
  try {
    await load();
  } catch (e) {
    document.getElementById('mainContent').innerHTML = `<div class="card"><p style="color:#dc2626">加载失败: ${e.message}</p></div>`;
    return;
  }
  const projOpts = _projects.map(p => `<option value="${p.id}">${p.name}</option>`).join('');
  const now = new Date();
  const yearOpts = Array.from({ length: 3 }, (_, i) => {
    const y = now.getFullYear() - 1 + i;
    return `<option value="${y}" ${y === now.getFullYear() ? 'selected' : ''}>${y}</option>`;
  }).join('');
  const monthOpts = Array.from({ length: 12 }, (_, i) =>
    `<option value="${i + 1}" ${i + 1 === now.getMonth() + 1 ? 'selected' : ''}>${i + 1}月</option>`).join('');
  document.getElementById('mainContent').innerHTML = `
  <div class="fade-in">
    <div class="card">
      <div class="flex items-center justify-between mb-5">
        <h2 style="font-size:16px;font-weight:700;color:#1e3a5f">资源用量录入</h2>
        <div class="flex items-center gap-3">
          <select id="usageProj" style="min-width:160px" onchange="renderUsageTable()">${projOpts}</select>
          <select id="usageYear" style="min-width:80px" onchange="renderUsageTable()">${yearOpts}</select>
          <select id="usageMonth" style="min-width:80px" onchange="renderUsageTable()">${monthOpts}</select>
          <label class="btn-outline" style="cursor:pointer;display:flex;align-items:center;gap:6px">📥 导入Excel<input type="file" accept=".xlsx,.xls" style="display:none" onchange="importUsage(event)"></label>
          <button class="btn-primary" onclick="showUsageModal()">+ 录入用量</button>
        </div>
      </div>
      <div id="usageTableArea"></div>
    </div>
  </div>`;
  window.renderUsageTable();
}

window.renderUsageTable = async function() {
  const projId = document.getElementById('usageProj')?.value;
  const year = parseInt(document.getElementById('usageYear')?.value) || new Date().getFullYear();
  const month = parseInt(document.getElementById('usageMonth')?.value) || 1;
  const area = document.getElementById('usageTableArea');
  if (!area) return;
  if (!projId) { area.innerHTML = '<div class="empty-state"><p>请先选择项目</p></div>'; return; }
  const proj = _projects.find(p => p.id === projId);
  if (!proj) { area.innerHTML = '<div class="empty-state"><p>项目不存在</p></div>'; return; }

  try {
    _usage = await Usage.list(projId, year, month);
  } catch (e) {
    area.innerHTML = `<div class="empty-state"><p style="color:#dc2626">加载失败: ${e.message}</p></div>`;
    return;
  }

  const subMap = {};
  proj.subProjects.forEach(sp => {
    subMap[sp.id] = { sp, services: {} };
    _usage.filter(u => u.subProjectId === sp.id).forEach(u => {
      const svc = _catalog.find(c => c.id === u.serviceId);
      if (svc) subMap[sp.id].services[u.serviceId] = { ...svc, qty: u.quantity, amount: u.quantity * svc.price, usageId: u.id };
    });
  });

  let grandTotal = 0;
  let html = '<div class="scroll-x">';
  proj.subProjects.forEach(sp => {
    const info = subMap[sp.id];
    const svcArr = Object.values(info.services);
    const total = svcArr.reduce((s, x) => s + x.amount, 0);
    grandTotal += total;
    html += `
    <div style="border:1px solid #e5e7eb;border-radius:10px;margin-bottom:14px;overflow:hidden">
      <div style="background:#f8fafc;padding:12px 16px;display:flex;align-items:center;justify-content:space-between;border-bottom:1px solid #e5e7eb">
        <div>
          <span style="font-weight:600;color:#1e3a5f;font-size:13px">${sp.name}</span>
          <span class="tag tag-green" style="margin-left:8px">${sp.dept}</span>
        </div>
        <span style="font-weight:700;color:#2d6aa0;font-size:14px">¥${fmtMoney(total)}</span>
      </div>
      ${svcArr.length > 0 ? `<table>
        <thead><tr>
          <th style="width:15%;background:#f1f5f9;color:#475569;font-size:12px">服务内容</th>
          <th style="width:10%;background:#f1f5f9;color:#475569;font-size:12px">单位</th>
          <th style="width:10%;background:#f1f5f9;color:#475569;font-size:12px">单价</th>
          <th style="width:10%;background:#f1f5f9;color:#475569;font-size:12px">数量</th>
          <th style="width:15%;background:#f1f5f9;color:#475569;font-size:12px;text-align:right">金额(元)</th>
          <th style="width:10%;background:#f1f5f9;color:#475569;font-size:12px;text-align:right">操作</th>
        </tr></thead>
        <tbody>
        ${svcArr.map(s => `<tr>
          <td>${s.content}</td><td>${s.unit}</td><td>${s.price}</td>
          <td style="font-weight:600">${s.qty}</td>
          <td style="text-align:right;font-weight:600;color:#1e3a5f">${fmtMoney(s.amount)}</td>
          <td style="text-align:right"><button class="btn-danger" style="font-size:11px;padding:2px 8px" onclick="deleteUsage('${s.usageId}')">删除</button></td>
        </tr>`).join('')}
        </tbody>
      </table>` : '<div style="padding:16px;color:#9ca3af;font-size:13px;text-align:center">暂无用量数据</div>'}
    </div>`;
  });
  html += '</div>';
  html = `<div class="grid grid-cols-3 gap-4 mb-4">
    <div class="card" style="padding:16px"><div class="stat-num">¥${fmtMoney(grandTotal)}</div><div class="stat-label">本月费用合计</div></div>
    <div class="card" style="padding:16px"><div class="stat-num">${_usage.length}</div><div class="stat-label">用量记录数</div></div>
    <div class="card" style="padding:16px"><div class="stat-num">${proj.subProjects.filter(sp => Object.keys(subMap[sp.id].services).length > 0).length}</div><div class="stat-label">有用量子项目</div></div>
  </div>` + html;
  area.innerHTML = html;
};

window.showUsageModal = function() {
  const projId = document.getElementById('usageProj').value;
  const proj = _projects.find(p => p.id === projId);
  if (!proj || !proj.subProjects.length) return alert('请先为该项目添加子项目');
  const month = parseInt(document.getElementById('usageMonth').value) || 1;
  const year = parseInt(document.getElementById('usageYear').value) || new Date().getFullYear();
  const spOpts = proj.subProjects.map(s => `<option value="${s.id}">${s.name} (${s.dept})</option>`).join('');
  const svcOpts = _catalog.filter(c => !c.projectId || c.projectId === projId)
    .map(c => `<option value="${c.id}">${c.content} (¥${c.price}/${c.unit})</option>`).join('');
  showModal(`
    <h3 style="font-size:16px;font-weight:700;color:#1e3a5f;margin-bottom:20px">录入资源用量 — ${year}年${month}月</h3>
    <div style="margin-bottom:14px">
      <label style="font-size:13px;font-weight:500;color:#374151;display:block;margin-bottom:6px">业务系统(子项目)</label>
      <select id="uSp" style="width:100%">${spOpts}</select>
    </div>
    <div style="margin-bottom:14px">
      <label style="font-size:13px;font-weight:500;color:#374151;display:block;margin-bottom:6px">服务项</label>
      <select id="uSvc" style="width:100%">${svcOpts}</select>
    </div>
    <div style="margin-bottom:14px">
      <label style="font-size:13px;font-weight:500;color:#374151;display:block;margin-bottom:6px">数量</label>
      <input id="uQty" type="number" min="0" value="1" style="width:100%">
    </div>
    <div class="flex justify-end gap-3 mt-6">
      <button class="btn-outline" onclick="closeModal()">取消</button>
      <button class="btn-primary" onclick="saveUsage()">保存</button>
    </div>
  `);
};

window.saveUsage = async function() {
  const projectId = document.getElementById('usageProj').value;
  const subProjectId = document.getElementById('uSp').value;
  const serviceId = document.getElementById('uSvc').value;
  const quantity = parseInt(document.getElementById('uQty').value) || 0;
  const year = parseInt(document.getElementById('usageYear').value) || new Date().getFullYear();
  const month = parseInt(document.getElementById('usageMonth').value) || 1;
  if (quantity <= 0) return alert('数量必须大于0');
  try {
    await Usage.upsert({ projectId: Number(projectId), subProjectId: Number(subProjectId), serviceId: Number(serviceId), year, month, quantity });
    closeModal();
    await window.renderUsageTable();
    showToast('用量已保存');
  } catch (e) {
    showToast('保存失败: ' + e.message, 'error');
  }
};

window.deleteUsage = async function(id) {
  if (!confirm('确认删除该用量记录？')) return;
  try {
    await Usage.remove(id);
    await window.renderUsageTable();
    showToast('用量已删除', 'warning');
  } catch (e) {
    showToast('删除失败: ' + e.message, 'error');
  }
};

window.importUsage = async function(e) {
  const file = e.target.files[0];
  if (!file) return;
  const projectId = document.getElementById('usageProj').value;
  const year = parseInt(document.getElementById('usageYear').value) || new Date().getFullYear();
  const month = parseInt(document.getElementById('usageMonth').value) || 1;
  try {
    const r = await Import.usage(file, projectId, year, month);
    showToast(`成功导入 ${r.imported} 条用量${r.skipped ? ', 跳过 ' + r.skipped : ''}`);
    await window.renderUsageTable();
  } catch (err) {
    showToast('导入失败: ' + err.message, 'error');
  }
  e.target.value = '';
};

window.closeModal = closeModal;
