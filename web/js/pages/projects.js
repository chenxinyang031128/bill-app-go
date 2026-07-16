// pages/projects.js
import { Projects, Catalog, Usage } from '../db.js';
import { showToast, showModal, closeModal } from '../ui.js';
import { calcResources, fmtMoney } from '../util.js';

let _projects = [];
let _catalog = [];
let _usage = [];

async function load() {
  [_projects, _catalog, _usage] = await Promise.all([
    Projects.list(),
    Catalog.list(''),
    Usage.list('', 0, 0),
  ]);
}

export async function render() {
  try {
    await load();
  } catch (e) {
    document.getElementById('mainContent').innerHTML = `<div class="card"><p style="color:#dc2626">加载失败: ${e.message}</p></div>`;
    return;
  }
  const totalSub = _projects.reduce((s, p) => s + (p.subProjects || []).length, 0);
  const totalDepts = new Set(_projects.flatMap(p => (p.subProjects || []).map(s => s.dept))).size;
  document.getElementById('mainContent').innerHTML = `
  <div class="fade-in">
    <div class="grid grid-cols-3 gap-4 mb-6">
      <div class="card" style="padding:20px"><div class="stat-num">${_projects.length}</div><div class="stat-label">主项目数</div></div>
      <div class="card" style="padding:20px"><div class="stat-num">${totalSub}</div><div class="stat-label">子项目(业务系统)数</div></div>
      <div class="card" style="padding:20px"><div class="stat-num">${totalDepts}</div><div class="stat-label">使用单位数</div></div>
    </div>
    <div class="card">
      <div class="flex items-center justify-between mb-5">
        <h2 style="font-size:16px;font-weight:700;color:#1e3a5f">项目管理</h2>
        <button class="btn-primary" onclick="showProjectModal()">+ 新建主项目</button>
      </div>
      ${_projects.length === 0 ? '<div class="empty-state"><p>暂无项目，点击上方按钮创建</p></div>' :
        _projects.map(p => {
          let projCost = 0;
          _usage.filter(u => u.projectId === p.id).forEach(u => {
            const svc = _catalog.find(c => c.id === u.serviceId);
            if (svc) projCost += u.quantity * svc.price;
          });
          return `
        <div style="border:1px solid #e5e7eb;border-radius:10px;margin-bottom:16px;overflow:hidden">
          <div style="background:linear-gradient(135deg,#f0f4f8,#e8eef6);padding:14px 16px;display:flex;align-items:center;justify-content:space-between;border-bottom:1px solid #e5e7eb">
            <div class="flex items-center gap-3">
              <span style="font-size:18px">🏢</span>
              <div>
                <span style="font-weight:700;font-size:14px;color:#1e3a5f">${p.name}</span>
                <div style="font-size:11px;color:#64748b;margin-top:2px">子项目 ${p.subProjects.length} 个 · 月费 ¥${fmtMoney(projCost)}</div>
              </div>
            </div>
            <div class="flex gap-2">
              <button class="btn-outline btn-sm" onclick="showSubProjectModal('${p.id}')">+ 添加子项目</button>
              <button class="btn-outline btn-sm" onclick="showProjectModal('${p.id}')">✏️ 编辑</button>
              <button class="btn-outline btn-sm" onclick="exportProject('${p.id}')">📤 导出</button>
              <button class="btn-danger" onclick="deleteProject('${p.id}')">删除</button>
            </div>
          </div>
          ${(p.subProjects || []).length > 0 ? `
          <table>
            <thead><tr>
              <th style="width:14%;background:#f1f5f9;color:#475569;font-size:12px">业务系统</th>
              <th style="width:16%;background:#f1f5f9;color:#475569;font-size:12px">使用单位</th>
              <th style="width:8%;background:#f1f5f9;color:#475569;font-size:12px;text-align:center">CPU(核)</th>
              <th style="width:8%;background:#f1f5f9;color:#475569;font-size:12px;text-align:center">内存(GB)</th>
              <th style="width:8%;background:#f1f5f9;color:#475569;font-size:12px;text-align:center">SSD(GB)</th>
              <th style="width:8%;background:#f1f5f9;color:#475569;font-size:12px;text-align:center">SATA(GB)</th>
              <th style="width:12%;background:#f1f5f9;color:#475569;font-size:12px;text-align:right">月费(元)</th>
              <th style="width:14%;background:#f1f5f9;color:#475569;font-size:12px;text-align:right">操作</th>
            </tr></thead>
            <tbody>
            ${p.subProjects.map(s => {
              const r = calcResources(_usage, _catalog, p.id, s.id);
              const spUsage = _usage.filter(u => u.projectId === p.id && u.subProjectId === s.id);
              let spCost = 0;
              spUsage.forEach(u => { const svc = _catalog.find(c => c.id === u.serviceId); if (svc) spCost += u.quantity * svc.price; });
              return `<tr>
              <td style="font-weight:500;color:#334155">${s.name}</td>
              <td style="color:#334155">${s.dept}</td>
              <td style="font-weight:600;color:#2563eb;text-align:center">${r.cpu || '—'}</td>
              <td style="font-weight:600;color:#16a34a;text-align:center">${r.mem || '—'}</td>
              <td style="font-weight:600;color:#7c3aed;text-align:center">${r.ssd || '—'}</td>
              <td style="font-weight:600;color:#ea580c;text-align:center">${r.sata || '—'}</td>
              <td style="font-weight:600;color:#1e3a5f;text-align:right">${spCost > 0 ? '¥' + fmtMoney(spCost) : '—'}</td>
              <td style="text-align:right"><button class="btn-outline" style="font-size:11px;padding:3px 8px" onclick="editSubProject('${p.id}','${s.id}')">编辑</button> <button class="btn-danger" style="font-size:11px;padding:3px 8px" onclick="deleteSubProject('${p.id}','${s.id}')">移除</button></td>
            </tr>`;
            }).join('')}
            <tr style="background:#f8fafc;font-weight:700;font-size:13px;color:#1e3a5f">
              <td colspan="2" style="text-align:right">小计</td>
              <td style="text-align:center">${p.subProjects.reduce((s, sp) => s + calcResources(_usage, _catalog, p.id, sp.id).cpu, 0)}</td>
              <td style="text-align:center">${p.subProjects.reduce((s, sp) => s + calcResources(_usage, _catalog, p.id, sp.id).mem, 0)}</td>
              <td style="text-align:center">${p.subProjects.reduce((s, sp) => s + calcResources(_usage, _catalog, p.id, sp.id).ssd, 0)}</td>
              <td style="text-align:center">${p.subProjects.reduce((s, sp) => s + calcResources(_usage, _catalog, p.id, sp.id).sata, 0)}</td>
              <td style="text-align:right">¥${fmtMoney(projCost)}</td>
              <td></td>
            </tr>
            </tbody>
          </table>` : '<div class="empty-state" style="padding:24px"><p style="font-size:13px">暂无子项目</p></div>'}
        </div>`;
        }).join('')}
    </div>
  </div>`;
}

window.showProjectModal = function(editId) {
  const proj = editId ? _projects.find(p => p.id === editId) : null;
  showModal(`
    <h3 style="font-size:16px;font-weight:700;color:#1e3a5f;margin-bottom:20px">${proj ? '编辑' : '新建'}主项目</h3>
    <div style="margin-bottom:16px">
      <label style="font-size:13px;font-weight:500;color:#374151;display:block;margin-bottom:6px">项目名称</label>
      <input id="projName" value="${proj ? proj.name : ''}" placeholder="例：赤壁政务云" style="width:100%">
    </div>
    <div class="flex justify-end gap-3 mt-6">
      <button class="btn-outline" onclick="closeModal()">取消</button>
      <button class="btn-primary" onclick="saveProject('${editId || ''}')">保存</button>
    </div>
  `);
};

window.saveProject = async function(editId) {
  const name = document.getElementById('projName').value.trim();
  if (!name) return alert('请输入项目名称');
  try {
    if (editId) await Projects.update(editId, name);
    else await Projects.create(name);
    closeModal();
    await render();
    showToast(editId ? '项目已更新' : '项目已创建');
  } catch (e) {
    showToast('保存失败: ' + e.message, 'error');
  }
};

window.deleteProject = async function(id) {
  if (!confirm('确认删除该主项目及其所有子项目？相关配置和用量数据也将被清除。')) return;
  try {
    await Projects.remove(id);
    await render();
    showToast('项目已删除', 'warning');
  } catch (e) {
    showToast('删除失败: ' + e.message, 'error');
  }
};

window.exportProject = async function(projId) {
  try {
    await Projects.exportXlsx(projId);
    showToast('导出成功');
  } catch (e) {
    showToast('导出失败: ' + e.message, 'error');
  }
};

window.showSubProjectModal = function(projId) {
  showModal(`
    <h3 style="font-size:16px;font-weight:700;color:#1e3a5f;margin-bottom:20px">添加子项目</h3>
    <div style="margin-bottom:14px">
      <label style="font-size:13px;font-weight:500;color:#374151;display:block;margin-bottom:6px">业务系统名称</label>
      <input id="spName" placeholder="例：赤壁市智慧医保" style="width:100%">
    </div>
    <div style="margin-bottom:14px">
      <label style="font-size:13px;font-weight:500;color:#374151;display:block;margin-bottom:6px">使用单位</label>
      <input id="spDept" placeholder="例：赤壁市医疗保障局" style="width:100%">
    </div>
    <div class="flex justify-end gap-3 mt-6">
      <button class="btn-outline" onclick="closeModal()">取消</button>
      <button class="btn-primary" onclick="saveSubProject('${projId}')">保存</button>
    </div>
  `);
};

window.saveSubProject = async function(projId) {
  const name = document.getElementById('spName').value.trim();
  const dept = document.getElementById('spDept').value.trim();
  if (!name || !dept) return alert('请填写完整信息');
  try {
    await Projects.createSub(projId, { name, dept, budget: 0 });
    closeModal();
    await render();
    showToast('子项目已添加');
  } catch (e) {
    showToast('保存失败: ' + e.message, 'error');
  }
};

window.deleteSubProject = async function(projId, spId) {
  if (!confirm('确认移除该子项目？')) return;
  try {
    await Projects.deleteSub(Number(spId));
    await render();
    showToast('子项目已移除', 'warning');
  } catch (e) {
    showToast('删除失败: ' + e.message, 'error');
  }
};

window.editSubProject = function(projId, spId) {
  const pid = Number(projId);
  const sid = Number(spId);
  const proj = _projects.find(p => p.id === pid);
  const sp = proj ? proj.subProjects.find(s => s.id === sid) : null;
  if (!sp) return;
  showModal(`
    <h3 style="font-size:16px;font-weight:700;color:#1e3a5f;margin-bottom:20px">编辑子项目</h3>
    <div style="margin-bottom:14px">
      <label style="font-size:13px;font-weight:500;color:#374151;display:block;margin-bottom:6px">业务系统名称</label>
      <input id="spName" value="${sp.name}" style="width:100%">
    </div>
    <div style="margin-bottom:14px">
      <label style="font-size:13px;font-weight:500;color:#374151;display:block;margin-bottom:6px">使用单位</label>
      <input id="spDept" value="${sp.dept}" style="width:100%">
    </div>
    <div class="flex justify-end gap-3 mt-6">
      <button class="btn-outline" onclick="closeModal()">取消</button>
      <button class="btn-primary" onclick="updateSubProject('${spId}')">保存</button>
    </div>
  `);
};

window.updateSubProject = async function(spId) {
  const name = document.getElementById('spName').value.trim();
  const dept = document.getElementById('spDept').value.trim();
  if (!name || !dept) return alert('请填写完整信息');
  try {
    await Projects.updateSub(spId, { name, dept, budget: 0 });
    closeModal();
    await render();
    showToast('子项目已更新');
  } catch (e) {
    showToast('保存失败: ' + e.message, 'error');
  }
};

window.closeModal = closeModal;
