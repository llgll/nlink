<script setup>
import { ref, computed, onMounted } from "vue";
import { useRuleStore } from "../stores/rule";
import { useDeviceStore } from "../stores/device";

const props = defineProps({
    show: Boolean,
    deviceCode: {
        type: String,
        default: null,
    },
});

const emit = defineEmits(["close"]);

const ruleStore = useRuleStore();
const deviceStore = useDeviceStore();

// 获取设备列表（排除当前设备）
const availableDevices = computed(() => {
    return deviceStore.devices.filter(
        (d) => d.deviceCode !== props.deviceCode && d.status === "ONLINE",
    );
});

const newRule = ref({
    name: "",
    protocol: "TCP",
    localPort: "",
    targetDeviceCode: "",
    targetIp: "",
    targetPort: "",
    status: "active",
});

// 当选择设备时自动填充IP
function onDeviceSelect(deviceCode) {
    newRule.value.targetDeviceCode = deviceCode;
    const device = deviceStore.devices.find((d) => d.deviceCode === deviceCode);
    if (device) {
        newRule.value.targetIp = device.innerIp || device.outerIp;
    }
}

async function addRule() {
    if (
        !newRule.value.name ||
        !newRule.value.localPort ||
        !newRule.value.targetDeviceCode
    )
        return;
    const ruleData = {
        name: newRule.value.name,
        protocol: newRule.value.protocol,
        port: newRule.value.localPort,
        target_device_code: newRule.value.targetDeviceCode,
        target_ip: newRule.value.targetIp,
        target_port: newRule.value.targetPort,
    };
    if (props.deviceCode) {
        await ruleStore.addRule(ruleData);
    } else {
        ruleStore.addRuleLocal({
            ...ruleData,
            id: Date.now(),
            status: "active",
        });
    }
    emit("close");
    resetForm();
}

function resetForm() {
    newRule.value = {
        name: "",
        protocol: "TCP",
        localPort: "",
        targetDeviceCode: "",
        targetIp: "",
        targetPort: "",
        status: "active",
    };
}
</script>

<template>
    <div
        v-if="show"
        class="fixed inset-0 bg-white z-[100] flex flex-col max-w-md mx-auto"
    >
        <header
            class="bg-white border-b border-outline-variant h-12 flex items-center justify-between px-4 sticky top-0 z-50"
        >
            <div class="flex items-center gap-2">
                <button
                    @click="emit('close')"
                    class="material-symbols-outlined text-outline"
                >
                    arrow_back
                </button>
                <h1 class="text-lg font-bold">新建端口转发</h1>
            </div>
            <button @click="addRule" class="text-primary font-bold">
                提交
            </button>
        </header>
        <div class="flex-1 overflow-y-auto p-4 space-y-4 bg-background">
            <section
                class="bg-white rounded-xl border border-outline-variant overflow-hidden"
            >
                <div
                    class="p-3 bg-surface-container-low flex items-center gap-2 border-b border-outline-variant"
                >
                    <span
                        class="material-symbols-outlined text-primary !text-lg"
                        >info</span
                    >
                    <span class="text-sm font-bold">基础配置</span>
                </div>
                <div class="p-4 space-y-4">
                    <div class="space-y-1">
                        <label
                            class="text-[10px] font-bold text-outline uppercase"
                            >转发名称</label
                        >
                        <input
                            v-model="newRule.name"
                            type="text"
                            class="w-full border-b border-outline-variant py-2 text-sm outline-none"
                            placeholder="请输入外部映射名称"
                        />
                    </div>
                    <div class="space-y-1">
                        <label
                            class="text-[10px] font-bold text-outline uppercase"
                            >本地端口</label
                        >
                        <input
                            v-model="newRule.localPort"
                            type="text"
                            class="w-full border-b border-outline-variant py-2 text-sm outline-none font-mono"
                            placeholder="范围: 1-65535"
                        />
                    </div>
                    <div class="space-y-1">
                        <label
                            class="text-[10px] font-bold text-outline uppercase"
                            >协议类型</label
                        >
                        <div class="flex gap-2 pt-1">
                            <button
                                v-for="p in ['TCP', 'UDP', 'Both']"
                                :key="p"
                                @click="newRule.protocol = p"
                                class="flex-1 py-1.5 rounded-lg text-xs font-bold border transition-all"
                                :class="
                                    newRule.protocol === p
                                        ? 'bg-primary border-primary text-white'
                                        : 'border-outline-variant text-outline'
                                "
                            >
                                {{ p }}
                            </button>
                        </div>
                    </div>
                </div>
            </section>

            <section
                class="bg-white rounded-xl border border-outline-variant overflow-hidden"
            >
                <div
                    class="p-3 bg-surface-container-low flex items-center gap-2 border-b border-outline-variant"
                >
                    <span
                        class="material-symbols-outlined text-secondary !text-lg"
                        >near_me</span
                    >
                    <span class="text-sm font-bold">目标端配置</span>
                </div>
                <div class="p-4 space-y-4">
                    <div class="space-y-1">
                        <label
                            class="text-[10px] font-bold text-outline uppercase"
                            >目标设备</label
                        >
                        <select
                            v-model="newRule.targetDeviceCode"
                            @change="onDeviceSelect($event.target.value)"
                            class="w-full border-b border-outline-variant py-2 text-sm outline-none bg-transparent"
                        >
                            <option value="" disabled>请选择目标设备</option>
                            <option
                                v-for="device in availableDevices"
                                :key="device.deviceCode"
                                :value="device.deviceCode"
                            >
                                {{ device.name }} ({{
                                    device.innerIp || device.outerIp
                                }})
                            </option>
                        </select>
                        <p
                            v-if="availableDevices.length === 0"
                            class="text-xs text-outline mt-1"
                        >
                            暂无可用的在线设备
                        </p>
                    </div>
                    <div class="space-y-1">
                        <label
                            class="text-[10px] font-bold text-outline uppercase"
                            >目标端口</label
                        >
                        <input
                            v-model="newRule.targetPort"
                            type="text"
                            class="w-full border-b border-outline-variant py-2 text-sm outline-none font-mono"
                            placeholder="例如: 80"
                        />
                    </div>
                </div>
            </section>

            <div
                class="p-4 bg-surface-container-low rounded-xl border-l-4 border-primary text-xs leading-relaxed italic opacity-80"
            >
                注意：确保目标设备防火墙已允许入站流量。建议先测试连通性。
            </div>
        </div>
        <div class="p-4 bg-white border-t border-outline-variant flex gap-4">
            <button
                @click="resetForm"
                class="flex-1 py-3 bg-surface-container text-outline font-bold rounded-xl"
            >
                重置
            </button>
            <button
                @click="addRule"
                class="flex-[2] py-3 bg-primary text-white font-bold rounded-xl shadow-lg shadow-primary/20"
            >
                确认创建
            </button>
        </div>
    </div>
</template>
