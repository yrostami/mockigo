const API_BASE = '/admin';

const state = {
  endpoints: [],
  editId: null,
  searchTimer: null,
};

const $ = (sel, parent = document) => parent.querySelector(sel);
const $$ = (sel, parent = document) => [...parent.querySelectorAll(sel)];

async function api(path, opts = {}) {
  const res = await fetch(API_BASE + path, {
    headers: { 'Content-Type': 'application/json', ...opts.headers },
    ...opts,
  });
  if (!res.ok) {
    const body = await res.json().catch(() => ({}));
    throw new Error(body.message || `HTTP ${res.status}`);
  }
  return res.status === 204 ? null : res.json();
}

function onSearchInput() {
  clearTimeout(state.searchTimer);
  state.searchTimer = setTimeout(loadEndpoints, 500);
}

async function loadEndpoints() {
  try {
    const path = $('#search-path').value.trim();
    const method = $('#search-method').value;
    const params = new URLSearchParams();
    if (path) params.set('path', path);
    if (method) params.set('method', method);
    const qs = params.toString();
    const data = await api('/search' + (qs ? '?' + qs : ''));
    state.endpoints = data || [];
  } catch {
    state.endpoints = [];
  }
  render();
}

function methodBadge(method) {
  return `<span class="badge badge-${method.toLowerCase()}">${method.toUpperCase()}</span>`;
}

function bodyPreview(item) {
  if (item.request?.body?.content) {
    const text = item.request.body.content;
    return `<div class="body-preview" title="${escapeHtml(text)}">${escapeHtml(text)}</div>`;
  }
  return '<span style="color:#aaa">—</span>';
}

function escapeHtml(str) {
  const d = document.createElement('div');
  d.textContent = str;
  return d.innerHTML;
}

function render() {
  const tbody = $('#endpoint-tbody');
  const empty = $('.empty-state');

  if (state.endpoints.length === 0) {
    tbody.innerHTML = '';
    empty.style.display = 'block';
    return;
  }

  empty.style.display = 'none';
  tbody.innerHTML = state.endpoints.map(item => `
    <tr>
      <td><code>${escapeHtml(item.path)}</code></td>
      <td>${methodBadge(item.method)}</td>
      <td>${bodyPreview(item)}</td>
      <td>${item.response?.status ?? '-'}</td>
      <td>
        <div class="actions-cell">
          <button class="btn-secondary btn-sm" onclick="openEditModal('${item.id}')">Edit</button>
          <button class="btn-danger btn-sm" onclick="deleteEndpoint('${item.id}')">Delete</button>
        </div>
      </td>
    </tr>
  `).join('');
}

function openModal(id) {
  $(`#${id}`).classList.add('open');
}

function closeModal(id) {
  $(`#${id}`).classList.remove('open');
}

function openAddModal() {
  state.editId = null;
  $('#add-modal-title').textContent = 'New Mock Endpoint';
  $('#add-form').reset();
  $('#add-form [name="status"]').value = '200';
  initHeaderControls('add', null, null);
  initFormBodyRows('add', '');
  toggleBodyType('add');
  openModal('add-modal');
}

async function openEditModal(id) {
  const item = state.endpoints.find(e => e.id === id);
  if (!item) return;
  state.editId = id;
  $('#edit-modal-title').textContent = 'Edit Mock Endpoint';
  $('#edit-form').reset();
  $('#edit-form [name="path"]').value = item.path;
  $('#edit-form [name="method"]').value = item.method;
  $('#edit-form [name="status"]').value = item.response?.status ?? 200;
  $('#edit-form [name="responseBody"]').value = item.response?.body ?? '';
  initHeaderControls('edit', item.request?.headers, item.response?.headers);
  if (item.request?.body) {
    $('#edit-form [name="bodyType"]').value = item.request.body.type;
    if (item.request.body.type === 'form-urlencoded') {
      initFormBodyRows('edit', item.request.body.content);
    } else {
      $('#edit-form [name="requestBody"]').value = item.request.body.content;
    }
    $('#edit-form [name="matchExact"]').checked = item.request.body.matchesExact;
  } else {
    $('#edit-form [name="bodyType"]').value = 'none';
  }
  toggleBodyType('edit');
  openModal('edit-modal');
}

function getFormData(prefix) {
  const form = $(`#${prefix}-form`);
  const data = {
    path: form.path.value.trim(),
    method: form.method.value,
    response: {
      status: parseInt(form.status.value, 10) || 200,
      headers: collectHeaders(prefix, 'response'),
      body: form.responseBody.value,
    },
    request: {
      headers: collectHeaders(prefix, 'request'),
    },
  };
  if (form.bodyType.value !== 'none') {
    const isForm = form.bodyType.value === 'form-urlencoded';
    data.request.body = {
      type: form.bodyType.value,
      content: isForm ? collectFormBody(prefix) : form.requestBody.value,
      matchesExact: form.matchExact.checked,
    };
  }
  return data;
}

function collectFormBody(prefix) {
  const rows = $$(`#${prefix}-form-body-rows .header-row`);
  const params = new URLSearchParams();
  rows.forEach(row => {
    const key = row.querySelector('.header-key').value.trim();
    const val = row.querySelector('.header-value').value.trim();
    if (key) params.append(key, val);
  });
  return params.toString();
}

function initHeaderControls(prefix, reqHeaders, resHeaders) {
  renderHeaderRows(prefix, 'request', reqHeaders, true);
  renderHeaderRows(prefix, 'response', resHeaders ?? { 'Content-Type': ['application/json'] }, true);
}

function renderHeaderRows(prefix, kind, headers, clearFirst) {
  const container = $(`#${prefix}-${kind}-headers`);
  if (clearFirst) container.innerHTML = '';
  const entries = headers ? Object.entries(headers).flatMap(([k, vals]) => vals.map(v => [k, v])) : [];
  if (entries.length === 0) entries.push(['', '']);
  entries.forEach(([key, val]) => addHeaderRow(prefix, kind, key, val));
}

function addHeaderRow(prefix, kind, key, val) {
  const container = $(`#${prefix}-${kind}-headers`);
  const row = document.createElement('div');
  row.className = 'header-row';
  row.innerHTML = `
    <input class="header-key" type="text" placeholder="Key" value="${escapeHtml(key)}">
    <input class="header-value" type="text" placeholder="Value" value="${escapeHtml(val)}">
    <button type="button" class="btn-sm btn-danger" onclick="this.parentElement.remove()">X</button>
  `;
  container.appendChild(row);
}

function initFormBodyRows(prefix, content) {
  const container = $(`#${prefix}-form-body-rows`);
  container.innerHTML = '';
  const params = new URLSearchParams(content || '');
  let hasEntries = false;
  for (const [key, val] of params.entries()) {
    addFormBodyRow(prefix, key, val);
    hasEntries = true;
  }
  if (!hasEntries) addFormBodyRow(prefix, '', '');
}

function addFormBodyRow(prefix, key, val) {
  const container = $(`#${prefix}-form-body-rows`);
  const row = document.createElement('div');
  row.className = 'header-row';
  row.innerHTML = `
    <input class="header-key" type="text" placeholder="Key" value="${escapeHtml(key)}">
    <input class="header-value" type="text" placeholder="Value" value="${escapeHtml(val)}">
    <button type="button" class="btn-sm btn-danger" onclick="this.parentElement.remove()">X</button>
  `;
  container.appendChild(row);
}

function collectHeaders(prefix, kind) {
  const rows = $$(`#${prefix}-${kind}-headers .header-row`);
  const headers = {};
  rows.forEach(row => {
    const key = row.querySelector('.header-key').value.trim();
    const val = row.querySelector('.header-value').value.trim();
    if (!key) return;
    if (!headers[key]) headers[key] = [];
    headers[key].push(val);
  });
  return headers;
}

function toggleBodyType(prefix) {
  const form = $(`#${prefix}-form`);
  const val = form.bodyType.value;
  const textBody = $(`#${prefix}-body-content`);
  const formBody = $(`#${prefix}-form-body-content`);
  textBody.style.display = val === 'form-urlencoded' ? 'none' : (val === 'none' ? 'none' : 'block');
  formBody.style.display = val === 'form-urlencoded' ? 'block' : 'none';
  $(`#${prefix}-match-exact`).style.display = val === 'none' ? 'none' : 'block';
}

async function saveAdd() {
  try {
    const data = getFormData('add');
    if (!data.path) { alert('Path is required'); return; }
    await api('/add', {
      method: 'POST',
      body: JSON.stringify(data),
    });
    closeModal('add-modal');
    await loadEndpoints();
  } catch (e) {
    alert('Error: ' + e.message);
  }
}

async function saveEdit() {
  try {
    const data = getFormData('edit');
    if (!data.path) { alert('Path is required'); return; }
    await api(`/update/${state.editId}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    });
    closeModal('edit-modal');
    state.editId = null;
    await loadEndpoints();
  } catch (e) {
    alert('Error: ' + e.message);
  }
}

async function deleteEndpoint(id) {
  if (!confirm('Delete this mock endpoint?')) return;
  try {
    await api(`/delete/${id}`, { method: 'DELETE' });
    await loadEndpoints();
  } catch (e) {
    alert('Error: ' + e.message);
  }
}

// Expose functions to global scope for inline onclick handlers
window.openAddModal = openAddModal;
window.openEditModal = openEditModal;
window.saveAdd = saveAdd;
window.saveEdit = saveEdit;
window.deleteEndpoint = deleteEndpoint;
window.closeAdd = () => closeModal('add-modal');
window.closeEdit = () => { state.editId = null; closeModal('edit-modal'); };
window.toggleBodyType = toggleBodyType;
window.addHeaderRow = addHeaderRow;
window.addFormBodyRow = addFormBodyRow;

document.addEventListener('DOMContentLoaded', loadEndpoints);