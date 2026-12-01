/**
 * 后端接口客户端
 * 统一处理 JSON 序列化、错误响应和 401 登录失效事件。
 */

const DEFAULT_TIMEOUT = 15000;

export class ApiError extends Error {
  constructor(status, message) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
  }
}

const STATUS_FALLBACK = {
  400: '请求参数有误',
  401: '请先登录',
  403: '没有权限执行该操作',
  404: '请求的资源不存在',
  409: '数据冲突，请检查后重试',
  500: '服务器内部错误',
  502: '无法连接后端服务',
};

export async function request(
  path,
  { method = 'GET', body, timeout = DEFAULT_TIMEOUT, silent401 = false } = {},
) {
  const init = {
    method,
    credentials: 'same-origin',
    headers: { Accept: 'application/json' },
  };
  if (body !== undefined) {
    init.headers['Content-Type'] = 'application/json';
    init.body = JSON.stringify(body);
  }
  if (timeout > 0 && AbortSignal?.timeout) {
    init.signal = AbortSignal.timeout(timeout);
  }

  let response;
  try {
    response = await fetch(path, init);
  } catch (err) {
    const isTimeout = err?.name === 'TimeoutError' || err?.name === 'AbortError';
    throw new ApiError(
      0,
      isTimeout ? '请求超时，请稍后重试' : '无法连接服务，请确认后端和页面服务已启动',
    );
  }

  const text = await response.text();
  let data = null;
  if (text) {
    try {
      data = JSON.parse(text);
    } catch {
      data = null;
    }
  }

  if (!response.ok) {
    if (response.status === 401 && !silent401) {
      window.dispatchEvent(new CustomEvent('session-expired'));
    }
    const message =
      data?.error ||
      data?.message ||
      STATUS_FALLBACK[response.status] ||
      `请求失败（HTTP ${response.status}）`;
    throw new ApiError(response.status, message);
  }

  return data;
}

function toQuery(params = {}) {
  const query = new URLSearchParams();
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== null && value !== '') {
      query.set(key, String(value));
    }
  }
  const text = query.toString();
  return text ? `?${text}` : '';
}

export const api = {
  register: (payload) => request('/api/auth/register', { method: 'POST', body: payload }),
  login: (payload) => request('/api/auth/login', { method: 'POST', body: payload }),
  logout: () => request('/api/auth/logout', { method: 'POST', silent401: true }),

  me: () => request('/api/users/me', { silent401: true }),
  updateMe: (payload) => request('/api/users/me', { method: 'PUT', body: payload }),
  changePassword: (payload) => request('/api/users/password', { method: 'PUT', body: payload }),

  listTodos: (params) => request(`/api/todos${toQuery(params)}`),
  getTodo: (id) => request(`/api/todos/${id}`),
  createTodo: (payload) => request('/api/todos', { method: 'POST', body: payload }),
  updateTodo: (id, payload) => request(`/api/todos/${id}`, { method: 'PUT', body: payload }),
  deleteTodo: (id) => request(`/api/todos/${id}`, { method: 'DELETE' }),
};
