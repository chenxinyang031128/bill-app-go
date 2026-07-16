// pages/catalog.js
import { Catalog, Projects, Import } from '../db.js';
import { showToast, showModal, closeModal } from '../ui.js';

let _items = [];
let _projects = [];

async function load() {
  [_items, _projects] = await Promise.all([
    Catalog.list(''),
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
  const projOpts = _projects.map(p => `<option value="${p.id}">${p.name}</option>`).join('');
  document.getElementById('mainContent').innerHTML = `
  <div class="fade-in">
    <div class="card">
      <div class="flex items-center justify-between mb-5">
        <h2 style="font-size:16px;font-weight:700;color:#1e3a5f">服务目录管理</h2>
        <div class="flex items-center gap-3">
          <select id="catalogProj" style="min-width:160px" onchange="renderCatalogTable()">
            <option value="">— 全局服务 —</option>
            ${projOpts}
          </select>
          <div class="flex gap-2">
            <label class="btn-outline" style="cursor:pointer;display:flex;align-items:center;gap:6px">
              📥 导入Excel
              <input type="file" accept=".xlsx,.xls,.csv" style="display:none" onchange="importCatalog(event)">
            </label>
            <button class="btn-outline" onclick="exportCatalog()">📤 导出模板</button>
            <button class="btn-primary" onclick="showCatalogModal()">+ 新增服务</button>
          </div>
        </div>
      </div>
      <div id="catalogTableArea"></div>
    </div>
  </div>`;
  window.renderCatalogTable();
}

window.renderCatalogTable = function() {
  const projId = document.getElementById('catalogProj')?.value || '';
  const items = !projId ? _items : _items.filter(c => c.projectId === Number(projId));
  const area = document.getElementById('catalogTableArea');
  if (!area) return;

  if (items.length === 0) {
    area.innerHTML = '<div class="empty-state"><p>暂无服务项，请导入或新增</p></div>';
    return;
  }
  area.innerHTML = `<table><thead><tr>
    <th style="width:8%">编号</th><th style="width:10%">服务类别</th><th style="width:20%">服务内容</th><th style="width:7%">单位</th><th style="width:10%">报价(元)</th><th style="width:15%">备注</th><th style="width:15%;text-align:right">操作</th>
  </tr></thead><tbody>
  ${items.map(c => `<tr>
    <td style="color:#9ca3af">${(c.id || '').slice(0, 8)}</td>
    <td><span class="tag tag-blue">${c.category}</span></td>
    <td style="font-weight:500">${c.content}</td>
    <td>${c.unit}</td>
    <td style="font-weight:600;color:#1e3a5f">${typeof c.price === 'number' ? c.price.toFixed(2) : c.price}</td>
    <td style="color:#6b7280;font-size:12px">${c.remark || '—'}</td>
    <td style="text-align:right">
      <button class="btn-outline btn-sm" onclick="showCatalogModal('${c.id}')">编辑</button>
      <button class="btn-danger" style="font-size:11px;padding:3px 8px" onclick="deleteCatalogItem('${c.id}')">删除</button>
    </td>
  </tr>`).join('')}
  </tbody></table>`;
};

window.showCatalogModal = function(editId) {
  const c = editId ? _items.find(x => x.id === editId) : null;
  const projOpts = _projects.map(p => `<option value="${p.id}" ${c && c.projectId === p.id ? 'selected' : ''}>${p.name}</option>`).join('');
  showModal(`
    <h3 style="font-size:16px;font-weight:700;color:#1e3a5f;margin-bottom:20px">${c ? '编辑' : '新增'}服务项</h3>
    <div style="margin-bottom:14px">
      <label style="font-size:13px;font-weight:500;color:#374151;display:block;margin-bottom:6px">所属项目（留空=全局）</label>
      <select id="cProj" style="width:100%"><option value="">— 全局 —</option>${projOpts}</select>
    </div>
    <div class="grid grid-cols-2 gap-3">
      <div style="margin-bottom:14px">
        <label style="font-size:13px;font-weight:500;color:#374151;display:block;margin-bottom:6px">类别</label>
        <input id="cCategory" value="${c ? c.category : ''}" placeholder="计算/存储/网络..." style="width:100%">
      </div>
      <div style="margin-bottom:14px">
        <label style="font-size:13px;font-weight:500;color:#374151;display:block;margin-bottom:6px">单位</label>
        <input id="cUnit" value="${c ? c.unit : ''}" placeholder="台/月、GB/月..." style="width:100%">
      </div>
    </div>
    <div style="margin-bottom:14px">
      <label style="font-size:13px;font-weight:500;color:#374151;display:block;margin-bottom:6px">服务内容</label>
      <input id="cContent" value="${c ? c.content : ''}" placeholder="例：4C8G云主机" style="width:100%">
    </div>
    <div class="grid grid-cols-3 gap-3">
      <div style="margin-bottom:14px">
        <label style="font-size:13px;font-weight:500;color:#374151;display:block;margin-bottom:6px">单价</label>
        <input id="cPrice" type="number" step="0.01" value="${c ? c.price : ''}" style="width:100%">
      </div>
      <div style="margin-bottom:14px">
        <label style="font-size:13px;font-weight:500;color:#374151;display:block;margin-bottom:6px">CPU</label>
        <input id="cCpu" type="number" value="${c ? c.cpu : 0}" style="width:100%">
      </div>
      <div style="margin-bottom:14px">
        <label style="font-size:13px;font-weight:500;color:#374151;display:block;margin-bottom:6px">内存</label>
        <input id="cMem" type="number" value="${c ? c.mem : 0}" style="width:100%">
      </div>
    </div>
    <div style="margin-bottom:14px">
      <label style="font-size:13px;font-weight:500;color:#374151;display:block;margin-bottom:6px">备注</label>
      <input id="cRemark" value="${c ? c.remark : ''}" style="width:100%">
    </div>
    <div class="flex justify-end gap-3 mt-6">
      <button class="btn-outline" onclick="closeModal()">取消</button>
      <button class="btn-primary" onclick="saveCatalogItem('${editId || ''}')">保存</button>
    </div>
  `);
  if (c) document.getElementById('cProj').value = c.projectId || '';
};

window.saveCatalogItem = async function(editId) {
  const projectId = document.getElementById('cProj').value;
  const category = document.getElementById('cCategory').value.trim();
  const content = document.getElementById('cContent').value.trim();
  const unit = document.getElementById('cUnit').value.trim();
  const price = parseFloat(document.getElementById('cPrice').value) || 0;
  const cpu = parseInt(document.getElementById('cCpu').value) || 0;
  const mem = parseInt(document.getElementById('cMem').value) || 0;
  const remark = document.getElementById('cRemark').value.trim();
  if (!category || !content || !unit) return alert('类别、内容、单位必填');
  try {
    const body = { projectId: projectId ? Number(projectId) : 0, category, content, unit, price, cpu, mem, remark };
    if (editId) await Catalog.update(editId, body);
    else await Catalog.create(body);
    closeModal();
    await load();
    window.renderCatalogTable();
    showToast(editId ? '服务已更新' : '服务已创建');
  } catch (e) {
    showToast('保存失败: ' + e.message, 'error');
  }
};

window.deleteCatalogItem = async function(id) {
  if (!confirm('确认删除该服务项？相关用量记录也会被删除。')) return;
  try {
    await Catalog.remove(id);
    await load();
    window.renderCatalogTable();
    showToast('服务已删除', 'warning');
  } catch (e) {
    showToast('删除失败: ' + e.message, 'error');
  }
};

window.importCatalog = async function(e) {
  const file = e.target.files[0];
  if (!file) return;
  const projectId = document.getElementById('catalogProj')?.value || '';
  try {
    const r = await Import.catalog(file, projectId);
    showToast(`成功导入 ${r.imported} 条${r.skipped ? ', 跳过 ' + r.skipped + ' 条' : ''}`);
    await load();
    window.renderCatalogTable();
  } catch (err) {
    showToast('导入失败: ' + err.message, 'error');
  }
  e.target.value = '';
};

window.exportCatalog = async function() {
  const projectId = document.getElementById('catalogProj')?.value || '';
  try {
    await Catalog.exportXlsx(projectId);
    showToast('导出成功');
  } catch (e) {
    showToast('导出失败: ' + e.message, 'error');
  }
};

window.closeModal = closeModal;
