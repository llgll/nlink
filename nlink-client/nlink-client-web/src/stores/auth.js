import { ref, computed } from "vue";
import { defineStore } from "pinia";
import {
  login as apiLogin,
  register as apiRegister,
  logout as apiLogout,
  getUserProfile,
  refreshToken as apiRefresh,
} from "../api/auth";

export const useAuthStore = defineStore("auth", () => {
  const token = ref(localStorage.getItem("token") || "");
  const currentUser = ref(null);
  const isLoggedIn = computed(() => !!token.value);

  // 从 localStorage 恢复用户信息
  const savedUser = localStorage.getItem("currentUser");
  if (savedUser) {
    try {
      currentUser.value = JSON.parse(savedUser);
    } catch {
      // ignore
    }
  }

  /**
   * 登录
   * 拦截器已解包 data，res 即为 { token: "..." }
   */
  async function login(email, password) {
    const res = await apiLogin({ email, password });
    // res 就是 data: { token: "..." }
    if (!res || !res.token) {
      throw new Error('登录失败');
    }
    token.value = res.token;
    localStorage.setItem('token', res.token);
    localStorage.setItem('isLoggedIn', 'true');

    // 登录成功后获取用户信息
    await fetchUserProfile();
    return res;
  }

  /**
   * 注册
   * 拦截器已解包 data，res 即为 { token: "..." }
   */
  async function register(email, password, nickname) {
    const res = await apiRegister({ email, password, nickname });
    if (!res) {
      throw new Error('注册失败');
    }
    // 注册成功后自动获得 token
    if (res.token) {
      token.value = res.token;
      localStorage.setItem('token', res.token);
      localStorage.setItem('isLoggedIn', 'true');
      await fetchUserProfile();
    }
    return res;
  }

  /**
   * 获取用户信息
   * 服务端返回: { id, email, nickname, status }
   */
  async function fetchUserProfile() {
    try {
      const res = await getUserProfile();
      currentUser.value = res;
      localStorage.setItem("currentUser", JSON.stringify(res));
    } catch {
      // 忽略获取用户信息失败
    }
  }

  /**
   * 刷新 Token
   * 拦截器已解包 data，res 即为 { token: "..." }
   */
  async function refresh() {
    try {
      const res = await apiRefresh();
      if (res && res.token) {
        token.value = res.token;
        localStorage.setItem('token', res.token);
      }
    } catch {
      // 刷新失败，登出
      logout();
    }
  }

  /**
   * 登出
   */
  function logout() {
    // 尝试通知服务端（异步，不阻塞）
    apiLogout().catch(() => {});
    // 清除本地状态
    token.value = "";
    currentUser.value = null;
    localStorage.removeItem("token");
    localStorage.removeItem("isLoggedIn");
    localStorage.removeItem("currentUser");
  }

  return {
    token,
    currentUser,
    isLoggedIn,
    login,
    register,
    fetchUserProfile,
    refresh,
    logout,
  };
});
