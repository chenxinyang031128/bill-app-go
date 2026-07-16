// ui.js — toast / modal / charts
let chartInstances = {};

export function showToast(msg, type = 'success') {
  const el = document.createElement('div');
  el.className = 'toast toast-' + type;
  el.textContent = msg;
  document.getElementById('toastContainer').appendChild(el);
  setTimeout(() => {
    el.style.opacity = '0';
    el.style.transform = 'translateX(30px)';
    el.style.transition = 'all .3s';
    setTimeout(() => el.remove(), 300);
  }, 2500);
}

export function showModal(html) {
  const root = document.getElementById('modalRoot');
  // Split content: move last button row into modal-footer
  const footerMatch = html.match(/([\s\S]*?)((?:<div[^>]*flex[^>]*justify-end[^>]*>[\s\S]*?<\/div>\s*)$)/);
  const body = footerMatch ? footerMatch[1] : html;
  const footer = footerMatch ? footerMatch[2] : '';
  root.innerHTML = `<div class="modal-mask" onclick="if(event.target===this)closeModal()">
    <div class="modal-box"><div class="modal-body">${body}</div>${footer ? '<div class="modal-footer">' + footer + '</div>' : ''}</div>
  </div>`;
}

export function closeModal() {
  document.getElementById('modalRoot').innerHTML = '';
}

export function destroyCharts() {
  Object.values(chartInstances).forEach(c => { try { c.destroy(); } catch (e) {} });
  chartInstances = {};
}

export function chart(canvasId, type, data, options = {}) {
  const canvas = document.getElementById(canvasId);
  if (!canvas) return null;
  const inst = new Chart(canvas, { type, data, options });
  chartInstances[canvasId] = inst;
  return inst;
}

export function setSidebarActive(page) {
  document.querySelectorAll('.sidebar-item').forEach(el => {
    el.classList.toggle('active', el.dataset.page === page);
  });
}
