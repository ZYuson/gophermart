/**
 * TodoList 页面逻辑
 * 纯原生 JavaScript，无框架、无构建步骤。
 */

import { api, ApiError } from './api.js';

/* ============================== 基础工具 ============================== */

const $ = (selector, root = document) => root.querySelector(selector);
const $$ = (selector, root = document) => Array.from(root.querySelectorAll(selector));

const state = {
  user: null,
  authTab: 'login',
  view: 'todos',
  filters: { status: 'all', keyword: '', sort: 'created_desc', page: 1, pageSize: 10 },
  list: { items: [], total: 0, page: 1, pageSize: 10 },
  editing: null,
};

let listRequestId = 0;
let searchTimer = 0;
let suppressExpiredEvent = false;

function escapeHtml(value) {
  return String(value ?? '')
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
    .replaceAll("'", '&#39;');
}

function firstChar(value) {
  const chars = Array.from(String(value ?? '').trim());
  return chars[0] || '?';
}

function formatDateTime(iso) {
  if (!iso) return '未设置';
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return '—';
  return new Intl.DateTimeFormat('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  }).format(date);
}

function isoToLocalInput(iso) {
  if (!iso) return '';
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return '';
  const pad = (n) => String(n).padStart(2, '0');
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`;
}

function localInputToIso(value) {
  if (!value) return '';
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return '';
  return date.toISOString().replace(/\.\d{3}Z$/, 'Z');
}

function isOverdue(todo) {
  if (!todo.due_at || todo.completed) return false;
  const time = new Date(todo.due_at).getTime();
  return !Number.isNaN(time) && time < Date.now();
}

function toast(message, type = 'info') {
  const root = $('#toast-root');
  if (!root) return;
  const item = document.createElement('div');
  item.className = `toast is-${type}`;
  item.setAttribute('role', 'status');
  item.textContent = message;
  root.append(item);

  const dismiss = () => {
    if (!item.isConnected) return;
    item.classList.add('is-leaving');
    setTimeout(() => item.remove(), 200);
  };
  item.addEventListener('click', dismiss);
  setTimeout(dismiss, 4200);
}

function showAlert(element, message) {
  if (!element) return;
  element.textContent = message;
  element.hidden = false;
}

function clearAlert(element) {
  if (!element) return;
  element.textContent = '';
  element.hidden = true;
}

async function withBusy(button, busyText, task) {
  if (!button) return task();
  const originalText = button.textContent;
  button.disabled = true;
  button.textContent = busyText;
  try {
    return await task();
  } finally {
    button.disabled = false;
    button.textContent = originalText;
  }
}

/* ============================== 主题 ============================== */

const THEME_KEY = 'todolist-theme';
const themeMedia = window.matchMedia('(prefers-color-scheme: dark)');

function savedTheme() {
  try {
    const value = localStorage.getItem(THEME_KEY);
    return value === 'dark' || value === 'light' ? value : null;
  } catch {
    return null;
  }
}

function currentTheme() {
  return document.documentElement.dataset.theme === 'dark' ? 'dark' : 'light';
}

function applyTheme(theme, { persist = true } = {}) {
  const next = theme === 'dark' ? 'dark' : 'light';
  document.documentElement.dataset.theme = next;
  if (persist) {
    try {
      localStorage.setItem(THEME_KEY, next);
    } catch {
      // 隐私模式下 localStorage 可能不可用，忽略即可
    }
  }
  updateThemeButtons();
}

function updateThemeButtons() {
  const dark = currentTheme() === 'dark';
  $$('.theme-toggle').forEach((button) => {
    const label = dark ? '切换到浅色模式' : '切换到深色模式';
    button.setAttribute('aria-label', label);
    button.setAttribute('aria-pressed', String(dark));
    button.title = label;
  });
}

function toggleTheme() {
  applyTheme(currentTheme() === 'dark' ? 'light' : 'dark');
}

// 用户没手动选过主题时，跟随系统设置变化
themeMedia.addEventListener?.('change', (event) => {
  if (savedTheme()) return;
  applyTheme(event.matches ? 'dark' : 'light', { persist: false });
});

/* ============================== 弹窗 ============================== */

function openModal(id) {
  const modal = document.getElementById(id);
  if (!modal) return;
  modal.hidden = false;
  document.body.style.overflow = 'hidden';
}

function closeModal(id) {
  const modal = document.getElementById(id);
  if (!modal) return;
  modal.hidden = true;
  if ($('#todo-modal')?.hidden !== false && $('#confirm-modal')?.hidden !== false) {
    document.body.style.overflow = '';
  }
}

function confirmDialog({ title, message, okText = '确定', danger = false }) {
  return new Promise((resolve) => {
    const modal = $('#confirm-modal');
    const okButton = $('#confirm-ok');
    const cancelButton = $('#confirm-cancel');

    $('#confirm-title').textContent = title;
    $('#confirm-message').textContent = message;
    okButton.textContent = okText;
    okButton.classList.toggle('btn-danger', danger);
    okButton.classList.toggle('btn-primary', !danger);

    const finish = (value) => {
      modal.hidden = true;
      document.body.style.overflow = '';
      okButton.removeEventListener('click', onOk);
      cancelButton.removeEventListener('click', onCancel);
      modal.removeEventListener('click', onBackdrop);
      document.removeEventListener('keydown', onKey);
      resolve(value);
    };
    const onOk = () => finish(true);
    const onCancel = () => finish(false);
    const onBackdrop = (event) => {
      if (event.target === modal) finish(false);
    };
    const onKey = (event) => {
      if (event.key === 'Escape') finish(false);
    };

    okButton.addEventListener('click', onOk);
    cancelButton.addEventListener('click', onCancel);
    modal.addEventListener('click', onBackdrop);
    document.addEventListener('keydown', onKey);

    openModal('confirm-modal');
    okButton.focus();
  });
}

/* ============================== 登录 / 注册 ============================== */

function showAuth(tab = 'login', message = '') {
  state.user = null;
  $('#app-screen').hidden = true;
  $('#auth-screen').hidden = false;
  $('#boot-screen').hidden = true;
  switchAuthTab(tab);
  if (message) {
    const alert = tab === 'register' ? $('#register-alert') : $('#login-alert');
    showAlert(alert, message);
  }
}

function switchAuthTab(tab) {
  state.authTab = tab === 'register' ? 'register' : 'login';
  const isLogin = state.authTab === 'login';

  $('#tab-login').classList.toggle('is-active', isLogin);
  $('#tab-register').classList.toggle('is-active', !isLogin);
  $('#tab-login').setAttribute('aria-selected', String(isLogin));
  $('#tab-register').setAttribute('aria-selected', String(!isLogin));
  $('#login-form').hidden = !isLogin;
  $('#register-form').hidden = isLogin;

  clearAlert($('#login-alert'));
  clearAlert($('#register-alert'));

  const target = isLogin ? $('#login-email') : $('#register-nickname');
  if (target) setTimeout(() => target.focus({ preventScroll: true }), 30);
}

function enterApp(user) {
  state.user = user;
  state.view = 'todos';
  state.filters = { status: 'all', keyword: '', sort: 'created_desc', page: 1, pageSize: 10 };
  state.list = { items: [], total: 0, page: 1, pageSize: 10 };

  $('#search-input').value = '';
  $('#sort-select').value = 'created_desc';
  $('#page-size').value = '10';
  syncFiltersUI();
  $('#todo-list').innerHTML = '';
  $('#todo-empty').hidden = true;
  $('#pager').hidden = true;
  [['#stat-all'], ['#stat-active'], ['#stat-completed']].forEach(([sel]) => {
    const el = $(sel);
    if (el) el.textContent = '–';
  });

  renderUserChip();
  $('#auth-screen').hidden = true;
  $('#app-screen').hidden = false;
  $('#boot-screen').hidden = true;
  switchView('todos');
}

function leaveApp() {
  state.user = null;
  state.list = { items: [], total: 0, page: 1, pageSize: 10 };
  $('#app-screen').hidden = true;
  $('#auth-screen').hidden = false;
  ['todo-modal', 'confirm-modal'].forEach((id) => {
    const modal = document.getElementById(id);
    if (modal) modal.hidden = true;
  });
  document.body.style.overflow = '';
}

function renderUserChip() {
  const user = state.user;
  if (!user) return;
  $('#user-avatar').textContent = firstChar(user.nickname);
  $('#user-name').textContent = user.nickname;
  $('#user-email').textContent = user.email;
}

function handleSessionExpired() {
  if (suppressExpiredEvent || !state.user) return;
  suppressExpiredEvent = true;
  leaveApp();
  showAuth('login', '登录已失效，请重新登录');
  toast('登录已失效，请重新登录', 'error');
  suppressExpiredEvent = false;
}

function handleLogin(event) {
  event.preventDefault();
  const alert = $('#login-alert');
  clearAlert(alert);

  const email = $('#login-email').value.trim();
  const password = $('#login-password').value;
  if (!email || !password) {
    showAlert(alert, '请输入邮箱和密码');
    return;
  }

  withBusy($('#login-form button[type="submit"]'), '登录中…', async () => {
    const data = await api.login({ email, password });
    $('#login-password').value = '';
    enterApp(data.user);
    toast(`欢迎回来，${data.user.nickname}`, 'success');
  }).catch((err) => {
    showAlert(alert, err.message || '登录失败，请重试');
  });
}

function handleRegister(event) {
  event.preventDefault();
  const alert = $('#register-alert');
  clearAlert(alert);

  const nickname = $('#register-nickname').value.trim();
  const email = $('#register-email').value.trim();
  const password = $('#register-password').value;
  const confirm = $('#register-confirm').value;

  if (!nickname || Array.from(nickname).length > 64) {
    showAlert(alert, '昵称长度需要在 1~64 个字符之间');
    return;
  }
  if (!email) {
    showAlert(alert, '请输入邮箱');
    return;
  }
  if (password.length < 8 || password.length > 72) {
    showAlert(alert, '密码长度需要在 8~72 位之间');
    return;
  }
  if (password !== confirm) {
    showAlert(alert, '两次输入的密码不一致');
    return;
  }

  withBusy($('#register-form button[type="submit"]'), '注册中…', async () => {
    await api.register({ email, password, nickname });
    $('#register-password').value = '';
    $('#register-confirm').value = '';
    $('#register-nickname').value = '';
    $('#login-email').value = email;
    switchAuthTab('login');
    toast('注册成功，请使用新账号登录', 'success');
    setTimeout(() => $('#login-password').focus({ preventScroll: true }), 60);
  }).catch((err) => {
    showAlert(alert, err.message || '注册失败，请重试');
  });
}

async function handleLogout() {
  suppressExpiredEvent = true;
  try {
    await api.logout();
  } catch {
    // 退出时无论后端是否成功，都回到登录页
  } finally {
    suppressExpiredEvent = false;
    leaveApp();
    showAuth('login');
    toast('已退出登录');
  }
}

/* ============================== 视图切换 ============================== */

function switchView(view) {
  state.view = view;
  $$('.nav-btn').forEach((button) => {
    button.classList.toggle('is-active', button.dataset.view === view);
  });
  $$('.view').forEach((section) => {
    section.hidden = section.id !== `view-${view}`;
  });

  if (view === 'todos') {
    loadTodos();
  } else if (view === 'profile') {
    fillProfile();
  } else if (view === 'password') {
    resetPasswordForm();
  }
  window.scrollTo({ top: 0, behavior: 'smooth' });
}

/* ============================== 待办列表 ============================== */

function setListLoading() {
  $('#todo-empty').hidden = true;
  $('#pager').hidden = true;
  $('#todo-list').innerHTML = Array.from({ length: 3 }, () => '<div class="skeleton"></div>').join('');
}

function setListError(message) {
  $('#todo-empty').hidden = true;
  $('#pager').hidden = true;
  const box = document.createElement('div');
  box.className = 'list-state is-error';
  box.textContent = `加载失败：${message}`;
  $('#todo-list').replaceChildren(box);
}

function syncFiltersUI() {
  const status = state.filters.status;
  $$('.seg').forEach((button) => button.classList.toggle('is-active', button.dataset.status === status));
  $$('.stat').forEach((button) => button.classList.toggle('is-active', button.dataset.status === status));
  $('#sort-select').value = state.filters.sort;
  $('#page-size').value = String(state.filters.pageSize);
}

function setStatus(status) {
  if (state.filters.status === status && state.filters.page === 1) return;
  state.filters.status = status;
  state.filters.page = 1;
  syncFiltersUI();
  loadTodos();
}

async function loadTodos() {
  if (!state.user) return;
  const requestId = ++listRequestId;
  const filters = state.filters;

  setListLoading();
  try {
    const data = await api.listTodos({
      status: filters.status,
      keyword: filters.keyword.trim(),
      sort: filters.sort,
      page: filters.page,
      page_size: filters.pageSize,
    });
    if (requestId !== listRequestId) return;

    const items = Array.isArray(data?.items) ? data.items : [];
    state.list = {
      items,
      total: Number(data?.total) || 0,
      page: Number(data?.page) || filters.page,
      pageSize: Number(data?.page_size) || filters.pageSize,
    };

    const totalPages = Math.max(1, Math.ceil(state.list.total / state.list.pageSize));
    if (filters.page > totalPages) {
      filters.page = totalPages;
      return loadTodos();
    }

    renderTodos();
    loadStats();
  } catch (err) {
    if (requestId !== listRequestId) return;
    if (err instanceof ApiError && err.status === 401) return;
    setListError(err.message || '未知错误');
  }
}

async function loadStats() {
  const jobs = ['all', 'active', 'completed'].map((status) =>
    api
      .listTodos({ status, page: 1, page_size: 1 })
      .then((data) => ({ status, total: Number(data?.total) || 0 }))
      .catch(() => null),
  );
  const results = await Promise.all(jobs);
  results.forEach((result) => {
    if (!result) return;
    const el = $(`#stat-${result.status}`);
    if (el) el.textContent = String(result.total);
  });
}

function renderTodos() {
  const listElement = $('#todo-list');
  const emptyElement = $('#todo-empty');
  const items = state.list.items;

  if (items.length === 0) {
    listElement.innerHTML = '';
    emptyElement.hidden = false;
    renderEmptyCopy();
    updatePager();
    return;
  }

  emptyElement.hidden = true;
  listElement.innerHTML = items.map(renderTodoItem).join('');
  updatePager();
}

function renderEmptyCopy() {
  const title = $('#empty-title');
  const desc = $('#empty-desc');
  if (state.filters.keyword.trim()) {
    title.textContent = '没有匹配的待办';
    desc.textContent = `没有找到包含「${state.filters.keyword.trim()}」的待办，换个关键词试试。`;
    return;
  }
  if (state.filters.status === 'active') {
    title.textContent = '没有进行中的待办';
    desc.textContent = '所有待办都完成了，点击右上角新建一条吧。';
    return;
  }
  if (state.filters.status === 'completed') {
    title.textContent = '还没有已完成的待办';
    desc.textContent = '勾选待办左侧的复选框即可标记完成。';
    return;
  }
  title.textContent = '还没有待办';
  desc.textContent = '点击右上角「新建待办」开始记录第一件事。';
}

function renderTodoItem(todo) {
  const overdue = isOverdue(todo);
  const dueText = todo.due_at
    ? `<span class="${overdue ? 'overdue-text' : ''}">截止 ${escapeHtml(formatDateTime(todo.due_at))}${overdue ? ' · 已逾期' : ''}</span>`
    : '<span>无截止时间</span>';

  const badges = [];
  if (todo.completed) badges.push('<span class="badge badge-done">已完成</span>');
  if (overdue) badges.push('<span class="badge badge-overdue">已逾期</span>');

  return `
    <article class="todo${todo.completed ? ' is-completed' : ''}" data-id="${todo.id}">
      <label class="todo-check" title="${todo.completed ? '标记为未完成' : '标记为已完成'}">
        <input type="checkbox" data-action="toggle" ${todo.completed ? 'checked' : ''} aria-label="${todo.completed ? '标记为未完成' : '标记为已完成'}">
      </label>
      <div class="todo-body">
        <div class="todo-title-row">
          <h3 class="todo-title">${escapeHtml(todo.title)}</h3>
          ${badges.join('')}
        </div>
        ${todo.content ? `<p class="todo-content">${escapeHtml(todo.content)}</p>` : ''}
        <div class="todo-meta">
          ${dueText}
          <span>创建 ${escapeHtml(formatDateTime(todo.created_at))}</span>
          <span>#${todo.id}</span>
        </div>
      </div>
      <div class="todo-actions">
        <button class="btn" type="button" data-action="edit">编辑</button>
        <button class="btn" type="button" data-action="delete">删除</button>
      </div>
    </article>
  `;
}

function updatePager() {
  const pager = $('#pager');
  const total = state.list.total;
  if (total === 0) {
    pager.hidden = true;
    return;
  }
  const totalPages = Math.max(1, Math.ceil(total / state.list.pageSize));
  pager.hidden = false;
  $('#pager-info').textContent = `共 ${total} 条 · 第 ${state.list.page} / ${totalPages} 页`;
  $('#prev-page').disabled = state.list.page <= 1;
  $('#next-page').disabled = state.list.page >= totalPages;
  $('#page-size').value = String(state.filters.pageSize);
}

/* ============================== 待办操作 ============================== */

function openTodoModal(todo) {
  state.editing = todo || null;
  clearAlert($('#todo-alert'));

  $('#todo-modal-title').textContent = todo ? '编辑待办' : '新建待办';
  $('#todo-submit').textContent = todo ? '保存修改' : '创建待办';
  $('#todo-mode-hint').textContent = todo ? `正在编辑 #${todo.id}` : '标题必填，其余可选';
  $('#todo-title').value = todo ? todo.title : '';
  $('#todo-content').value = todo ? todo.content : '';
  $('#todo-due').value = todo ? isoToLocalInput(todo.due_at) : '';

  openModal('todo-modal');
  setTimeout(() => $('#todo-title').focus({ preventScroll: true }), 30);
}

async function handleTodoSubmit(event) {
  event.preventDefault();
  const alert = $('#todo-alert');
  clearAlert(alert);

  const title = $('#todo-title').value.trim();
  const content = $('#todo-content').value;
  const dueAt = localInputToIso($('#todo-due').value);

  if (!title) {
    showAlert(alert, '标题不能为空');
    return;
  }
  if (Array.from(title).length > 255) {
    showAlert(alert, '标题长度需要在 1~255 个字符之间');
    return;
  }

  try {
    await withBusy($('#todo-submit'), '保存中…', async () => {
      if (state.editing) {
        await api.updateTodo(state.editing.id, {
          title,
          content,
          completed: state.editing.completed,
          due_at: dueAt,
        });
        toast('待办已更新', 'success');
      } else {
        await api.createTodo({ title, content, due_at: dueAt });
        toast('待办已创建', 'success');
        state.filters.page = 1;
      }
    });
    closeModal('todo-modal');
    state.editing = null;
    loadTodos();
  } catch (err) {
    if (err instanceof ApiError && err.status === 401) return;
    showAlert(alert, err.message || '保存失败，请重试');
  }
}

async function toggleTodo(id, completed) {
  const todo = state.list.items.find((item) => String(item.id) === String(id));
  if (!todo) return;
  const checkbox = document.querySelector(`.todo[data-id="${id}"] input[data-action="toggle"]`);
  if (checkbox) checkbox.disabled = true;

  try {
    await api.updateTodo(todo.id, {
      title: todo.title,
      content: todo.content,
      completed,
      due_at: todo.due_at || '',
    });
    toast(completed ? '已标记为完成' : '已标记为未完成', 'success');
    loadTodos();
  } catch (err) {
    if (checkbox) checkbox.checked = !completed;
    if (!(err instanceof ApiError && err.status === 401)) {
      toast(err.message || '操作失败，请重试', 'error');
    }
  } finally {
    if (checkbox) checkbox.disabled = false;
  }
}

async function removeTodo(id) {
  const todo = state.list.items.find((item) => String(item.id) === String(id));
  if (!todo) return;

  const confirmed = await confirmDialog({
    title: '删除待办',
    message: `确定要删除「${todo.title}」吗？删除后无法恢复。`,
    okText: '删除',
    danger: true,
  });
  if (!confirmed) return;

  try {
    await api.deleteTodo(todo.id);
    toast('待办已删除', 'success');
    loadTodos();
  } catch (err) {
    if (!(err instanceof ApiError && err.status === 401)) {
      toast(err.message || '删除失败，请重试', 'error');
    }
  }
}

/* ============================== 个人资料 ============================== */

function fillProfile() {
  const user = state.user;
  if (!user) return;
  $('#profile-avatar').textContent = firstChar(user.nickname);
  $('#profile-name').textContent = user.nickname;
  $('#profile-email-text').textContent = user.email;
  $('#profile-nickname').value = user.nickname;
  $('#profile-email').value = user.email;
  $('#profile-id').textContent = user.id;
  clearAlert($('#profile-alert'));
}

async function handleProfileSubmit(event) {
  event.preventDefault();
  const alert = $('#profile-alert');
  clearAlert(alert);

  const nickname = $('#profile-nickname').value.trim();
  const email = $('#profile-email').value.trim();

  if (!nickname || Array.from(nickname).length > 64) {
    showAlert(alert, '昵称长度需要在 1~64 个字符之间');
    return;
  }
  if (!email) {
    showAlert(alert, '邮箱不能为空');
    return;
  }

  try {
    const updated = await withBusy($('#profile-form button[type="submit"]'), '保存中…', () =>
      api.updateMe({ nickname, email }),
    );
    state.user = { ...state.user, ...updated };
    renderUserChip();
    fillProfile();
    toast('个人资料已保存', 'success');
  } catch (err) {
    if (err instanceof ApiError && err.status === 401) return;
    showAlert(alert, err.message || '保存失败，请重试');
  }
}

/* ============================== 修改密码 ============================== */

function resetPasswordForm() {
  $('#old-password').value = '';
  $('#new-password').value = '';
  $('#confirm-password').value = '';
  clearAlert($('#password-alert'));
}

async function handlePasswordSubmit(event) {
  event.preventDefault();
  const alert = $('#password-alert');
  clearAlert(alert);

  const oldPassword = $('#old-password').value;
  const newPassword = $('#new-password').value;
  const confirmPassword = $('#confirm-password').value;

  if (!oldPassword) {
    showAlert(alert, '请输入原密码');
    return;
  }
  if (newPassword.length < 8 || newPassword.length > 72) {
    showAlert(alert, '新密码长度需要在 8~72 位之间');
    return;
  }
  if (newPassword !== confirmPassword) {
    showAlert(alert, '两次输入的新密码不一致');
    return;
  }

  try {
    await withBusy($('#password-form button[type="submit"]'), '提交中…', () =>
      api.changePassword({ old_password: oldPassword, new_password: newPassword }),
    );
    resetPasswordForm();
    leaveApp();
    showAuth('login', '密码已修改，请使用新密码重新登录');
    toast('密码已修改，请重新登录', 'success');
  } catch (err) {
    if (err instanceof ApiError && err.status === 401) return;
    showAlert(alert, err.message || '修改失败，请重试');
  }
}

/* ============================== 事件绑定 ============================== */

function bindEvents() {
  // 登录 / 注册切换
  $('#tab-login').addEventListener('click', () => switchAuthTab('login'));
  $('#tab-register').addEventListener('click', () => switchAuthTab('register'));
  $$('[data-auth-tab]').forEach((button) => {
    button.addEventListener('click', () => switchAuthTab(button.dataset.authTab));
  });

  $('#login-form').addEventListener('submit', handleLogin);
  $('#register-form').addEventListener('submit', handleRegister);
  $('#logout-btn').addEventListener('click', handleLogout);

  // 主题切换
  $$('.theme-toggle').forEach((button) => button.addEventListener('click', toggleTheme));
  updateThemeButtons();

  // 导航
  $$('.nav-btn').forEach((button) => {
    button.addEventListener('click', () => switchView(button.dataset.view));
  });

  // 筛选
  $$('.seg').forEach((button) => {
    button.addEventListener('click', () => setStatus(button.dataset.status));
  });
  $$('.stat').forEach((button) => {
    button.addEventListener('click', () => setStatus(button.dataset.status));
  });

  $('#search-input').addEventListener('input', () => {
    clearTimeout(searchTimer);
    searchTimer = setTimeout(() => {
      const keyword = $('#search-input').value;
      if (keyword === state.filters.keyword) return;
      state.filters.keyword = keyword;
      state.filters.page = 1;
      loadTodos();
    }, 300);
  });
  $('#search-input').addEventListener('keydown', (event) => {
    if (event.key === 'Enter') {
      event.preventDefault();
      clearTimeout(searchTimer);
      state.filters.keyword = $('#search-input').value;
      state.filters.page = 1;
      loadTodos();
    }
  });

  $('#sort-select').addEventListener('change', (event) => {
    state.filters.sort = event.target.value;
    state.filters.page = 1;
    loadTodos();
  });

  $('#page-size').addEventListener('change', (event) => {
    state.filters.pageSize = Number(event.target.value) || 10;
    state.filters.page = 1;
    loadTodos();
  });
  $('#prev-page').addEventListener('click', () => {
    if (state.filters.page <= 1) return;
    state.filters.page -= 1;
    loadTodos();
  });
  $('#next-page').addEventListener('click', () => {
    const totalPages = Math.max(1, Math.ceil(state.list.total / state.list.pageSize));
    if (state.filters.page >= totalPages) return;
    state.filters.page += 1;
    loadTodos();
  });

  // 新建 / 编辑待办
  $('#new-todo-btn').addEventListener('click', () => openTodoModal(null));
  $('#todo-form').addEventListener('submit', handleTodoSubmit);

  $$('[data-close]').forEach((button) => {
    button.addEventListener('click', () => {
      const id = button.dataset.close;
      if (id === 'todo-modal') state.editing = null;
      closeModal(id);
    });
  });

  ['todo-modal', 'confirm-modal'].forEach((id) => {
    document.getElementById(id).addEventListener('click', (event) => {
      if (event.target !== event.currentTarget) return;
      if (id === 'todo-modal') state.editing = null;
      closeModal(id);
    });
  });

  document.addEventListener('keydown', (event) => {
    if (event.key !== 'Escape') return;
    if (!$('#todo-modal').hidden) {
      state.editing = null;
      closeModal('todo-modal');
    }
  });

  // 列表事件委托
  $('#todo-list').addEventListener('click', (event) => {
    const button = event.target.closest('button[data-action]');
    if (!button) return;
    const article = button.closest('.todo');
    if (!article) return;
    const id = article.dataset.id;

    if (button.dataset.action === 'edit') {
      const todo = state.list.items.find((item) => String(item.id) === id);
      if (todo) openTodoModal(todo);
    } else if (button.dataset.action === 'delete') {
      removeTodo(id);
    }
  });

  $('#todo-list').addEventListener('change', (event) => {
    const checkbox = event.target.closest('input[data-action="toggle"]');
    if (!checkbox) return;
    const article = checkbox.closest('.todo');
    if (!article) return;
    toggleTodo(article.dataset.id, checkbox.checked);
  });

  // 资料 / 密码
  $('#profile-form').addEventListener('submit', handleProfileSubmit);
  $('#password-form').addEventListener('submit', handlePasswordSubmit);

  // 输入时清掉上一次的错误提示
  [
    ['#login-form', '#login-alert'],
    ['#register-form', '#register-alert'],
    ['#profile-form', '#profile-alert'],
    ['#password-form', '#password-alert'],
    ['#todo-form', '#todo-alert'],
  ].forEach(([form, alert]) => {
    $(form).addEventListener('input', () => clearAlert($(alert)));
  });
}

window.addEventListener('session-expired', handleSessionExpired);

/* ============================== 启动 ============================== */

async function boot() {
  bindEvents();
  try {
    const user = await api.me();
    enterApp(user);
  } catch (err) {
    const message =
      err instanceof ApiError && err.status === 0
        ? '无法连接后端服务，请先启动后端，然后刷新页面。'
        : '';
    showAuth('login', message);
  } finally {
    $('#boot-screen').hidden = true;
  }
}

boot();
