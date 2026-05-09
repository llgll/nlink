import { ref } from 'vue';
import { defineStore } from 'pinia';

export const useAppStore = defineStore('app', () => {
  const currentTab = ref('devices');
  const tabs = [
    { id: 'devices', name: '设备', icon: 'router' },
    { id: 'mesh', name: '组网', icon: 'hub' },
    { id: 'forwarding', name: '转发', icon: 'sync_alt' },
    { id: 'profile', name: '我的', icon: 'person' },
  ];

  function setTab(tabId) {
    currentTab.value = tabId;
  }

  return {
    currentTab,
    tabs,
    setTab,
  };
});
