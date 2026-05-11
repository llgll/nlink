<script setup>
import { useAuthStore } from "../stores/auth";
import { useRouter } from "vue-router";

const router = useRouter();
const authStore = useAuthStore();

const menuGroups = [
    [
        { label: "账号安全", icon: "security" },
        { label: "系统设置", icon: "settings" },
    ],
    [
        { label: "关于 NLink", icon: "info" },
        { label: "检查更新", icon: "update", badge: "NEW" },
    ],
];

function handleLogout() {
    authStore.logout();
    router.replace("/login");
}
</script>

<template>
    <div class="space-y-6">
        <!-- 用户信息 -->
        <div class="flex items-center gap-5 p-2 pt-4">
            <div
                class="w-16 h-16 rounded-3xl bg-primary-container flex items-center justify-center text-white shadow-lg ring-4 ring-white"
            >
                <span class="material-symbols-outlined !text-[40px]"
                    >account_circle</span
                >
            </div>
            <div>
                <h2 class="text-xl font-bold">
                    {{
                        authStore.currentUser?.nickname ||
                        authStore.currentUser?.email ||
                        "未登录"
                    }}
                </h2>
                <p class="text-outline text-xs mt-1 font-mono tracking-tight">
                    {{ authStore.currentUser?.email || "" }} · ID:
                    {{ authStore.currentUser?.id || "-" }}
                </p>
            </div>
        </div>

        <!-- 菜单组 -->
        <div class="space-y-3">
            <div
                v-for="(group, gi) in menuGroups"
                :key="gi"
                class="bg-white border border-outline-variant rounded-xl overflow-hidden shadow-sm"
            >
                <div
                    v-for="item in group"
                    :key="item.label"
                    class="flex items-center justify-between p-4 active:bg-surface-container-low transition-colors border-b last:border-0 border-surface-container cursor-pointer"
                >
                    <div class="flex items-center gap-3">
                        <span class="material-symbols-outlined text-outline">{{
                            item.icon
                        }}</span>
                        <span class="text-sm font-bold">{{ item.label }}</span>
                    </div>
                    <div class="flex items-center gap-2">
                        <span
                            v-if="item.badge"
                            class="bg-error-container text-on-error-container px-1.5 py-0.5 rounded text-[9px] font-black"
                        >
                            {{ item.badge }}
                        </span>
                        <span
                            class="material-symbols-outlined text-outline-variant"
                            >chevron_right</span
                        >
                    </div>
                </div>
            </div>

            <button
                @click="handleLogout"
                class="w-full h-12 bg-white border border-outline-variant text-error font-bold rounded-xl active:bg-error-container/10 transition-colors shadow-sm flex items-center justify-center gap-2 mt-4"
            >
                <span class="material-symbols-outlined !text-lg">logout</span>
                退出登录
            </button>
        </div>
    </div>
</template>
