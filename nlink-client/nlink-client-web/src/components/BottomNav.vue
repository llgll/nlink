<script setup>
import { useRouter, useRoute } from 'vue-router';

const router = useRouter();
const route = useRoute();

const tabs = [
  { id: 'devices', name: '设备', icon: 'router', path: '/devices' },
  { id: 'mesh', name: '组网', icon: 'hub', path: '/mesh' },
  { id: 'forwarding', name: '转发', icon: 'sync_alt', path: '/forwarding' },
  { id: 'profile', name: '我的', icon: 'person', path: '/profile' },
];

function navigate(path) {
  router.push(path);
}

function isActive(tabPath) {
  return route.path === tabPath;
}
</script>

<template>
  <nav class="bg-white border-t border-outline-variant h-14 fixed bottom-0 left-0 right-0 max-w-md mx-auto z-50 flex justify-around items-center safe-area-bottom shadow-[0_-4px_20px_rgba(0,0,0,0.05)]">
    <button
      v-for="tab in tabs"
      :key="tab.id"
      @click="navigate(tab.path)"
      class="flex-1 flex flex-col items-center justify-center transition-all duration-300 relative"
      :class="isActive(tab.path) ? 'text-primary' : 'text-outline/80 scale-95 opacity-70'"
    >
      <span
        class="material-symbols-outlined"
        :class="{ 'fill-[1]': isActive(tab.path) }"
      >{{ tab.icon }}</span>
      <span class="text-[10px] font-bold mt-0.5 tracking-tight">{{ tab.name }}</span>
      <div
        v-if="isActive(tab.path)"
        class="absolute -top-1 w-1 h-1 bg-primary rounded-full shadow-[0_0_8px_var(--color-primary)]"
      ></div>
    </button>
  </nav>
</template>

<style scoped>
.fill-\[1\] {
  font-variation-settings: 'FILL' 1;
}
</style>
