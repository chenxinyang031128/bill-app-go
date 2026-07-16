// pages/dashboard.js
import { Dashboard, Projects } from '../db.js';
import { showToast, showModal, closeModal, destroyCharts, chart } from '../ui.js';
import { fmtMoney } from '../util.js';

let currentProjectId = null;

export async function render(projId) {
  currentProjectId = projId || null;
  destroyCharts();
  if (projId) {
    await renderProjectAnalysis(projId);
  } else {
    await renderDashboard();
  }
}

async function renderDashboard() {
  const main = document.getElementById('mainContent');
  try {
    const s = await Dashboard.summary();
    if (!s || s.totalProjects === 0) {
      main.innerHTML = `
        <div class="fade-in">
          <div class="card" style="text-align:center;padding:60px 40px">
            <div style="font-size:48px;margin-bottom:16px;opacity:.4">☁</div>
            <h2 style="font-size:20px;font-weight:700;color:#1e3a5f;margin-bottom:8px">暂无数据</h2>
            <p style="font-size:14px;color:#6b7280;margin-bottom:24px">请导入政务云数据开始使用</p>
            <div style="display:flex;justify-content:center;gap:12px;flex-wrap:wrap">
              <button class="btn-primary" onclick="importGovcloudExcel()" style="padding:10px 24px">📥 一键导入Excel</button>
            </div>
            <p style="font-size:12px;color:#9ca3af;margin-top:16px">Excel导入需提供价格表和资源表</p>
          </div>
        </div>`;
      return;
    }
    const alerts = s.alerts || [];
    const alertHtml = alerts.length > 0 ? `
      <div class="mb-6" style="display:flex;flex-direction:column;gap:8px">
        ${alerts.map(a => `<div class="alert-card ${a.type === 'danger' ? 'danger' : ''}">⚠️ ${a.msg}
          <div class="progress-bar" style="margin-top:6px"><div class="progress-bar-fill" style="width:${Math.min(a.ratio * 100, 100)}%;background:${a.type === 'danger' ? '#ef4444' : '#f97316'}"></div></div>
        </div>`).join('')}
      </div>` : '';
    const costs = s.projectMonthCosts || [];
    main.innerHTML = `
    <div class="fade-in">
      <div style="display:flex;align-items:center;justify-content:space-between;margin-bottom:8px">
        <div></div>
        <div style="display:flex;gap:8px">
          <button class="btn-outline btn-sm" onclick="importGovcloudExcel()">📥 一键导入Excel</button>
        </div>
      </div>
      <div class="grid grid-cols-4 gap-4">
        <div class="card" style="padding:20px;cursor:pointer" onclick="goPage('projects')">
          <div style="display:flex;align-items:center;gap:12px">
            <div style="width:44px;height:44px;border-radius:12px;background:#eff6ff;display:flex;align-items:center;justify-content:center;font-size:20px">📁</div>
            <div><div class="stat-num">${s.totalProjects}</div><div class="stat-label">主项目数</div></div>
          </div>
        </div>
        <div class="card" style="padding:20px;cursor:pointer" onclick="goPage('review')">
          <div style="display:flex;align-items:center;gap:12px">
            <div style="width:44px;height:44px;border-radius:12px;background:#fff7ed;display:flex;align-items:center;justify-content:center;font-size:20px">⏳</div>
            <div><div class="stat-num" style="color:#ea580c">${s.pendingReview}</div><div class="stat-label">待审核账单</div></div>
          </div>
        </div>
        <div class="card" style="padding:20px;cursor:pointer" onclick="goPage('bills')">
          <div style="display:flex;align-items:center;gap:12px">
            <div style="width:44px;height:44px;border-radius:12px;background:#f0fdf4;display:flex;align-items:center;justify-content:center;font-size:20px">✅</div>
            <div><div class="stat-num" style="color:#16a34a">¥${fmtMoney(s.approvedRevenue)}</div><div class="stat-label">已审核收入</div></div>
          </div>
        </div>
        <div class="card" style="padding:20px;cursor:pointer" onclick="goPage('bills')">
          <div style="display:flex;align-items:center;gap:12px">
            <div style="width:44px;height:44px;border-radius:12px;background:#faf5ff;display:flex;align-items:center;justify-content:center;font-size:20px">💳</div>
            <div><div class="stat-num" style="color:#7c3aed">${s.totalBills}</div><div class="stat-label">账单总数</div></div>
          </div>
        </div>
      </div>
      ${alertHtml}
      <div class="card mb-6">
        <div style="display:flex;align-items:center;justify-content:space-between;margin-bottom:16px">
          <h3 style="font-size:14px;font-weight:700;color:#1e3a5f">项目费用概览</h3>
          <span style="font-size:12px;color:#9ca3af">${s.currentYear}年${s.currentMonth}月</span>
        </div>
        <div class="grid grid-cols-4 gap-4">
          ${costs.map(c => {
            const ratio = c.budget > 0 ? c.cost / c.budget : 0;
            const color = ratio >= 1 ? '#ef4444' : ratio >= 0.8 ? '#f97316' : '#4a90d9';
            return `<div class="card" style="padding:16px;cursor:pointer;border:1px solid #e5e7eb" onclick="window.__goAnalysis('${c.projectId}')">
              <div style="display:flex;align-items:center;gap:10px;margin-bottom:12px">
                <div style="width:36px;height:36px;border-radius:10px;background:linear-gradient(135deg,#1e3a5f,#2d6aa0);display:flex;align-items:center;justify-content:center;color:#fff;font-size:14px;font-weight:700">${(c.name || '?').charAt(0)}</div>
                <div>
                  <div style="font-weight:600;font-size:13px;color:#1e3a5f;white-space:nowrap;overflow:hidden;text-overflow:ellipsis;max-width:140px">${c.name}</div>
                  <div style="font-size:11px;color:#9ca3af">${c.subCount}个子项目</div>
                </div>
              </div>
              <div style="font-size:20px;font-weight:700;color:#1e3a5f">¥${fmtMoney(c.cost)}</div>
              <div style="font-size:11px;color:#9ca3af;margin-top:2px">本月费用</div>
              ${c.budget > 0 ? `<div class="progress-bar" style="margin-top:8px"><div class="progress-bar-fill" style="width:${Math.min(ratio * 100, 100)}%;background:${color}"></div></div>
              <div style="font-size:10px;color:#9ca3af;margin-top:4px">预算 ¥${fmtMoney(c.budget)}</div>` : ''}
              <div style="font-size:11px;color:#4a90d9;margin-top:8px">查看分析 →</div>
            </div>`;
          }).join('')}
        </div>
      </div>
    </div>`;
    window.__goAnalysis = (pid) => render(pid);
  } catch (e) {
    main.innerHTML = `<div class="card"><p style="color:#dc2626">加载失败: ${e.message}</p></div>`;
  }
}

async function renderProjectAnalysis(projId) {
  const main = document.getElementById('mainContent');
  const year = new Date().getFullYear();
  try {
    const a = await Dashboard.analysis(projId, year);
    const proj = await (await import('../db.js')).Projects.get(projId);
    if (!proj) { await renderDashboard(); return; }
    const monthlyTotals = a.monthlyTotals || new Array(12).fill(0);
    const subCosts = a.subCosts || [];
    const bills = a.bills || [];
    const currentMonth = new Date().getMonth() + 1;

    main.innerHTML = `
    <div class="fade-in">
      <div class="card mb-4">
        <div style="display:flex;align-items:center;gap:12px;margin-bottom:20px">
          <button class="btn-outline btn-sm" onclick="window.__backToDashboard()">← 返回账单总览</button>
          <div style="width:40px;height:40px;border-radius:12px;background:linear-gradient(135deg,#1e3a5f,#2d6aa0);display:flex;align-items:center;justify-content:center;color:#fff;font-size:16px;font-weight:700">${proj.name.charAt(0)}</div>
          <div>
            <h2 style="font-size:18px;font-weight:700;color:#1e3a5f;margin:0">${proj.name}</h2>
            <p style="font-size:12px;color:#9ca3af;margin:2px 0 0">${proj.subProjects.length}个子项目</p>
          </div>
        </div>
        <div class="grid grid-cols-2 gap-4 mb-4">
          <div class="card" style="padding:16px;border:1px solid #e5e7eb">
            <h3 style="font-size:13px;font-weight:600;color:#1e3a5f;margin-bottom:12px">月度费用趋势</h3>
            <div class="chart-container"><canvas id="cmpTrendChart"></canvas></div>
          </div>
          <div class="card" style="padding:16px;border:1px solid #e5e7eb">
            <h3 style="font-size:13px;font-weight:600;color:#1e3a5f;margin-bottom:12px">子项目费用占比</h3>
            <div class="chart-container"><canvas id="cmpSubChart"></canvas></div>
          </div>
        </div>
      </div>
    </div>`;
    window.__backToDashboard = () => render(null);

    chart('cmpTrendChart', 'bar', {
      labels: Array.from({ length: 12 }, (_, i) => (i + 1) + '月'),
      datasets: [{
        label: '费用(元)',
        data: monthlyTotals,
        backgroundColor: monthlyTotals.map(v => v > 0 ? 'rgba(74,144,217,.7)' : 'rgba(74,144,217,.15)'),
        borderColor: '#4a90d9',
        borderWidth: 1,
        borderRadius: 4,
      }],
    }, {
      responsive: true,
      maintainAspectRatio: false,
      plugins: { legend: { display: false } },
      scales: { y: { beginAtZero: true, ticks: { callback: v => '¥' + v.toLocaleString() } }, x: { grid: { display: false } } },
    });

    if (subCosts.length > 0) {
      const colors = ['#4a90d9', '#22c55e', '#f97316', '#a855f7', '#ec4899', '#14b8a6', '#ef4444', '#eab308'];
      chart('cmpSubChart', 'doughnut', {
        labels: subCosts.map(s => s.name),
        datasets: [{
          data: subCosts.map(s => s.cost),
          backgroundColor: colors.slice(0, subCosts.length),
          borderWidth: 2,
          borderColor: '#fff',
        }],
      }, {
        responsive: true,
        maintainAspectRatio: false,
        plugins: { legend: { position: 'bottom', labels: { font: { size: 11 }, padding: 8 } } },
      });
    }
  } catch (e) {
    main.innerHTML = `<div class="card"><p style="color:#dc2626">加载失败: ${e.message}</p></div>`;
  }
}
