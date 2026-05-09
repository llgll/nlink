import axios from "axios";

const BASE_URL = import.meta.env.VITE_API_BASE_URL || "/api";

const request = axios.create({
  baseURL: BASE_URL,
  timeout: 15000,
  headers: {
    "Content-Type": "application/json",
  },
});

// 请求拦截器：Token 注入
request.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem("token");
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => Promise.reject(error),
);

// 响应拦截器：统一错误处理，适配统一响应格式 { code, message, data }
request.interceptors.response.use(
  (response) => {
    const res = response.data;
    // 适配统一响应格式 { code, message, data }
    if (res && typeof res === 'object' && 'code' in res) {
      if (res.code >= 200 && res.code < 300) {
        return res.data; // 成功时直接返回 data 字段
      }
      // 业务错误（如 401/403/404/500），构造 Error 抛出
      const err = new Error(res.message || '请求失败');
      err.code = res.code;
      return Promise.reject(err);
    }
    // 兼容非统一格式的响应（如本地 mock）
    return res;
  },
  (error) => {
    // HTTP 层错误（网络错误、HTTP 4xx/5xx）
    const { response } = error;
    if (response) {
      const data = response.data;
      switch (response.status) {
        case 401:
          localStorage.removeItem('token');
          localStorage.removeItem('isLoggedIn');
          localStorage.removeItem('currentUser');
          window.location.href = '/login';
          break;
        case 403:
          console.error('权限不足');
          break;
        case 404:
          console.error('请求资源不存在');
          break;
        case 500:
          console.error('服务器内部错误');
          break;
      }
      const errorMsg = data?.message || data?.error || `请求失败 (${response.status})`;
      return Promise.reject(new Error(errorMsg));
    }
    console.error('网络错误，请检查网络连接');
    return Promise.reject(error);
  },
);

export default request;
