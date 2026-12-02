/**
 * TodoList 页面逻辑
 * 纯原生 JavaScript，无框架、无构建步骤。
 */

import { api, ApiError } from './api.js';

/* ============================== 基础工具 ============================== */

const $ = (selector, root = document) => root.querySelector(selector);
const $$ = (selector, root = document) => Array.from(root.querySelectorAll(selector));

const DEFAULT_FILTERS = () => ({
  status: 'all',
  keyword: '',
  sort: 'created_desc',
  page: 1,
  pageSize: 10,
});

const state = {
  user: null,
  view: 'todos',
  filters: DEFAULT_FILTERS(),
  list: { items: [], total: 0, page: 1, pageSize: 10 },
  statsDirty: true,
  editing: null,
};

let listRequestId = 0;
let searchTimer = 0;

const utf8Encoder = new TextEncoder();
const dateFormatter = new Intl.DateTimeFormat('zh-CN', {
  year: 'numeric',
  month: '2-digit',
  day: '2-digit',
  hour: '2-digit',
  minute: '2-digit',
  hour12: false,
});

function escapeHtml(value) {
  return String(value ?? '')
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
    .replaceAll("'", '&#39;');
}

function firstChar(value) {
  return Array.from(String(value ?? '').trim())[0] || '?';
}

function runeLength(value) {
  return Array.from(value).length;
}

function formatDateTime(iso) {
  if (!iso) return '未设置';
  const date = new Date(iso);
  return Number.isNaN(date.getTime()) ? '—' : dateFormatter.format(date);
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
  return Number.isNaN(date.getTime()) ? '' : date.toISOString().replace(/\.\d{3}Z$/, 'Z');
}

function isOverdue(todo) {
  if (!todo.due_at || todo.completed) return false;
  const time = new Date(todo.due_at).getTime();
  return !Number.isNaN(time) && time < Date.now();
}

/* ============================== 提示与表单辅助 ============================== */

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

/**
 * 统一绑定表单：自动阻止默认提交、输入时清空错误、按钮防重入、捕获并展示非 401 错误。
 */
function bindForm(selector, busyText, handler) {
  const form = $(selector);
  const alert = $('.form-alert', form);
  const submitBtn = $('button[type="submit"]', form);

  form.addEventListener('input', () => clearAlert(alert));
  form.addEventListener('submit', async (event) => {
    event.preventDefault();
    clearAlert(alert);
    try {
      await withBusy(submitBtn, busyText, () => handler(form));
    } catch (err) {
      if (err instanceof ApiError && err.status === 401) return;
      showAlert(alert, err?.message || '操作失败，请重试');
    }
  });
}

/* ============================== 字段校验（对齐后端规则） ============================== */

function requireNickname(raw) {
  const nickname = raw.trim();
  const len = runeLength(nickname);
  if (len < 1 || len > 64) {
    throw new Error('昵称长度需要在 1~64 个字符之间');
  }
  return nickname;
}

function requireEmail(raw, emptyMessage = '请输入邮箱') {
  const email = raw.trim();
  if (!email) throw new Error(emptyMessage);
  return email;
}

function requirePassword(password, confirm, label = '密码') {
  if (password.length < 8 || utf8Encoder.encode(password).length > 72) {
    throw new Error(`${label}长度需要在 8~72 位之间`);
  }
  if (confirm !== undefined && password !== confirm) {
    throw new Error(`两次输入的${label}不一致`);
  }
  return password;
}

function requireTitle(raw) {
  const title = raw.trim();
  const len = runeLength(title);
  if (len < 1 || len > 255) {
    throw new Error(len === 0 ? '标题不能为空' : '标题长度需要在 1~255 个字符之间');
  }
  return title;
}

function requireContent(raw) {
  if (runeLength(raw) > 5000) {
    throw new Error('内容长度不能超过 5000 个字符');
  }
  return raw;
}

/* ============================== 主题 ============================== */

const THEME_KEY = 'todolist-theme';
const themeMedia = window.matchMedia('(prefers-color-scheme: dark)');

function applyTheme(theme, { persist = true } = {}) {
  const isDark = theme === 'dark';
  const next = isDark ? 'dark' : 'light';
  document.documentElement.dataset.theme = next;
  if (persist) {
    try {
      localStorage.setItem(THEME_KEY, next);
    } catch {
      // 隐私模式下 localStorage 可能不可用
    }
  }
  const label = isDark ? '切换到浅色模式' : '切换到深色模式';
  $$('.theme-toggle').forEach((btn) => {
    btn.setAttribute('aria-label', label);
    btn.setAttribute('aria-pressed', String(isDark));
    btn.title = label;
  });
}

function toggleTheme() {
  const current = document.documentElement.dataset.theme === 'dark' ? 'dark' : 'light';
  applyTheme(current === 'dark' ? 'light' : 'dark');
}

themeMedia.addEventListener?.('change', (event) => {
  try {
    if (localStorage.getItem(THEME_KEY)) return;
  } catch {
    // ignore
  }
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
  if ($('#todo-modal').hidden && $('#confirm-modal').hidden) {
    document.body.style.overflow = '';
  }
}

function closeTodoModal() {
  state.editing = null;
  closeModal('todo-modal');
}

function confirmDialog({ title, message, okText = '确定', danger = false }) {
  return new Promise((resolve) => {
    const modal = $('#confirm-modal');
    const okButton = $('#confirm-ok');
    const cancelButton = $('#confirm-cancel');
    const ac = new AbortController();
    const { signal } = ac;

    $('#confirm-title').textContent = title;
    $('#confirm-message').textContent = message;
    okButton.textContent = okText;
    okButton.classList.toggle('btn-danger', danger);
    okButton.classList.toggle('btn-primary', !danger);

    const finish = (confirmed) => {
      ac.abort();
      closeModal('confirm-modal');
      resolve(confirmed);
    };

    okButton.addEventListener('click', () => finish(true), { signal });
    cancelButton.addEventListener('click', () => finish(false), { signal });
    modal.addEventListener('click', (e) => e.target === modal && finish(false), { signal });
    document.addEventListener('keydown', (e) => e.key === 'Escape' && finish(false), { signal });

    openModal('confirm-modal');
    okButton.focus();
  });
}

/* ============================== 登录 / 注册 / 会话生命周期 ============================== */

function switchAuthTab(tab) {
  const isLogin = tab !== 'register';
  $('#tab-login').classList.toggle('is-active', isLogin);
  $('#tab-register').classList.toggle('is-active', !isLogin);
  $('#tab-login').setAttribute('aria-selected', String(isLogin));
  $('#tab-register').setAttribute('aria-selected', String(!isLogin));
  $('#login-form').hidden = !isLogin;
  $('#register-form').hidden = isLogin;

  clearAlert($('#login-alert'));
  clearAlert($('#register-alert'));

  const target = isLogin ? $('#login-email') : $('#register-nickname');
  setTimeout(() => target?.focus({ preventScroll: true }), 30);
}

function showAuth(tab = 'login', message = '') {
  state.user = null;
  $('#app-screen').hidden = true;
  $('#auth-screen').hidden = false;
  $('#boot-screen').hidden = true;
  switchAuthTab(tab);
  if (message) {
    showAlert(tab === 'register' ? $('#register-alert') : $('#login-alert'), message);
  }
}

function enterApp(user) {
  state.user = user;
  state.view = 'todos';
  state.filters = DEFAULT_FILTERS();
  state.list = { items: [], total: 0, page: 1, pageSize: 10 };
  state.statsDirty = true;

  $('#search-input').value = '';
  syncFiltersUI();
  $('#todo-list').innerHTML = '';
  $('#todo-empty').hidden = true;
  $('#pager').hidden = true;
  renderStats({ all: '–', active: '–', completed: '–' });

  renderUserChip();
  $('#auth-screen').hidden = true;
  $('#app-screen').hidden = false;
  $('#boot-screen').hidden = true;
  switchView('todos');
}

function leaveApp() {
  listRequestId += 1;
  clearTimeout(searchTimer);
  state.user = null;
  state.editing = null;
  state.list = { items: [], total: 0, page: 1, pageSize: 10 };
  $('#app-screen').hidden = true;
  $('#auth-screen').hidden = false;
  closeModal('todo-modal');
  closeModal('confirm-modal');
}

function renderUserChip() {
  if (!state.user) return;
  $('#user-avatar').textContent = firstChar(state.user.nickname);
  $('#user-name').textContent = state.user.nickname;
  $('#user-email').textContent = state.user.email;
}

function handleSessionExpired() {
  if (!state.user) return;
  leaveApp();
  showAuth('login', '登录已失效，请重新登录');
  toast('登录已失效，请重新登录', 'error');
}

async function submitLogin() {
  const email = $('#login-email').value.trim();
  const password = $('#login-password').value;
  if (!email || !password) {
    throw new Error('请输入邮箱和密码');
  }
  const data = await api.login({ email, password });
  $('#login-password').value = '';
  enterApp(data.user);
  toast(`欢迎回来，${data.user.nickname}`, 'success');
}

async function submitRegister() {
  const nickname = requireNickname($('#register-nickname').value);
  const email = requireEmail($('#register-email').value);
  const password = requirePassword(
    $('#register-password').value,
    $('#register-confirm').value,
  );

  await api.register({ email, password, nickname });
  $('#register-password').value = '';
  $('#register-confirm').value = '';
  $('#register-nickname').value = '';
  $('#login-email').value = email;
  switchAuthTab('login');
  toast('注册成功，请使用新账号登录', 'success');
  setTimeout(() => $('#login-password').focus({ preventScroll: true }), 60);
}

async function handleLogout() {
  try {
    await api.logout();
  } catch {
    // 退出时无论后端是否成功，都回到登录页
  }
  leaveApp();
  showAuth('login');
  toast('已退出登录');
}

/* ============================== 视图切换 ============================== */

function switchView(view) {
  state.view = view;
  $$('.nav-btn').forEach((btn) => btn.classList.toggle('is-active', btn.dataset.view === view));
  $$('.view').forEach((sec) => {
    sec.hidden = sec.id !== `view-${view}`;
  });

  if (view === 'todos') {
    loadTodos();
  } else if (view === 'profile') {
    fillProfile();
  } else if (view === 'password') {
    $('#password-form').reset();
    clearAlert($('#password-alert'));
  }
  window.scrollTo({ top: 0, behavior: 'smooth' });
}

/* ============================== 待办列表与统计 ============================== */

function syncFiltersUI() {
  const { status, sort, pageSize } = state.filters;
  $$('.seg').forEach((btn) => btn.classList.toggle('is-active', btn.dataset.status === status));
  $('#sort-select').value = sort;
  $('#page-size').value = String(pageSize);
}

function renderStats({ all, active, completed }) {
  $('#stat-all').textContent = String(all);
  $('#stat-active').textContent = String(active);
  $('#stat-completed').textContent = String(completed);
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
  const filters = { ...state.filters, keyword: state.filters.keyword.trim() };

  $('#todo-empty').hidden = true;
  $('#pager').hidden = true;
  $('#todo-list').innerHTML = '<div class="skeleton"></div>'.repeat(3);

  try {
    const data = await api.listTodos({
      status: filters.status,
      keyword: filters.keyword,
      sort: filters.sort,
      page: filters.page,
      page_size: filters.pageSize,
    });
    if (requestId !== listRequestId || !state.user) return;

    const items = Array.isArray(data?.items) ? data.items : [];
    const total = Number(data?.total) || 0;
    const pageSize = Number(data?.page_size) || filters.pageSize;
    const totalPages = Math.max(1, Math.ceil(total / pageSize));

    if (state.filters.page > totalPages) {
      state.filters.page = totalPages;
      return loadTodos();
    }

    state.list = {
      items,
      total,
      page: Number(data?.page) || filters.page,
      pageSize,
    };

    renderTodos();
    if (state.statsDirty) {
      refreshStats(requestId, filters, total);
    }
  } catch (err) {
    if (requestId !== listRequestId || !state.user) return;
    if (err instanceof ApiError && err.status === 401) return;
    const box = document.createElement('div');
    box.className = 'list-state is-error';
    box.textContent = `加载失败：${err.message || '未知错误'}`;
    $('#todo-list').replaceChildren(box);
  }
}

/**
 * 仅在新增、删除、勾选或刚登录时刷新统计，利用 all = active + completed 最小化请求数：
 * 无搜索词时复用本次列表返回的 total，仅需额外发 1 个请求；有搜索词时发 2 个请求。
 */
async function refreshStats(requestId, filters, currentTotal) {
  state.statsDirty = false;
  const countOf = (status) =>
    api.listTodos({ status, page: 1, page_size: 1 }).then((d) => Number(d?.total) || 0);

  try {
    let all = 0;
    let active = 0;
    let completed = 0;

    if (!filters.keyword) {
      if (filters.status === 'all') {
        all = currentTotal;
        completed = await countOf('completed');
        active = Math.max(0, all - completed);
      } else if (filters.status === 'active') {
        active = currentTotal;
        completed = await countOf('completed');
        all = active + completed;
      } else {
        completed = currentTotal;
        active = await countOf('active');
        all = active + completed;
      }
    } else {
      [all, completed] = await Promise.all([countOf('all'), countOf('completed')]);
      active = Math.max(0, all - completed);
    }

    if (requestId !== listRequestId || !state.user) return;
    renderStats({ all, active, completed });
  } catch {
    state.statsDirty = true;
  }
}

function renderTodos() {
  const listEl = $('#todo-list');
  const emptyEl = $('#todo-empty');
  const { items } = state.list;

  if (items.length === 0) {
    listEl.innerHTML = '';
    emptyEl.hidden = false;
    renderEmptyCopy();
    updatePager();
    return;
  }

  emptyEl.hidden = true;
  listEl.innerHTML = items.map(renderTodoItem).join('');
  updatePager();
}

function renderEmptyCopy() {
  const keyword = state.filters.keyword.trim();
  const copy = keyword
    ? ['没有匹配的待办', `没有找到包含「${keyword}」的待办，换个关键词试试。`]
    : state.filters.status === 'active'
      ? ['没有进行中的待办', '所有待办都完成了，点击右上角新建一条吧。']
      : state.filters.status === 'completed'
        ? ['还没有已完成的待办', '勾选待办左侧的复选框即可标记完成。']
        : ['还没有待办', '点击右上角「新建待办」开始记录第一件事。'];

  $('#empty-title').textContent = copy[0];
  $('#empty-desc').textContent = copy[1];
}

function renderTodoItem(todo) {
  const overdue = isOverdue(todo);
  const checkLabel = todo.completed ? '标记为未完成' : '标记为已完成';
  const dueText = todo.due_at
    ? `<span class="${overdue ? 'overdue-text' : ''}">截止 ${escapeHtml(formatDateTime(todo.due_at))}${overdue ? ' · 已逾期' : ''}</span>`
    : '<span>无截止时间</span>';

  const badges = [
    todo.completed ? '<span class="badge badge-done">已完成</span>' : '',
    overdue ? '<span class="badge badge-overdue">已逾期</span>' : '',
  ].join('');

  return `
    <article class="todo${todo.completed ? ' is-completed' : ''}" data-id="${todo.id}">
      <label class="todo-check" title="${checkLabel}">
        <input type="checkbox" data-action="toggle" ${todo.completed ? 'checked' : ''} aria-label="${checkLabel}">
      </label>
      <div class="todo-body">
        <div class="todo-title-row">
          <h3 class="todo-title">${escapeHtml(todo.title)}</h3>
          ${badges}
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
  const { total, page, pageSize } = state.list;
  if (total === 0) {
    pager.hidden = true;
    return;
  }
  const totalPages = Math.max(1, Math.ceil(total / pageSize));
  pager.hidden = false;
  $('#pager-info').textContent = `共 ${total} 条 · 第 ${page} / ${totalPages} 页`;
  $('#prev-page').disabled = page <= 1;
  $('#next-page').disabled = page >= totalPages;
  $('#page-size').value = String(state.filters.pageSize);
}

/* ============================== 待办增删改 ============================== */

function findTodo(id) {
  return state.list.items.find((item) => String(item.id) === String(id));
}

function openTodoModal(todo = null) {
  state.editing = todo;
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

async function submitTodo() {
  const title = requireTitle($('#todo-title').value);
  const content = requireContent($('#todo-content').value);
  const dueAt = localInputToIso($('#todo-due').value);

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
    state.filters.page = 1;
    state.statsDirty = true;
    toast('待办已创建', 'success');
  }

  closeTodoModal();
  loadTodos();
}

async function toggleTodo(id, completed) {
  const todo = findTodo(id);
  if (!todo) return;
  const checkbox = $(`.todo[data-id="${id}"] input[data-action="toggle"]`);
  if (checkbox) checkbox.disabled = true;

  try {
    await api.updateTodo(todo.id, {
      title: todo.title,
      content: todo.content,
      completed,
      due_at: todo.due_at || '',
    });
    state.statsDirty = true;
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
  const todo = findTodo(id);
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
    state.statsDirty = true;
    toast('待办已删除', 'success');
    loadTodos();
  } catch (err) {
    if (!(err instanceof ApiError && err.status === 401)) {
      toast(err.message || '删除失败，请重试', 'error');
    }
  }
}

/* ============================== 个人资料与修改密码 ============================== */

function fillProfile() {
  const { user } = state;
  if (!user) return;
  $('#profile-avatar').textContent = firstChar(user.nickname);
  $('#profile-name').textContent = user.nickname;
  $('#profile-email-text').textContent = user.email;
  $('#profile-nickname').value = user.nickname;
  $('#profile-email').value = user.email;
  $('#profile-id').textContent = user.id;
  clearAlert($('#profile-alert'));
}

async function submitProfile() {
  const nickname = requireNickname($('#profile-nickname').value);
  const email = requireEmail($('#profile-email').value, '邮箱不能为空');
  const updated = await api.updateMe({ nickname, email });

  state.user = { ...state.user, ...updated };
  renderUserChip();
  fillProfile();
  toast('个人资料已保存', 'success');
}

async function submitPassword() {
  const oldPassword = $('#old-password').value;
  if (!oldPassword) {
    throw new Error('请输入原密码');
  }
  const newPassword = requirePassword(
    $('#new-password').value,
    $('#confirm-password').value,
    '新密码',
  );

  await api.changePassword({ old_password: oldPassword, new_password: newPassword });
  $('#password-form').reset();
  leaveApp();
  showAuth('login', '密码已修改，请使用新密码重新登录');
  toast('密码已修改，请重新登录', 'success');
}

/* ============================== 事件绑定与启动 ============================== */

function bindEvents() {
  // 登录 / 注册 / 退出
  $('#tab-login').addEventListener('click', () => switchAuthTab('login'));
  $('#tab-register').addEventListener('click', () => switchAuthTab('register'));
  $$('[data-auth-tab]').forEach((btn) => {
    btn.addEventListener('click', () => switchAuthTab(btn.dataset.authTab));
  });
  $('#logout-btn').addEventListener('click', handleLogout);

  // 表单提交
  bindForm('#login-form', '登录中…', submitLogin);
  bindForm('#register-form', '注册中…', submitRegister);
  bindForm('#todo-form', '保存中…', submitTodo);
  bindForm('#profile-form', '保存中…', submitProfile);
  bindForm('#password-form', '提交中…', submitPassword);

  // 主题与主导航
  $$('.theme-toggle').forEach((btn) => btn.addEventListener('click', toggleTheme));
  applyTheme(document.documentElement.dataset.theme, { persist: false });
  $$('.nav-btn').forEach((btn) => {
    btn.addEventListener('click', () => switchView(btn.dataset.view));
  });

  // 筛选、搜索、排序与分页
  $$('.seg').forEach((btn) => {
    btn.addEventListener('click', () => setStatus(btn.dataset.status));
  });

  const triggerSearch = () => {
    const keyword = $('#search-input').value;
    if (keyword === state.filters.keyword) return;
    state.filters.keyword = keyword;
    state.filters.page = 1;
    loadTodos();
  };
  $('#search-input').addEventListener('input', () => {
    clearTimeout(searchTimer);
    searchTimer = setTimeout(triggerSearch, 300);
  });
  $('#search-input').addEventListener('keydown', (event) => {
    if (event.key !== 'Enter') return;
    event.preventDefault();
    clearTimeout(searchTimer);
    triggerSearch();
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
    if (state.filters.page > 1) {
      state.filters.page -= 1;
      loadTodos();
    }
  });
  $('#next-page').addEventListener('click', () => {
    const totalPages = Math.max(1, Math.ceil(state.list.total / state.list.pageSize));
    if (state.filters.page < totalPages) {
      state.filters.page += 1;
      loadTodos();
    }
  });

  // 待办弹窗
  $('#new-todo-btn').addEventListener('click', () => openTodoModal());
  $$('[data-close="todo-modal"]').forEach((btn) => btn.addEventListener('click', closeTodoModal));
  $('#todo-modal').addEventListener('click', (event) => {
    if (event.target === event.currentTarget) closeTodoModal();
  });
  document.addEventListener('keydown', (event) => {
    if (event.key === 'Escape' && !$('#todo-modal').hidden) {
      closeTodoModal();
    }
  });

  // 列表事件委托
  $('#todo-list').addEventListener('click', (event) => {
    const button = event.target.closest('button[data-action]');
    const id = button?.closest('.todo')?.dataset.id;
    if (!id) return;
    if (button.dataset.action === 'edit') {
      const todo = findTodo(id);
      if (todo) openTodoModal(todo);
    } else if (button.dataset.action === 'delete') {
      removeTodo(id);
    }
  });

  $('#todo-list').addEventListener('change', (event) => {
    const checkbox = event.target.closest('input[data-action="toggle"]');
    const id = checkbox?.closest('.todo')?.dataset.id;
    if (id) toggleTodo(id, checkbox.checked);
  });

  window.addEventListener('session-expired', handleSessionExpired);
}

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
