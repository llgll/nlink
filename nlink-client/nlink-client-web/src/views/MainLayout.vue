<script setup>
import AppHeader from '../components/AppHeader.vue';
import BottomNav from '../components/BottomNav.vue';
import { useDeviceStore } from '../stores/device';
import { useRuleStore } from '../stores/rule';
import { onMounted } from 'vue';

const deviceStore = useDeviceStore();
const ruleStore = useRuleStore();

onMounted(() => {
  deviceStore.fetchDevices();
  ruleStore.fetchAllRules();
});
</script>

<template>
  <div class="min-h-screen flex flex-col max-w-md mx-auto relative shadow-2xl bg-background overflow-hidden">
    <AppHeader />
    <main class="flex-1 overflow-y-auto pb-20 p-4 space-y-4">
      <router-view />
    </main>
    <BottomNav />
  </div>
</template>
