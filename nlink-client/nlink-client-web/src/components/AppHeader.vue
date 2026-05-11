<script setup>
import { useAuthStore } from "../stores/auth";
import { useRouter } from "vue-router";

const authStore = useAuthStore();
const router = useRouter();

function handleLogout() {
    authStore.logout();
    router.replace("/login");
}
</script>

<template>
    <header
        class="bg-surface border-b border-outline-variant h-[55px] flex items-center justify-between px-4 sticky top-0 z-50"
    >
        <div class="flex items-center gap-2">
            <span class="material-symbols-outlined text-primary !text-[20px]"
                >lan</span
            >
            <h1 class="text-[17px] font-black text-on-surface tracking-tight">
                NLink 管理端
            </h1>
        </div>
        <div class="flex items-center gap-3">
            <span
                class="text-[10px] font-black text-outline uppercase tracking-widest"
                >v2.4.0</span
            >
            <button
                v-if="authStore.isLoggedIn"
                @click="handleLogout"
                class="material-symbols-outlined text-primary !text-[20px]"
            >
                logout
            </button>
        </div>
    </header>
</template>
