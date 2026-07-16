// pages/bills.js
import { Bills, Projects } from '../db.js';
import { showToast, showModal, closeModal } from '../ui.js';
import { fmtMoney, fmtDate } from '../util.js';

let _bills = [];
let _projects = [];

async function load() {
  [_bills, _projects] = await Promise.all([
    Bills.list(),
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
        <h2 style="font-size:16px;font-weight:700;color:#1e3a5f">账单生成与导出</h2>
        <div class="flex gap-2">
          <button class="btn-outline" onclick="batchGenBills()">⚙️ 批量生成</button>
          <button class="btn-primary" onclick="showBillGenModal()">+ 生成账单</button>
        </div>
      </div>
      <div id="billsTableArea"></div>
    </div>
    <div id="billPreview" class="card mt-4" style="display:none"><div style="display:flex;justify-content:space-between;align-items:center"><span style="font-weight:600">账单预览</span><button class="btn-outline btn-sm" onclick="document.getElementById('billPreview').style.display='none'">关闭预览</button></div><div id="billPreviewContent"></div></div>
  </div>`;
  window.renderBillsTable();
}

window.renderBillsTable = function() {
  const area = document.getElementById('billsTableArea');
  if (!area) return;
  if (_bills.length === 0) {
    area.innerHTML = '<div class="empty-state"><p>暂无账单，请先配置并生成</p></div>';
    return;
  }
  area.innerHTML = `<table>
    <thead><tr>
      <th>账单名称</th><th>项目</th><th>月份</th><th>子项目数</th><th>总金额</th><th>生成时间</th><th>操作</th>
    </tr></thead>
    <tbody>
    ${_bills.map(b => {
      const proj = _projects.find(p => p.id === b.projectId);
      return `<tr>
        <td style="font-weight:600;color:#1e3a5f">${b.name}</td>
        <td>${proj ? proj.name : '—'}</td>
        <td>${b.year || ''}年${b.month}月</td>
        <td>${b.subCount}</td>
        <td style="font-weight:700;color:#2d6aa0">¥${fmtMoney(b.total)}</td>
        <td style="color:#6b7280;font-size:12px">${b.createdAt ? fmtDate(b.createdAt) : ''}</td>
        <td>
          <button class="btn-outline btn-sm" onclick="previewBill('${b.id}')">预览</button>
          <button class="btn-primary btn-sm" onclick="exportBill('${b.id}')">导出</button>
          <button class="btn-danger btn-sm" onclick="deleteBill('${b.id}')">删除</button>
        </td>
      </tr>`;
    }).join('')}
    </tbody>
  </table>`;
};

window.showBillGenModal = function() {
  const projs = _projects.map(p => `<option value="${p.id}">${p.name}</option>`).join('');
  showModal(`
    <h3 style="font-size:16px;font-weight:700;color:#1e3a5f;margin-bottom:20px">生成账单</h3>
    <div style="margin-bottom:14px">
      <label style="font-size:13px;font-weight:500;color:#374151;display:block;margin-bottom:6px">选择项目</label>
      <select id="bProj" style="width:100%">${projs}</select>
    </div>
    <div style="margin-bottom:14px">
      <label style="font-size:13px;font-weight:500;color:#374151;display:block;margin-bottom:6px">账单月份</label>
      <input id="bMonth" type="month" value="${new Date().toISOString().slice(0, 7)}" style="width:100%">
    </div>
    <div class="flex justify-end gap-3 mt-6">
      <button class="btn-outline" onclick="closeModal()">取消</button>
      <button class="btn-primary" onclick="generateBill()">生成</button>
    </div>
  `);
};

window.generateBill = async function() {
  const projId = document.getElementById('bProj').value;
  const monthStr = document.getElementById('bMonth').value;
  if (!projId) return alert('请选择项目');
  if (!monthStr) return alert('请选择月份');
  const [yearStr, monStr] = monthStr.split('-');
  const year = parseInt(yearStr);
  const month = parseInt(monStr);
  try {
    await Bills.generate({ projectId: Number(projId), year, month });
    closeModal();
    await render();
    showToast('账单已生成');
  } catch (e) {
    showToast('生成失败: ' + e.message, 'error');
  }
};

window.batchGenBills = function() {
  if (_projects.length === 0) return alert('请先创建项目');
  showModal(`
    <h3 style="font-size:16px;font-weight:700;color:#1e3a5f;margin-bottom:20px">批量生成账单</h3>
    <div style="margin-bottom:14px">
      <label style="font-size:13px;font-weight:500;color:#374151;display:block;margin-bottom:6px">选择项目</label>
      <select id="bgProj" style="width:100%">${_projects.map(p => `<option value="${p.id}">${p.name}</option>`).join('')}</select>
    </div>
    <div class="grid grid-cols-2 gap-4" style="margin-bottom:14px">
      <div>
        <label style="font-size:13px;font-weight:500;color:#374151;display:block;margin-bottom:6px">起始月份</label>
        <input id="bgStart" type="month" value="${new Date().getFullYear()}-01" style="width:100%">
      </div>
      <div>
        <label style="font-size:13px;font-weight:500;color:#374151;display:block;margin-bottom:6px">结束月份</label>
        <input id="bgEnd" type="month" value="${new Date().getFullYear()}-12" style="width:100%">
      </div>
    </div>
    <p style="font-size:12px;color:#9ca3af;margin-bottom:14px">将为所选项目在起止月份范围内，逐月生成账单（已有账单的月份将跳过）</p>
    <div class="flex justify-end gap-3 mt-6">
      <button class="btn-outline" onclick="closeModal()">取消</button>
      <button class="btn-primary" onclick="doBatchGen()">批量生成</button>
    </div>
  `);
};

window.doBatchGen = async function() {
  const projId = document.getElementById('bgProj').value;
  const startStr = document.getElementById('bgStart').value;
  const endStr = document.getElementById('bgEnd').value;
  if (!projId || !startStr || !endStr) return alert('请填写完整');
  const [sY, sM] = startStr.split('-').map(Number);
  const [eY, eM] = endStr.split('-').map(Number);
  try {
    const r = await Bills.batchGenerate({ projectId: Number(projId), startYear: sY, startMonth: sM, endYear: eY, endMonth: eM });
    closeModal();
    await render();
    showToast(`已生成 ${r.generated} 个账单，跳过 ${r.skipped} 个`);
  } catch (e) {
    showToast('批量生成失败: ' + e.message, 'error');
  }
};

window.previewBill = async function(billId) {
  let bill;
  try {
    bill = await Bills.get(billId);
  } catch (e) {
    showToast('加载失败: ' + e.message, 'error');
    return;
  }
  let html = `
    <div style="text-align:center;margin-bottom:24px">
      <h2 style="font-size:18px;font-weight:700;color:#1e3a5f">${bill.name}</h2>
      <p style="font-size:13px;color:#6b7280;margin-top:4px">${bill.year || ''}年${bill.month}月 · 共${bill.subCount}个子项目 · 总计 ¥${fmtMoney(bill.total)}</p>
    </div>`;
  (bill.items || []).forEach(item => {
    html += `
    <div style="border:1px solid #e5e7eb;border-radius:8px;margin-bottom:12px;overflow:hidden">
      <div style="background:#f8fafc;padding:10px 14px;border-bottom:1px solid #e5e7eb;display:flex;justify-content:space-between;align-items:center">
        <div><span style="font-weight:600;font-size:13px;color:#1e3a5f">${item.subProjectName}</span> <span class="tag tag-green">${item.dept}</span></div>
        <span style="font-weight:700;color:#2d6aa0">¥${fmtMoney(item.subTotal)}</span>
      </div>
      <table style="margin:0">
        <thead><tr>
          <th style="background:#f1f5f9;color:#475569;font-size:11px;width:35%">服务内容</th>
          <th style="background:#f1f5f9;color:#475569;font-size:11px;width:15%">单位</th>
          <th style="background:#f1f5f9;color:#475569;font-size:11px;width:15%">单价</th>
          <th style="background:#f1f5f9;color:#475569;font-size:11px;width:15%">数量</th>
          <th style="background:#f1f5f9;color:#475569;font-size:11px;width:20%;text-align:right">金额</th>
        </tr></thead>
        <tbody>
        ${(item.services || []).map(s => `<tr>
          <td>${s.name}</td><td>${s.unit}</td><td>${s.price}</td>
          <td style="font-weight:600">${s.qty}</td>
          <td style="text-align:right;font-weight:600;color:#1e3a5f">${fmtMoney(s.amount)}</td>
        </tr>`).join('')}
        </tbody>
      </table>
    </div>`;
  });
  const preview = document.getElementById('billPreview');
  document.getElementById('billPreviewContent').innerHTML = html;
  preview.style.display = 'block';
  preview.scrollIntoView({ behavior: 'smooth' });
};

window.exportBill = async function(billId) {
  try {
    await Bills.exportXlsx(billId);
    showToast('导出成功');
  } catch (e) {
    showToast('导出失败: ' + e.message, 'error');
  }
};

window.deleteBill = async function(id) {
  if (!confirm('确认删除该账单？')) return;
  try {
    await Bills.remove(id);
    await render();
    showToast('账单已删除', 'warning');
  } catch (e) {
    showToast('删除失败: ' + e.message, 'error');
  }
};

window.closeModal = closeModal;
