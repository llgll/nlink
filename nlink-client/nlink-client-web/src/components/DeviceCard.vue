<script setup>
import { useRouter } from "vue-router";

const router = useRouter();

defineProps({
    device: {
        type: Object,
        required: true,
    },
});

const emit = defineEmits(["delete"]);

function goToForwarding(deviceCode) {
    router.push({ name: "DeviceForwarding", params: { deviceCode } });
}

function getDeviceIcon(type) {
    const iconMap = {
        desktop_windows: "desktop_windows",
        dns: "dns",
        laptop: "laptop",
        smartphone: "smartphone",
        router: "router",
    };
    return iconMap[type] || "device_unknown";
}

function val(v) {
    return v || "--";
}
</script>

<template>
    <div
        class="bg-white border border-outline-variant rounded-xl overflow-hidden shadow-sm hover:border-primary/30 transition-colors cursor-pointer"
    >
        <div class="p-4 flex justify-between items-center">
            <div class="flex items-center gap-3">
                <div
                    class="w-10 h-10 rounded-lg flex items-center justify-center"
                    :class="
                        device.status === 'ONLINE'
                            ? 'bg-primary-fixed text-primary'
                            : 'bg-surface-container text-outline'
                    "
                >
                    <span class="material-symbols-outlined">{{
                        getDeviceIcon(device.type)
                    }}</span>
                </div>
                <h3 class="font-bold text-sm">{{ val(device.name) }}</h3>
            </div>
            <div class="flex items-center gap-1.5">
                <span
                    class="w-2 h-2 rounded-full"
                    :class="
                        device.status === 'ONLINE'
                            ? 'bg-secondary'
                            : 'bg-outline'
                    "
                ></span>
                <span
                    class="text-[11px] font-bold tracking-wider"
                    :class="
                        device.status === 'ONLINE'
                            ? 'text-secondary'
                            : 'text-outline'
                    "
                >
                    {{ device.status === "ONLINE" ? "在线" : "离线" }}
                </span>
            </div>
        </div>

        <div
            class="px-4 py-3 border-t border-surface-container grid grid-cols-2 gap-y-3 bg-surface-container-lowest/50"
        >
            <div class="flex flex-col">
                <span
                    class="text-[10px] text-outline font-bold uppercase tracking-tighter"
                    >内网 IP</span
                >
                <span class="font-mono text-xs">{{ val(device.innerIp) }}</span>
            </div>
            <div class="flex flex-col">
                <span
                    class="text-[10px] text-outline font-bold uppercase tracking-tighter"
                    >操作系统</span
                >
                <span class="text-xs flex items-center gap-1">
                    <span class="material-symbols-outlined !text-[14px]"
                        >desktop_windows</span
                    >
                    {{ val(device.os) }}
                </span>
            </div>
            <div class="flex flex-col">
                <span
                    class="text-[10px] text-outline font-bold uppercase tracking-tighter"
                    >外网 IP</span
                >
                <span class="font-mono text-xs">{{ val(device.outerIp) }}</span>
            </div>
            <div class="flex flex-col">
                <span
                    class="text-[10px] text-outline font-bold uppercase tracking-tighter"
                    >软件版本</span
                >
                <span class="font-mono text-xs">{{ val(device.version) }}</span>
            </div>
            <div class="col-span-2 flex flex-col pt-1">
                <span
                    class="text-[10px] text-outline font-bold uppercase tracking-tighter"
                    >IPv6 地址</span
                >
                <span class="font-mono text-[11px] break-all opacity-80">{{
                    val(device.ipv6)
                }}</span>
            </div>
        </div>

        <div
            class="flex border-t border-surface-container h-12 divide-x divide-surface-container"
        >
            <button
                @click="goToForwarding(device.deviceCode)"
                class="flex-1 flex flex-col items-center justify-center text-primary group active:bg-surface-container-low transition-colors"
            >
                <span class="material-symbols-outlined !text-lg">sync_alt</span>
                <span class="text-[10px] font-bold">转发</span>
            </button>
            <button
                class="flex-1 flex flex-col items-center justify-center text-on-surface-variant active:bg-surface-container-low transition-colors"
            >
                <span class="material-symbols-outlined !text-lg">edit</span>
                <span class="text-[10px] font-bold">编辑</span>
            </button>
            <button
                @click="emit('delete', device.id)"
                class="flex-1 flex flex-col items-center justify-center text-error active:bg-error-container/20 transition-colors"
            >
                <span class="material-symbols-outlined !text-lg">delete</span>
                <span class="text-[10px] font-bold">删除</span>
            </button>
            <button
                class="flex-1 flex flex-col items-center justify-center text-on-surface-variant active:bg-surface-container-low transition-colors"
            >
                <span class="material-symbols-outlined !text-lg"
                    >restart_alt</span
                >
                <span class="text-[10px] font-bold">重启</span>
            </button>
        </div>
    </div>
</template>
