// pages/backup.js
import { Backup } from '../db.js';
import { showToast, showModal, closeModal } from '../ui.js';

export async function render() {
  document.getElementById('mainContent').innerHTML = `
  <div class="fade-in">
    <div class="grid grid-cols-2 gap-4">
      <div class="card">
        <h3 style="font-size:16px;font-weight:700;color:#1e3a5f;margin-bottom:16px">💾 数据备份</h3>
        <p style="font-size:13px;color:#6b7280;margin-bottom:16px">将当前所有数据导出为JSON文件，可用于迁移或灾难恢复</p>
        <button class="btn-primary" onclick="doBackup()">📥 导出备份文件</button>
      </div>
      <div class="card">
        <h3 style="font-size:16px;font-weight:700;color:#1e3a5f;margin-bottom:16px">📂 数据恢复</h3>
        <p style="font-size:13px;color:#6b7280;margin-bottom:16px">从备份文件恢复数据，<b style="color:#dc2626">将覆盖当前所有数据</b></p>
        <label class="btn-warning" style="cursor:pointer;display:inline-flex;align-items:center;gap:6px">
          📤 选择备份文件
          <input type="file" accept=".json" style="display:none" onchange="doRestore(event)">
        </label>
      </div>
    </div>
    <div class="card mt-4">
      <h3 style="font-size:16px;font-weight:700;color:#1e3a5f;margin-bottom:16px">🗑️ 清空数据</h3>
      <p style="font-size:13px;color:#6b7280;margin-bottom:16px">删除所有数据并重置为初始状态，此操作不可撤销</p>
      <button class="btn-danger" onclick="doReset()">确认清空所有数据</button>
    </div>
  </div>`;
}

window.doBackup = async function() {
  try {
    await Backup.export();
    showToast('备份文件已下载');
  } catch (e) {
    showToast('备份失败: ' + e.message, 'error');
  }
};

window.doRestore = async function(e) {
  const file = e.target.files[0];
  if (!file) return;
  if (!confirm('恢复数据将覆盖当前所有内容，确认继续？')) {
    e.target.value = '';
    return;
  }
  try {
    const text = await file.text();
    const data = JSON.parse(text);
    if (!data.projects || !data.catalogs) throw new Error('格式错误：缺少 projects 或 catalogs 字段');
    await Backup.import(data);
    showToast('数据恢复成功');
    e.target.value = '';
    window.goPage('dashboard');
  } catch (err) {
    showToast('文件格式无效：' + err.message, 'error');
    e.target.value = '';
  }
};

window.doReset = async function() {
  if (!confirm('⚠️ 确认清空所有数据？此操作不可撤销！')) return;
  if (!confirm('二次确认：真的要删除所有数据吗？')) return;
  try {
    await Backup.reset();
    showToast('数据已重置', 'warning');
    window.goPage('dashboard');
  } catch (e) {
    showToast('重置失败: ' + e.message, 'error');
  }
};

window.closeModal = closeModal;
