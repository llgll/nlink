import request from "./request";

/**
 * 用户注册
 * POST /api/user/register
 * @param {Object} data - { email, password, nickname }
 * @returns {Promise<{success: boolean, token?: string, error?: string}>}
 */
export function register(data) {
  return request.post("/user/register", data);
}

/**
 * 用户登录
 * POST /api/user/login
 * @param {Object} data - { email, password }
 * @returns {Promise<{success: boolean, token?: string, error?: string}>}
 */
export function login(data) {
  return request.post("/user/login", data);
}

/**
 * 用户登出
 * POST /api/user/logout
 * @returns {Promise<{success: boolean}>}
 */
export function logout() {
  return request.post("/user/logout");
}

/**
 * 获取当前用户信息
 * GET /api/user/profile
 * @returns {Promise<{id: number, email: string, nickname: string, status: number}>}
 */
export function getUserProfile() {
  return request.get("/user/profile");
}

/**
 * 刷新 Token
 * POST /api/user/refresh
 * @returns {Promise<{success: boolean, token?: string, error?: string}>}
 */
export function refreshToken() {
  return request.post("/user/refresh");
}
