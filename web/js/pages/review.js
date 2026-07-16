// pages/review.js
import { Bills, Projects } from '../db.js';
import { showToast, showModal, closeModal } from '../ui.js';
import { fmtMoney, fmtDate } from '../util.js';

let _bills = [];
let _projects = [];
let _currentFilter = 'all';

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
  const pendingCount = _bills.filter(b => b.status === 'pending').length;
  const approvedCount = _bills.filter(b => b.status === 'approved').length;
  const rejectedCount = _bills.filter(b => b.status === 'rejected').length;
  document.getElementById('mainContent').innerHTML = `
  <div class="fade-in">
    <div class="grid grid-cols-3 gap-4 mb-6">
      <div class="card" style="padding:20px;cursor:pointer" onclick="filterReviewBy('pending')">
        <div class="stat-num">${pendingCount}</div><div class="stat-label">待审核</div>
      </div>
      <div class="card" style="padding:20px;cursor:pointer" onclick="filterReviewBy('approved')">
        <div class="stat-num" style="color:#16a34a">${approvedCount}</div><div class="stat-label">已通过</div>
      </div>
      <div class="card" style="padding:20px;cursor:pointer" onclick="filterReviewBy('rejected')">
        <div class="stat-num" style="color:#6b7280">${rejectedCount}</div><div class="stat-label">已驳回</div>
      </div>
    </div>
    <div class="card">
      <div class="flex items-center justify-between mb-5">
        <h2 style="font-size:16px;font-weight:700;color:#1e3a5f">账单审核</h2>
        <select id="reviewFilter" style="min-width:120px" onchange="filterReview()">
          <option value="all">全部</option>
          <option value="pending">待审核</option>
          <option value="approved">已通过</option>
          <option value="rejected">已驳回</option>
        </select>
      </div>
      <div id="reviewTableArea"></div>
    </div>
  </div>`;
  const sel = document.getElementById('reviewFilter');
  if (sel) sel.value = _currentFilter;
  window.renderReviewTable();
}

window.renderReviewTable = function() {
  const area = document.getElementById('reviewTableArea');
  if (!area) return;
  const statusMap = { pending: '待审核', approved: '已通过', rejected: '已驳回' };
  const badgeMap = { pending: 'badge-orange', approved: 'badge-green', rejected: 'badge-gray' };
  if (_bills.length === 0) {
    area.innerHTML = '<div class="empty-state"><p>暂无账单</p></div>';
    return;
  }
  area.innerHTML = `<table>
    <thead><tr>
      <th>账单名称</th><th>项目</th><th>月份</th><th>总金额</th><th>状态</th><th>生成时间</th><th>操作</th>
    </tr></thead>
    <tbody id="reviewTableBody">
    ${_bills.map(b => {
      const proj = _projects.find(p => p.id === b.projectId);
      const visible = _currentFilter === 'all' || b.status === _currentFilter;
      return `<tr data-status="${b.status}" style="display:${visible ? '' : 'none'}">
        <td style="font-weight:600;color:#1e3a5f">${b.name}</td>
        <td>${proj ? proj.name : '—'}</td>
        <td>${b.year || ''}年${b.month}月</td>
        <td style="font-weight:700;color:#2d6aa0">¥${fmtMoney(b.total)}</td>
        <td><span class="badge ${badgeMap[b.status] || 'badge-gray'}">${statusMap[b.status] || b.status}</span></td>
        <td style="color:#6b7280;font-size:12px">${b.createdAt ? fmtDate(b.createdAt) : ''}</td>
        <td>
          ${b.status === 'pending' ? `
            <button class="btn-primary btn-sm" onclick="approveBill('${b.id}')">通过</button>
            <button class="btn-danger btn-sm" onclick="rejectBill('${b.id}')">驳回</button>
          ` : b.status === 'rejected' ? `
            <span style="color:#dc2626;font-size:12px">${b.rejectReason ? '原因: ' + b.rejectReason : ''}</span>
            <button class="btn-outline btn-sm" onclick="revokeBill('${b.id}')">撤回重审</button>
          ` : '<span style="color:#9ca3af;font-size:12px">—</span>'}
        </td>
      </tr>`;
    }).join('')}
    </tbody>
  </table>`;
};

window.filterReviewBy = function(status) {
  _currentFilter = status;
  const sel = document.getElementById('reviewFilter');
  if (sel) sel.value = status;
  window.renderReviewTable();
};

window.filterReview = function() {
  _currentFilter = document.getElementById('reviewFilter').value;
  window.renderReviewTable();
};

window.approveBill = async function(id) {
  try {
    await Bills.setStatus(id, { status: 'approved' });
    await render();
    showToast('账单已通过');
  } catch (e) {
    showToast('操作失败: ' + e.message, 'error');
  }
};

window.rejectBill = function(id) {
  showModal(`
    <h3 style="font-size:16px;font-weight:700;color:#1e3a5f;margin-bottom:20px">驳回账单</h3>
    <div style="margin-bottom:14px">
      <label style="font-size:13px;font-weight:500;color:#374151;display:block;margin-bottom:6px">驳回原因</label>
      <input id="rejectReason" placeholder="请输入驳回原因" style="width:100%">
    </div>
    <div class="flex justify-end gap-3 mt-6">
      <button class="btn-outline" onclick="closeModal()">取消</button>
      <button class="btn-danger" onclick="doReject('${id}')">确认驳回</button>
    </div>
  `);
};

window.doReject = async function(id) {
  let reason = document.getElementById('rejectReason').value.trim();
  if (!reason) reason = '未填写';
  try {
    await Bills.setStatus(id, { status: 'rejected', rejectReason: reason });
    closeModal();
    await render();
    showToast('账单已驳回', 'warning');
  } catch (e) {
    showToast('操作失败: ' + e.message, 'error');
  }
};

window.revokeBill = async function(id) {
  try {
    await Bills.setStatus(id, { status: 'pending' });
    await render();
    showToast('已撤回重审');
  } catch (e) {
    showToast('操作失败: ' + e.message, 'error');
  }
};

window.closeModal = closeModal;
