const API = '/api';

function getToken() {
  return localStorage.getItem('token');
}

function getUser() {
  const raw = localStorage.getItem('user');
  return raw ? JSON.parse(raw) : null;
}

function setAuth(token, user) {
  localStorage.setItem('token', token);
  localStorage.setItem('user', JSON.stringify(user));
}

function clearAuth() {
  localStorage.removeItem('token');
  localStorage.removeItem('user');
}

function requireAuth() {
  if (!getToken()) {
    window.location.href = '/login';
    return false;
  }
  return true;
}

function logout() {
  clearAuth();
  window.location.href = '/login';
}

async function api(path, options = {}) {
  const headers = { 'Content-Type': 'application/json', ...options.headers };
  const token = getToken();
  if (token) headers['Authorization'] = `Bearer ${token}`;

  const res = await fetch(API + path, { ...options, headers });

  if (res.status === 401) {
    clearAuth();
    window.location.href = '/login';
    throw new Error('未授权');
  }

  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error || '请求失败');
  return data;
}

function showToast(message, type = 'success') {
  const toast = document.createElement('div');
  toast.className = `toast ${type}`;
  toast.textContent = message;
  document.body.appendChild(toast);
  setTimeout(() => toast.remove(), 3000);
}

function formatDate(dateStr) {
  if (!dateStr) return '-';
  const d = new Date(dateStr);
  return d.toLocaleDateString('zh-CN');
}

function statusBadge(status) {
  const map = {
    active: ['在住', 'badge-success'],
    checked_out: ['已退房', 'badge-info'],
    pending: ['待处理', 'badge-warning'],
    processing: ['处理中', 'badge-info'],
    completed: ['已完成', 'badge-success'],
  };
  const [text, cls] = map[status] || [status, 'badge-info'];
  return `<span class="badge ${cls}">${text}</span>`;
}

function openModal(id) {
  document.getElementById(id).classList.add('show');
}

function closeModal(id) {
  document.getElementById(id).classList.remove('show');
}

function initLayout(pageTitle, activeNav) {
  if (!requireAuth()) return;

  const user = getUser();
  const usernameEl = document.getElementById('username');
  if (usernameEl && user) usernameEl.textContent = user.username;

  const titleEl = document.getElementById('page-title');
  if (titleEl) titleEl.textContent = pageTitle;

  document.querySelectorAll('.nav-link').forEach(link => {
    if (link.dataset.nav === activeNav) link.classList.add('active');
  });

  const logoutBtn = document.getElementById('logout-btn');
  if (logoutBtn) logoutBtn.addEventListener('click', logout);
}

function renderSidebar() {
  return `
    <aside class="sidebar">
      <div class="sidebar-brand">
        <h2>宿舍管理系统</h2>
        <span>Dormitory Management</span>
      </div>
      <nav>
        <a href="/dashboard" class="nav-link" data-nav="dashboard">仪表盘</a>
        <a href="/students" class="nav-link" data-nav="students">学生管理</a>
        <a href="/buildings" class="nav-link" data-nav="buildings">楼栋管理</a>
        <a href="/rooms" class="nav-link" data-nav="rooms">房间管理</a>
        <a href="/allocations" class="nav-link" data-nav="allocations">入住管理</a>
        <a href="/repairs" class="nav-link" data-nav="repairs">报修管理</a>
      </nav>
    </aside>
  `;
}

document.addEventListener('DOMContentLoaded', () => {
  const layoutEl = document.getElementById('app-layout');
  if (layoutEl) {
    layoutEl.insertAdjacentHTML('afterbegin', renderSidebar());
  }
});
