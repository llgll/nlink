<script setup>
defineProps({
  meshInfo: {
    type: Object,
    default: () => ({
      name: '全球研发中心组网',
      status: '运行中',
      id: 'NL-9842-XF',
      subnet: '10.0.0.1/24',
      encryption: 'AES-256',
      onlineMembers: 12,
    }),
  },
});
</script>

<template>
  <div class="bg-primary-container text-white rounded-xl p-4 shadow-xl relative overflow-hidden">
    <div class="relative z-10">
      <h2 class="text-lg font-bold mb-1">{{ meshInfo.name }}</h2>
      <div class="flex items-center gap-2 mb-4">
        <span class="bg-secondary-container text-on-secondary-container px-2 py-0.5 rounded-full text-[10px] font-bold">
          {{ meshInfo.status }}
        </span>
        <span class="text-white/70 text-xs">ID: {{ meshInfo.id }}</span>
      </div>
      <div class="flex justify-between border-t border-white/20 pt-4">
        <div class="text-center">
          <p class="font-mono text-sm">{{ meshInfo.subnet }}</p>
          <p class="text-[10px] font-bold text-white/50">虚拟网段</p>
        </div>
        <div class="text-center">
          <p class="font-mono text-sm">{{ meshInfo.encryption }}</p>
          <p class="text-[10px] font-bold text-white/50">加密协议</p>
        </div>
        <div class="text-center">
          <p class="font-mono text-sm text-secondary-container">{{ meshInfo.onlineMembers }}</p>
          <p class="text-[10px] font-bold text-white/50">在线成员</p>
        </div>
      </div>
    </div>
    <span class="material-symbols-outlined absolute -right-4 -bottom-6 !text-[80px] opacity-10 rotate-12">hub</span>
  </div>
</template>
