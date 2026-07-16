// util.js — 资源计算 + 格式化器

export function calcResources(usage, catalog, projectId, subProjectId) {
  let cpu = 0, mem = 0, ssd = 0, sata = 0;
  const list = (usage || []).filter(u => u.projectId === projectId && u.subProjectId === subProjectId);
  list.forEach(u => {
    const svc = (catalog || []).find(c => c.id === u.serviceId);
    if (!svc) return;
    if (svc.category === '计算' && svc.cpu && !svc.storageType) {
      cpu += u.quantity * svc.cpu;
      mem += u.quantity * svc.mem;
    } else {
      if (svc.cpu) cpu += u.quantity * svc.cpu;
      if (svc.mem) mem += u.quantity * svc.mem;
    }
    if (svc.storageType === 'ssd') ssd += u.quantity;
    if (svc.storageType === 'sata') sata += u.quantity;
  });
  return { cpu, mem, ssd, sata };
}

export function fmtMoney(v) {
  v = Number(v) || 0;
  return v.toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
}

export function fmtDate(t) {
  if (!t) return '';
  const d = new Date(t);
  if (isNaN(d.getTime())) return String(t);
  return d.toLocaleString('zh-CN', { hour12: false });
}
