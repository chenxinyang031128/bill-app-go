// main.js — 路由 + Tab管理 + 启动 (SoybeanAdmin 风格)
import { showToast, closeModal, destroyCharts, setSidebarActive } from './ui.js';
import './govcloud-import.js';

let currentPage = null;
let sidebarCollapsed = false;
const openTabs = []; // { id, label }

const PAGE_LABELS = {
  dashboard: '账单总览',
  projects: '项目管理',
  catalog: '服务目录',
  usage: '资源用量',
  config: '账单配置',
  bills: '账单生成',
  review: '账单审核',
  backup: '数据备份',
};

/* ===== Tab 管理 ===== */
function addTab(pageId) {
  if (openTabs.find(t => t.id === pageId)) return;
  openTabs.push({ id: pageId, label: PAGE_LABELS[pageId] || pageId });
  renderTabs();
}

function removeTab(pageId) {
  const idx = openTabs.findIndex(t => t.id === pageId);
  if (idx === -1) return;
  openTabs.splice(idx, 1);
  // 如果关闭的是当前 tab，跳转到最后一个 tab
  if (pageId === currentPage && openTabs.length > 0) {
    const last = openTabs[openTabs.length - 1];
    goPage(last.id, true);
  } else if (openTabs.length === 0) {
    goPage('dashboard', true);
  }
  renderTabs();
}

function renderTabs() {
  const bar = document.getElementById('tabBar');
  if (!bar) return;
  bar.innerHTML = openTabs.map(t => {
    const active = t.id === currentPage;
    return `<div class="tab-item${active ? ' active' : ''}" data-tab="${t.id}" onclick="goPage('${t.id}')">
      <span>${t.label}</span>
      <span class="tab-close" onclick="event.stopPropagation(); removeTab('${t.id}')">✕</span>
    </div>`;
  }).join('');
}

/* ===== 面包屑更新 ===== */
function updateBreadcrumb(pageId) {
  const el = document.getElementById('breadcrumbCurrent');
  if (el) el.textContent = PAGE_LABELS[pageId] || pageId;
}

/* ===== Header / Tab 联动折叠 ===== */
function syncLayout() {
  const header = document.getElementById('header');
  const tabBar = document.getElementById('tabBar');
  const main = document.getElementById('mainContent');
  const cls = sidebarCollapsed ? 'expanded' : '';
  if (header) header.classList.toggle('expanded', sidebarCollapsed);
  if (tabBar) tabBar.classList.toggle('expanded', sidebarCollapsed);
  if (main) main.classList.toggle('expanded', sidebarCollapsed);
}

/* ===== 路由 ===== */
function goPage(page, fromTabClose = false) {
  if (page === currentPage && !fromTabClose) return;
  destroyCharts();
  closeModal();
  currentPage = page;
  setSidebarActive(page);
  addTab(page);
  updateBreadcrumb(page);
  syncLayout();
  const pages = {
    dashboard: 'dashboard',
    projects: 'projects',
    catalog: 'catalog',
    usage: 'usage',
    config: 'config',
    bills: 'bills',
    review: 'review',
    backup: 'backup',
  };
  const name = pages[page];
  if (!name) return;
  import('./pages/' + name + '.js')
    .then(m => {
      if (typeof m.render === 'function') m.render();
    })
    .catch(e => {
      console.error('load page ' + name, e);
      showToast('加载页面失败: ' + (e.message || e), 'error');
    });
}

function toggleSidebar() {
  sidebarCollapsed = !sidebarCollapsed;
  const sb = document.getElementById('sidebar');
  sb.classList.toggle('collapsed', sidebarCollapsed);
  const btn = sb.querySelector('.sidebar-toggle');
  if (btn) btn.textContent = sidebarCollapsed ? '▶' : '◀';
  syncLayout();
}

document.addEventListener('DOMContentLoaded', () => {
  goPage('dashboard');
});

window.goPage = goPage;
window.toggleSidebar = toggleSidebar;
window.removeTab = removeTab;
window.closeModal = closeModal;
