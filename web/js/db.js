// db.js — 按实体分类的 REST 客户端（替代旧 DB blob 对象）
import { apiGet, apiPost, apiPut, apiDel, apiUpload, apiDownload } from './api.js';

export const Projects = {
  list:   () => apiGet('/api/projects'),
  get:    (id) => apiGet('/api/projects/' + id),
  create: (name) => apiPost('/api/projects', { name }),
  update: (id, name) => apiPut('/api/projects/' + id, { name }),
  remove: (id) => apiDel('/api/projects/' + id),
  exportXlsx: (id) => apiDownload('/api/projects/' + id + '/export'),
  createSub: (pid, body) => apiPost('/api/projects/' + pid + '/sub-projects', body),
  updateSub: (id, body) => apiPut('/api/sub-projects/' + id, body),
  deleteSub: (id) => apiDel('/api/sub-projects/' + id),
};

export const Catalog = {
  list:   (projectId) => apiGet('/api/catalog?project_id=' + encodeURIComponent(projectId || '')),
  create: (c) => apiPost('/api/catalog', c),
  update: (id, c) => apiPut('/api/catalog/' + id, c),
  remove: (id) => apiDel('/api/catalog/' + id),
  exportXlsx: (projectId) => apiDownload('/api/catalog/export?project_id=' + encodeURIComponent(projectId || '')),
};

export const Configs = {
  list:   (projectId) => apiGet('/api/configs?project_id=' + encodeURIComponent(projectId || '')),
  create: (c) => apiPost('/api/configs', c),
  update: (id, c) => apiPut('/api/configs/' + id, c),
  remove: (id) => apiDel('/api/configs/' + id),
};

export const Usage = {
  list:   (projectId, year, month) => apiGet(`/api/usage?project_id=${encodeURIComponent(projectId||'')}&year=${year||''}&month=${month||''}`),
  upsert: (u) => apiPost('/api/usage', u),
  update: (id, quantity) => apiPut('/api/usage/' + id, { quantity }),
  remove: (id) => apiDel('/api/usage/' + id),
};

export const Bills = {
  list:   (projectId, status, year) => {
    const q = new URLSearchParams();
    if (projectId) q.set('project_id', projectId);
    if (status) q.set('status', status);
    if (year) q.set('year', year);
    return apiGet('/api/bills?' + q.toString());
  },
  get:    (id) => apiGet('/api/bills/' + id),
  generate: (body) => apiPost('/api/bills/generate', body),
  batchGenerate: (body) => apiPost('/api/bills/batch-generate', body),
  setStatus: (id, body) => apiPut('/api/bills/' + id + '/status', body),
  remove:  (id) => apiDel('/api/bills/' + id),
  exportXlsx: (id) => apiDownload('/api/bills/' + id + '/export'),
};

export const Import = {
  catalog: (file, projectId) => {
    const fd = new FormData();
    fd.append('file', file);
    fd.append('project_id', projectId || '');
    return apiUpload('/api/import/catalog', fd);
  },
  usage: (file, projectId, year, month) => {
    const fd = new FormData();
    fd.append('file', file);
    fd.append('project_id', projectId || '');
    fd.append('year', year);
    fd.append('month', month);
    return apiUpload('/api/import/usage', fd);
  },
  govcloud: (fd) => apiUpload('/api/import/govcloud', fd),
};

export const Dashboard = {
  summary: () => apiGet('/api/dashboard/summary'),
  analysis: (projectId, year) => apiGet(`/api/projects/${projectId}/analysis?year=${year||''}`),
};

export const Backup = {
  export: () => apiDownload('/api/backup/export'),
  import: (data) => apiPost('/api/backup/import', data),
  reset:  () => apiPost('/api/backup/reset'),
};
