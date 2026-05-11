<script setup>
import { ref } from "vue";
import { useDeviceStore } from "../stores/device";
import DeviceCard from "../components/DeviceCard.vue";
import AddDeviceModal from "../components/AddDeviceModal.vue";

const deviceStore = useDeviceStore();
const showAddDevice = ref(false);

async function handleDelete(id) {
    if (confirm("确定要删除该设备吗？")) {
        await deviceStore.removeDevice(id);
    }
}
</script>

<template>
    <div class="space-y-4">
        <!-- 统计卡片 -->
        <div
            v-if="false"
            class="bg-white border border-outline-variant rounded-xl p-4 flex justify-between items-center shadow-sm"
        >
            <div>
                <p class="text-xs text-outline mb-1 font-medium italic">
                    当前在线设备
                </p>
                <p class="text-xl font-bold text-secondary">
                    {{ deviceStore.onlineCount }} /
                    {{ deviceStore.devices.length }}
                </p>
            </div>
            <button
                @click="showAddDevice = true"
                class="bg-primary text-white px-5 py-2 rounded-xl text-sm font-bold shadow-md active:scale-95 transition-transform"
            >
                添加设备
            </button>
        </div>

        <!-- 加载状态 -->
        <div
            v-if="deviceStore.loading"
            class="text-center py-8 text-outline text-sm"
        >
            加载中...
        </div>

        <!-- 设备列表 -->
        <DeviceCard
            v-for="device in deviceStore.devices"
            :key="device.id"
            :device="device"
            @delete="handleDelete"
        />

        <!-- 空状态 -->
        <div
            v-if="!deviceStore.loading && deviceStore.devices.length === 0"
            class="text-center py-12 text-outline"
        >
            <span
                class="material-symbols-outlined !text-[48px] mb-2 block opacity-30"
                >router</span
            >
            <p class="text-sm">暂无设备，点击上方按钮添加</p>
        </div>

        <!-- 添加设备弹窗 -->
        <AddDeviceModal :show="showAddDevice" @close="showAddDevice = false" />
    </div>
</template>
