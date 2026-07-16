// api.js — fetch 包装器

const BASE = '';

async function apiRequest(method, path, body, opts = {}) {
  const init = { method, headers: opts.headers || {}, ...opts };
  if (body !== undefined && !(body instanceof FormData)) {
    init.headers['Content-Type'] = 'application/json';
    init.body = JSON.stringify(body);
  } else if (body instanceof FormData) {
    init.body = body;
  }
  const r = await fetch(BASE + path, init);
  if (r.status === 204) return null;
  const ct = r.headers.get('Content-Type') || '';
  if (ct.includes('application/json')) {
    const j = await r.json();
    if (!r.ok) {
      const err = new Error(j.error || ('HTTP ' + r.status));
      err.status = r.status;
      err.body = j;
      throw err;
    }
    return j;
  }
  if (!r.ok) throw new Error('HTTP ' + r.status);
  return r;
}

export const apiGet  = (path, opts) => apiRequest('GET', path, undefined, opts);
export const apiPost = (path, body, opts) => apiRequest('POST', path, body, opts);
export const apiPut  = (path, body, opts) => apiRequest('PUT', path, body, opts);
export const apiDel  = (path, opts) => apiRequest('DELETE', path, undefined, opts);

export function apiUpload(path, formData, opts) {
  return apiRequest('POST', path, formData, opts);
}

export async function apiDownload(path, opts) {
  const r = await fetch(BASE + path, opts || {});
  if (!r.ok) throw new Error('HTTP ' + r.status);
  const blob = await r.blob();
  const cd = r.headers.get('Content-Disposition') || '';
  let filename = 'download.bin';
  const m = cd.match(/filename\*=UTF-8''([^;]+)/i);
  if (m) filename = decodeURIComponent(m[1]);
  else {
    const m2 = cd.match(/filename="?([^";]+)"?/i);
    if (m2) filename = m2[1];
  }
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = filename;
  document.body.appendChild(a);
  a.click();
  a.remove();
  URL.revokeObjectURL(url);
}
