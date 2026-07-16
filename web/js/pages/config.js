// pages/config.js
import { Configs, Projects } from '../db.js';
import { showToast, showModal, closeModal } from '../ui.js';

let _configs = [];
let _projects = [];

async function load() {
  [_configs, _projects] = await Promise.all([
    Configs.list(),
    Projects.list(),
  ]);
}

export async function render() {
  try {
    await load();
  } catch (e) {
    document.getElementById('mainContent').innerHTML = `<div class="card"><p style="color:#dc2626">加载失败: ${e.message}</p></div>`;
    return;
  }
  document.getElementById('mainContent').innerHTML = `
  <div class="fade-in">
    <div class="card">
      <div class="flex items-center justify-between mb-5">
        <h2 style="font-size:16px;font-weight:700;color:#1e3a5f">账单配置</h2>
        <button class="btn-primary" onclick="showConfigModal()">+ 新建配置</button>
      </div>
      <div id="configTableArea"></div>
    </div>
  </div>`;
  window.renderConfigTable();
}

window.renderConfigTable = function() {
  const area = document.getElementById('configTableArea');
  if (!area) return;
  if (_configs.length === 0) {
    area.innerHTML = '<div class="empty-state"><p>暂无配置</p></div>';
    return;
  }
  area.innerHTML = `<table>
    <thead><tr>
      <th>项目名称</th><th>计费周期</th><th>计费范围</th><th>起始日期</th><th>结束日期</th><th>预算(元/月)</th><th>自动生成</th><th>操作</th>
    </tr></thead>
    <tbody>
    ${_configs.map(cfg => {
      const proj = _projects.find(p => p.id === cfg.projectId);
      return `<tr>
        <td style="font-weight:600">${proj ? proj.name : '(已删除)'}</td>
        <td><span class="badge ${cfg.cycle === 'monthly' ? 'badge-blue' : cfg.cycle === 'quarterly' ? 'badge-orange' : 'badge-green'}">${cfg.cycle === 'monthly' ? '按月' : cfg.cycle === 'quarterly' ? '按季' : '按年'}</span></td>
        <td><span class="badge ${cfg.billingScope === 'subproject' ? 'badge-orange' : 'badge-blue'}">${cfg.billingScope === 'subproject' ? '按子项目' : '按主项目'}</span></td>
        <td>${cfg.startDate || '—'}</td>
        <td>${cfg.endDate || '—'}</td>
        <td style="font-weight:600;color:${cfg.budget > 0 ? '#1e3a5f' : '#9ca3af'}">${cfg.budget > 0 ? '¥' + Number(cfg.budget).toLocaleString('zh-CN') : '未设置'}</td>
        <td><span class="badge ${cfg.autoGenerate ? 'badge-green' : 'badge-gray'}">${cfg.autoGenerate ? '开启' : '关闭'}</span></td>
        <td>
          <button class="btn-outline btn-sm" onclick="showConfigModal('${cfg.id}')">编辑</button>
          <button class="btn-danger" onclick="deleteConfig('${cfg.id}')">删除</button>
        </td>
      </tr>`;
    }).join('')}
    </tbody>
  </table>`;
};

window.showConfigModal = function(editId) {
  const cfg = editId ? _configs.find(c => c.id === editId) : null;
  const projOpts = (p) => `<option value="${p.id}" ${cfg && cfg.projectId === p.id ? 'selected' : ''}>${p.name}</option>`;
  showModal(`
    <h3 style="font-size:16px;font-weight:700;color:#1e3a5f;margin-bottom:20px">${cfg ? '编辑' : '新建'}账单配置</h3>
    <div style="margin-bottom:14px">
      <label style="font-size:13px;font-weight:500;color:#374151;display:block;margin-bottom:6px">关联项目</label>
      <select id="cfgProj" style="width:100%">${_projects.map(projOpt).join('')}</select>
    </div>
    <div style="margin-bottom:14px">
      <label style="font-size:13px;font-weight:500;color:#374151;display:block;margin-bottom:6px">计费周期</label>
      <select id="cfgCycle" style="width:100%">
        <option value="monthly" ${cfg && cfg.cycle === 'monthly' ? 'selected' : ''}>按月计费</option>
        <option value="quarterly" ${cfg && cfg.cycle === 'quarterly' ? 'selected' : ''}>按季计费</option>
        <option value="yearly" ${cfg && cfg.cycle === 'yearly' ? 'selected' : ''}>按年计费</option>
      </select>
    </div>
    <div style="margin-bottom:14px">
      <label style="font-size:13px;font-weight:500;color:#374151;display:block;margin-bottom:6px">计费范围</label>
      <select id="cfgScope" style="width:100%">
        <option value="subproject" ${cfg && cfg.billingScope === 'subproject' ? 'selected' : ''}>按子项目计费（每个业务系统独立账单）</option>
        <option value="project" ${cfg && cfg.billingScope === 'project' ? 'selected' : ''}>按主项目计费（合并为一个账单）</option>
      </select>
    </div>
    <div class="grid grid-cols-2 gap-4" style="margin-bottom:14px">
      <div>
        <label style="font-size:13px;font-weight:500;color:#374151;display:block;margin-bottom:6px">起始日期</label>
        <input id="cfgStart" type="date" value="${cfg ? cfg.startDate : '2026-01-01'}" style="width:100%">
      </div>
      <div>
        <label style="font-size:13px;font-weight:500;color:#374151;display:block;margin-bottom:6px">结束日期</label>
        <input id="cfgEnd" type="date" value="${cfg ? cfg.endDate : '2026-12-31'}" style="width:100%">
      </div>
    </div>
    <div style="margin-bottom:14px">
      <label style="font-size:13px;font-weight:500;color:#374151;display:block;margin-bottom:6px">月度预算(元)</label>
      <input id="cfgBudget" type="number" min="0" step="100" value="${cfg ? cfg.budget || 0 : 0}" placeholder="0 = 不设预算" style="width:100%">
      <p style="font-size:11px;color:#9ca3af;margin-top:4px">设置后将在仪表盘中显示预算预警</p>
    </div>
    <div style="margin-bottom:14px">
      <label style="display:flex;align-items:center;gap:8px;font-size:13px;color:#374151;cursor:pointer">
        <input id="cfgAuto" type="checkbox" style="width:16px;height:16px" ${cfg && cfg.autoGenerate ? 'checked' : ''}> 每月自动生成账单
      </label>
    </div>
    <div class="flex justify-end gap-3 mt-6">
      <button class="btn-outline" onclick="closeModal()">取消</button>
      <button class="btn-primary" onclick="saveConfig('${editId || ''}')">保存</button>
    </div>
  `);
};

window.saveConfig = async function(editId) {
  const projectId = document.getElementById('cfgProj').value;
  const cycle = document.getElementById('cfgCycle').value;
  const billingScope = document.getElementById('cfgScope').value;
  const startDate = document.getElementById('cfgStart').value;
  const endDate = document.getElementById('cfgEnd').value;
  const budget = parseFloat(document.getElementById('cfgBudget').value) || 0;
  const autoGenerate = document.getElementById('cfgAuto').checked;
  if (!projectId) return alert('请选择项目');
  if (!startDate || !endDate) return alert('请选择起止日期');
  if (endDate < startDate) return alert('结束日期不能早于起始日期');
  try {
    const body = { projectId: Number(projectId), cycle, billingScope, startDate, endDate, budget, autoGenerate };
    if (editId) await Configs.update(editId, body);
    else await Configs.create(body);
    closeModal();
    await render();
    showToast(editId ? '配置已更新' : '配置已创建');
  } catch (e) {
    showToast('保存失败: ' + e.message, 'error');
  }
};

window.deleteConfig = async function(id) {
  if (!confirm('确认删除该配置？')) return;
  try {
    await Configs.remove(id);
    await render();
    showToast('配置已删除', 'warning');
  } catch (e) {
    showToast('删除失败: ' + e.message, 'error');
  }
};

window.closeModal = closeModal;
