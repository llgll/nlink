<script setup>
import { ref } from "vue";
import { useAuthStore } from "../stores/auth";
import { useRouter } from "vue-router";

const router = useRouter();
const authStore = useAuthStore();

const authMode = ref("login");
const authForm = ref({ email: "", password: "", nickname: "" });
const authError = ref("");
const loading = ref(false);

// 字段错误状态：控制红色边框
const fieldErrors = ref({ email: false, password: false, nickname: false });

// 输入时清除对应字段的错误
function clearFieldError(field) {
    fieldErrors.value[field] = false;
    if (
        !fieldErrors.value.email &&
        !fieldErrors.value.password &&
        !fieldErrors.value.nickname
    ) {
        authError.value = "";
    }
}

// 校验单个字段是否为空并标记错误
function validateField(field) {
    const empty = !authForm.value[field] || !authForm.value[field].trim();
    fieldErrors.value[field] = empty;
    return !empty;
}

async function handleAuth() {
    authError.value = "";
    fieldErrors.value = { email: false, password: false, nickname: false };

    const emailValid = validateField("email");
    const passwordValid = validateField("password");

    if (!emailValid && !passwordValid) {
        authError.value = "请填写邮箱和密码";
        return;
    }
    if (!emailValid) {
        authError.value = "请填写邮箱";
        return;
    }
    if (!passwordValid) {
        authError.value = "请填写密码";
        return;
    }

    if (authMode.value === "register") {
        if (!validateField("nickname")) {
            authError.value = "请输入昵称";
            return;
        }
    }

    loading.value = true;
    try {
        if (authMode.value === "register") {
            await authStore.register(
                authForm.value.email,
                authForm.value.password,
                authForm.value.nickname,
            );
            router.replace("/devices");
        } else {
            await authStore.login(
                authForm.value.email,
                authForm.value.password,
            );
            router.replace("/devices");
        }
    } catch (e) {
        // 本地降级：硬编码管理员（离线/开发模式）
        if (
            authMode.value === "login" &&
            authForm.value.email === "admin@nlink" &&
            authForm.value.password === "admin"
        ) {
            const adminUser = {
                email: "admin@nlink",
                nickname: "管理员",
                id: 1,
                status: 1,
            };
            localStorage.setItem("isLoggedIn", "true");
            localStorage.setItem("token", "local-admin-token");
            localStorage.setItem("currentUser", JSON.stringify(adminUser));
            authStore.currentUser = adminUser;
            authStore.token = "local-admin-token";
            router.replace("/devices");
        } else {
            authError.value = e.message || "邮箱或密码错误";
        }
    } finally {
        loading.value = false;
    }
}

function toggleMode() {
    authMode.value = authMode.value === "login" ? "register" : "login";
    authError.value = "";
    fieldErrors.value = { email: false, password: false, nickname: false };
}

// 输入框容器样式：根据错误状态切换边框
function wrapperClass(field) {
    const base =
        "relative flex items-center bg-surface-container-low border rounded-xl transition-all";
    if (fieldErrors.value[field]) {
        return (
            base +
            " border-error/60 bg-error-container/10 focus-within:border-error"
        );
    }
    return (
        base +
        " border-transparent focus-within:border-primary/30 focus-within:bg-white"
    );
}
</script>

<template>
    <main
        class="flex-1 flex flex-col items-center p-6 bg-background overflow-y-auto"
    >
        <!-- Logo/Header Section -->
        <div class="mb-8 text-center pt-8 w-full">
            <div
                class="inline-flex items-center justify-center w-16 h-16 bg-primary shadow-lg shadow-primary/20 rounded-2xl mb-4"
            >
                <span class="material-symbols-outlined text-white text-4xl">
                    {{ authMode === "login" ? "hub" : "person_add" }}
                </span>
            </div>
            <h2 class="text-xl font-black text-on-surface mb-1 tracking-tight">
                {{ authMode === "login" ? "欢迎登录" : "注册新账号" }}
            </h2>
            <p class="text-xs text-outline font-medium">
                {{
                    authMode === "login"
                        ? "企业级高效组网管理系统"
                        : "请填写以下信息以访问 NLink 资源管理平台"
                }}
            </p>
        </div>

        <!-- Registration / Login Card -->
        <div
            class="w-full max-w-md bg-white border border-outline-variant rounded-2xl p-5 shadow-sm space-y-5"
        >
            <div class="space-y-4">
                <!-- Email -->
                <div class="space-y-1">
                    <label
                        class="text-[10px] font-black text-outline block pl-1"
                        >邮箱</label
                    >
                    <div :class="wrapperClass('email')">
                        <span
                            class="material-symbols-outlined absolute left-3"
                            :class="
                                fieldErrors.email
                                    ? 'text-error'
                                    : 'text-outline'
                            "
                            style="font-size: 20px"
                            >mail</span
                        >
                        <input
                            v-model="authForm.email"
                            type="email"
                            class="w-full bg-transparent border-none py-3 pl-10 pr-4 text-sm font-medium focus:ring-0 placeholder:text-outline/40"
                            :placeholder="
                                authMode === 'login'
                                    ? '请输入您的账号'
                                    : '输入邮箱地址'
                            "
                            @input="clearFieldError('email')"
                        />
                    </div>
                </div>

                <!-- Verification Code (register only) -->
                <div v-if="authMode === 'register'" class="space-y-1">
                    <label
                        class="text-[10px] font-black text-outline block pl-1"
                        >验证码</label
                    >
                    <div class="flex gap-2">
                        <div
                            class="relative flex-grow flex items-center bg-surface-container-low border border-transparent focus-within:border-primary/30 focus-within:bg-white rounded-xl transition-all"
                        >
                            <span
                                class="material-symbols-outlined absolute left-3 text-outline"
                                style="font-size: 20px"
                                >verified_user</span
                            >
                            <input
                                type="text"
                                class="w-full bg-transparent border-none py-3 pl-10 pr-4 text-sm font-medium focus:ring-0 placeholder:text-outline/40"
                                placeholder="验证码"
                            />
                        </div>
                        <button
                            type="button"
                            class="px-4 py-3 bg-surface-container-high text-primary font-black text-[10px] rounded-xl whitespace-nowrap active:bg-primary active:text-white transition-all"
                        >
                            发送验证码
                        </button>
                    </div>
                </div>

                <!-- Nickname (register only) -->
                <div v-if="authMode === 'register'" class="space-y-1">
                    <label
                        class="text-[10px] font-black text-outline block pl-1"
                        >昵称</label
                    >
                    <div :class="wrapperClass('nickname')">
                        <span
                            class="material-symbols-outlined absolute left-3"
                            :class="
                                fieldErrors.nickname
                                    ? 'text-error'
                                    : 'text-outline'
                            "
                            style="font-size: 20px"
                            >badge</span
                        >
                        <input
                            v-model="authForm.nickname"
                            type="text"
                            class="w-full bg-transparent border-none py-3 pl-10 pr-4 text-sm font-medium focus:ring-0 placeholder:text-outline/40"
                            placeholder="输入显示昵称"
                            @input="clearFieldError('nickname')"
                        />
                    </div>
                </div>

                <!-- Password -->
                <div class="space-y-1">
                    <label
                        class="text-[10px] font-black text-outline block pl-1"
                        >密码</label
                    >
                    <div :class="wrapperClass('password')">
                        <span
                            class="material-symbols-outlined absolute left-3"
                            :class="
                                fieldErrors.password
                                    ? 'text-error'
                                    : 'text-outline'
                            "
                            style="font-size: 20px"
                            >lock</span
                        >
                        <input
                            v-model="authForm.password"
                            type="password"
                            class="w-full bg-transparent border-none py-3 pl-10 pr-10 text-sm font-medium focus:ring-0 placeholder:text-outline/40"
                            :placeholder="
                                authMode === 'login'
                                    ? '请输入登录密码'
                                    : '设置登录密码'
                            "
                            @input="clearFieldError('password')"
                            @keydown.enter="handleAuth"
                        />
                        <span
                            class="material-symbols-outlined absolute right-3 text-outline cursor-pointer hover:text-primary"
                            style="font-size: 20px"
                            >visibility_off</span
                        >
                    </div>
                </div>

                <!-- Confirm Password (register only) -->
                <div v-if="authMode === 'register'" class="space-y-1">
                    <label
                        class="text-[10px] font-black text-outline block pl-1"
                        >确认密码</label
                    >
                    <div
                        class="relative flex items-center bg-surface-container-low border border-transparent focus-within:border-primary/30 focus-within:bg-white rounded-xl transition-all"
                    >
                        <span
                            class="material-symbols-outlined absolute left-3 text-outline"
                            style="font-size: 20px"
                            >lock_reset</span
                        >
                        <input
                            type="password"
                            class="w-full bg-transparent border-none py-3 pl-10 pr-4 text-sm font-medium focus:ring-0 placeholder:text-outline/40"
                            placeholder="再次确认密码"
                        />
                    </div>
                </div>
            </div>

            <!-- Terms (register only) -->
            <div
                v-if="authMode === 'register'"
                class="flex items-start gap-2 pt-1 px-1"
            >
                <input
                    type="checkbox"
                    id="terms"
                    class="mt-0.5 rounded border-outline-variant text-primary focus:ring-primary/20 cursor-pointer"
                />
                <label
                    for="terms"
                    class="text-[10px] leading-tight text-on-surface-variant font-medium cursor-pointer"
                >
                    我已阅读并同意
                    <span class="text-primary font-bold">《服务协议》</span> 和
                    <span class="text-primary font-bold">《隐私政策》</span>。
                </label>
            </div>

            <!-- Error Message -->
            <p
                v-if="authError"
                class="text-[11px] text-error font-bold italic text-center"
            >
                {{ authError }}
            </p>

            <!-- Submit Button with Loading -->
            <button
                @click="handleAuth"
                :disabled="loading"
                class="w-full bg-primary text-white font-black text-sm py-4 rounded-xl shadow-lg shadow-primary/20 active:scale-[0.98] transition-transform disabled:opacity-70 disabled:active:scale-100 flex items-center justify-center gap-2"
            >
                <svg
                    v-if="loading"
                    class="animate-spin h-4 w-4 text-white"
                    xmlns="http://www.w3.org/2000/svg"
                    fill="none"
                    viewBox="0 0 24 24"
                >
                    <circle
                        class="opacity-25"
                        cx="12"
                        cy="12"
                        r="10"
                        stroke="currentColor"
                        stroke-width="4"
                    ></circle>
                    <path
                        class="opacity-75"
                        fill="currentColor"
                        d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
                    ></path>
                </svg>
                <span>{{
                    loading
                        ? "处理中..."
                        : authMode === "login"
                          ? "登 录"
                          : "注 册"
                }}</span>
            </button>

            <div v-if="authMode === 'login'" class="flex justify-center -mt-1">
                <button
                    class="text-[11px] font-bold text-primary hover:underline"
                >
                    忘记密码？
                </button>
            </div>
        </div>

        <!-- Footer Actions -->
        <div class="mt-8 text-center pb-8 space-y-12">
            <div class="flex items-center justify-center gap-2">
                <span class="text-xs text-outline font-medium">
                    {{ authMode === "login" ? "还没有账号？" : "已有账号？" }}
                </span>
                <button
                    @click="toggleMode"
                    class="text-xs font-black text-primary border-b-2 border-primary/20 hover:border-primary transition-all"
                >
                    {{ authMode === "login" ? "立即注册" : "返回登录" }}
                </button>
            </div>

            <!-- System Image -->
            <div
                v-if="false"
                class="w-full max-w-sm rounded-2xl overflow-hidden shadow-2xl relative group"
            >
                <img
                    src="https://images.unsplash.com/photo-1558494949-ef010cbdcc48?ixlib=rb-1.2.1&auto=format&fit=crop&w=400&q=80"
                    alt="Server"
                    class="w-full h-40 object-cover grayscale group-hover:grayscale-0 transition-all duration-700"
                />
                <div
                    class="absolute inset-0 bg-gradient-to-t from-black/80 via-black/20 to-transparent flex items-end p-4"
                >
                    <p
                        class="text-[10px] font-bold text-white leading-relaxed opacity-80"
                    >
                        可靠的工业级网络连接方案，助力企业数字化转型。
                    </p>
                </div>
            </div>

            <div
                class="inline-flex items-center gap-1.5 opacity-30 select-none"
            >
                <span class="material-symbols-outlined" style="font-size: 14px"
                    >verified_user</span
                >
                <span class="text-[9px] font-black tracking-widest"
                    >安全企业级 SSL 加密</span
                >
            </div>
        </div>
    </main>
</template>
