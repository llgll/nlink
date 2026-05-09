<script setup>
import { ref, onMounted } from 'vue';
import { getMeshDevices } from '../api/mesh';
import MeshInfoCard from '../components/MeshInfoCard.vue';
import MeshMemberCard from '../components/MeshMemberCard.vue';

const members = ref([]);
const loading = ref(false);

const mockMembers = [
  { id: 1, name: 'Member-Node-01', virtualIp: '10.0.0.1', status: 'ONLINE', icon: 'laptop' },
  { id: 2, name: 'Member-Node-02', virtualIp: '10.0.0.2', status: 'ONLINE', icon: 'dns' },
  { id: 3, name: 'Member-Node-03', virtualIp: '10.0.0.3', status: 'ONLINE', icon: 'laptop' },
  { id: 4, name: 'Member-Node-04', virtualIp: '10.0.0.4', status: 'OFFLINE', icon: 'dns' },
  { id: 5, name: 'Member-Node-05', virtualIp: '10.0.0.5', status: 'ONLINE', icon: 'laptop' },
];

onMounted(async () => {
  loading.value = true;
  try {
    const res = await getMeshDevices();
    // 拦截器已解包 data，兼容多种返回格式
    members.value = Array.isArray(res) ? res : (res.members || res.devices || []);
  } catch {
    // 降级使用 mock 数据
    members.value = mockMembers;
  } finally {
    loading.value = false;
  }
});
</script>

<template>
  <div class="space-y-4">
    <!-- 组网信息卡片 -->
    <MeshInfoCard />

    <!-- 标题栏 -->
    <div class="flex justify-between items-center px-1">
      <h3 class="font-bold text-sm">网络成员</h3>
      <button class="text-primary text-xs font-bold flex items-center gap-1 underline underline-offset-4">
        <span class="material-symbols-outlined !text-sm">add_circle</span> 添加设备
      </button>
    </div>

    <!-- 加载状态 -->
    <div v-if="loading" class="text-center py-8 text-outline text-sm">加载中...</div>

    <!-- 成员列表 -->
    <div class="space-y-3">
      <MeshMemberCard
        v-for="member in members"
        :key="member.id"
        :member="member"
      />
    </div>

    <!-- 空状态 -->
    <div v-if="!loading && members.length === 0" class="text-center py-12 text-outline">
      <span class="material-symbols-outlined !text-[48px] mb-2 block opacity-30">hub</span>
      <p class="text-sm">暂无组网成员</p>
    </div>
  </div>
</template>
