<script setup>
import { ref } from 'vue';
import { db } from '../db';
import { useDeviceStore } from '../stores/device';

const props = defineProps({
  show: Boolean,
});

const emit = defineEmits(['close']);

const deviceStore = useDeviceStore();

const newDevice = ref({
  name: '',
  type: 'desktop_windows',
  innerIp: '',
  outerIp: '---',
  os: 'Windows',
  version: 'v1.0.0',
  ipv6: '---',
  status: 'ONLINE',
});

async function addDevice() {
  if (!newDevice.value.name) return;
  const device = { ...newDevice.value };
  const id = await db.devices.add(device);
  device.id = id;
  deviceStore.addDeviceLocal(device);
  emit('close');
  resetForm();
}

function resetForm() {
  newDevice.value = {
    name: '',
    type: 'desktop_windows',
    innerIp: '',
    outerIp: '---',
    os: 'Windows',
    version: 'v1.0.0',
    ipv6: '---',
    status: 'ONLINE',
  };
}
</script>

<template>
  <div v-if="show" class="fixed inset-0 bg-black/60 z-[100] flex items-end sm:items-center justify-center p-0 sm:p-4">
    <div class="bg-white w-full sm:max-w-md rounded-t-3xl sm:rounded-3xl p-6 space-y-4 shadow-2xl">
      <div class="flex justify-between items-center mb-2">
        <h2 class="text-xl font-bold">添加新设备</h2>
        <button @click="emit('close')" class="material-symbols-outlined text-outline">close</button>
      </div>
      <div class="space-y-4">
        <div class="space-y-1">
          <label class="text-xs font-bold text-outline uppercase">设备名称</label>
          <input
            v-model="newDevice.name"
            type="text"
            class="w-full bg-surface-container-low border-b border-outline-variant p-2 text-sm focus:border-primary outline-none"
            placeholder="例如：我的电脑"
          />
        </div>
        <div class="space-y-1">
          <label class="text-xs font-bold text-outline uppercase">内网 IP</label>
          <input
            v-model="newDevice.innerIp"
            type="text"
            class="w-full bg-surface-container-low border-b border-outline-variant p-2 text-sm focus:border-primary outline-none"
            placeholder="例如：192.168.1.10"
          />
        </div>
        <div class="grid grid-cols-2 gap-4">
          <div class="space-y-1">
            <label class="text-xs font-bold text-outline uppercase">操作系统</label>
            <select
              v-model="newDevice.os"
              class="w-full bg-surface-container-low border-b border-outline-variant p-2 text-sm focus:border-primary outline-none"
            >
              <option>Windows</option>
              <option>Linux</option>
              <option>macOS</option>
              <option>Android</option>
              <option>iOS</option>
            </select>
          </div>
          <div class="space-y-1">
            <label class="text-xs font-bold text-outline uppercase">图标</label>
            <select
              v-model="newDevice.type"
              class="w-full bg-surface-container-low border-b border-outline-variant p-2 text-sm focus:border-primary outline-none"
            >
              <option value="desktop_windows">电脑</option>
              <option value="dns">NAS / 服务器</option>
              <option value="laptop">笔记本</option>
              <option value="smartphone">手机</option>
              <option value="router">路由器</option>
            </select>
          </div>
        </div>
        <button
          @click="addDevice"
          class="w-full bg-primary text-white py-3 rounded-xl font-bold mt-4 shadow-lg shadow-primary/20"
        >
          确认添加
        </button>
      </div>
    </div>
  </div>
</template>
