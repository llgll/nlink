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

const submitting = ref(false);
const validationError = ref("");
const fieldErrors = ref({
    name: "",
    localPort: "",
    targetDevice: "",
    targetPort: "",
});

function wrapperClass(field) {
    const base =
        "relative flex items-center bg-surface-container-low border border-transparent focus-within:border-primary/30 focus-within:bg-white rounded-xl transition-all";
    return fieldErrors.value[field] ? `${base} !border-red-500` : base;
}

function clearFieldError(field) {
    fieldErrors.value[field] = "";
    validationError.value = "";
}

const newRule = ref({
    name: "",
    protocol: "TCP",
    localPort: "",
    targetDeviceCode: "",
    targetPort: "",
});

// 选择目标设备时记录设备 Code
function onDeviceSelect(deviceCode) {
    newRule.value.targetDeviceCode = deviceCode;
}

async function addRule() {
    // 清空旧错误
    fieldErrors.value = {
        name: "",
        localPort: "",
        targetDevice: "",
        targetPort: "",
    };
    validationError.value = "";

    // 表单验证
    if (!newRule.value.name) {
        fieldErrors.value.name = "请输入转发名称";
        validationError.value = "请输入转发名称";
        return;
    }
    if (!newRule.value.localPort) {
        fieldErrors.value.localPort = "请输入本地端口";
        validationError.value = "请输入本地端口";
        return;
    }
    const portNum = parseInt(newRule.value.localPort, 10);
    if (isNaN(portNum) || portNum < 1 || portNum > 65535) {
        fieldErrors.value.localPort = "本地端口范围: 1-65535";
        validationError.value = "本地端口范围: 1-65535";
        return;
    }
    if (!newRule.value.targetDeviceCode) {
        fieldErrors.value.targetDevice = "请选择目标设备";
        validationError.value = "请选择目标设备";
        return;
    }

    submitting.value = true;
    const ruleData = {
        rule_name: newRule.value.name,
        protocol: newRule.value.protocol,
        local_port: portNum,
        local_device_code: props.deviceCode || "",
        target_device_code: newRule.value.targetDeviceCode,
        target_port: parseInt(newRule.value.targetPort, 10) || 0,
    };

    try {
        if (props.deviceCode) {
            await ruleStore.addRule(ruleData);
        } else {
            ruleStore.addRuleLocal({
                ...ruleData,
                id: Date.now(),
                status: "active",
            });
        }
        // 刷新规则列表后关闭弹窗
        await ruleStore.fetchRules(props.deviceCode);
        emit("close");
        resetForm();
    } catch {
        // 接口或者刷新失败，按钮恢复可点击让用户重试
    } finally {
        submitting.value = false;
    }
}

function resetForm() {
    validationError.value = "";
    newRule.value = {
        name: "",
        protocol: "TCP",
        localPort: "",
        targetDeviceCode: "",
        targetPort: "",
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
            <button
                @click="addRule"
                :disabled="submitting"
                class="text-primary font-bold disabled:opacity-40"
            >
                {{ submitting ? "提交中..." : "提交" }}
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
                            class="text-[10px] font-black text-outline block pl-1 uppercase"
                            >转发名称</label
                        >
                        <div :class="wrapperClass('name')">
                            <span
                                class="material-symbols-outlined absolute left-3 text-outline"
                                style="font-size: 20px"
                                >badge</span
                            >
                            <input
                                v-model="newRule.name"
                                type="text"
                                class="w-full bg-transparent border-none py-3 pl-10 pr-4 text-sm font-medium focus:ring-0 placeholder:text-outline/40"
                                placeholder="请输入外部映射名称"
                                @input="clearFieldError('name')"
                            />
                        </div>
                    </div>
                    <div class="space-y-1">
                        <label
                            class="text-[10px] font-black text-outline block pl-1 uppercase"
                            >本地端口</label
                        >
                        <div :class="wrapperClass('localPort')">
                            <span
                                class="material-symbols-outlined absolute left-3 text-outline"
                                style="font-size: 20px"
                                >lan</span
                            >
                            <input
                                v-model="newRule.localPort"
                                type="text"
                                class="w-full bg-transparent border-none py-3 pl-10 pr-4 text-sm font-medium focus:ring-0 placeholder:text-outline/40 font-mono"
                                placeholder="范围: 1-65535"
                                @input="clearFieldError('localPort')"
                            />
                        </div>
                    </div>
                    <div class="space-y-1">
                        <label
                            class="text-[10px] font-black text-outline block pl-1 uppercase"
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
                            class="text-[10px] font-black text-outline block pl-1 uppercase"
                            >目标设备</label
                        >
                        <div :class="wrapperClass('targetDevice')">
                            <span
                                class="material-symbols-outlined absolute left-3 text-outline pointer-events-none"
                                style="font-size: 20px"
                                >devices</span
                            >
                            <select
                                v-model="newRule.targetDeviceCode"
                                @change="
                                    onDeviceSelect($event.target.value);
                                    clearFieldError('targetDevice');
                                "
                                class="w-full bg-transparent border-none py-3 pl-10 pr-4 text-sm font-medium focus:ring-0 appearance-none"
                            >
                                <option value="" disabled>
                                    请选择目标设备
                                </option>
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
                            <span
                                class="material-symbols-outlined absolute right-3 text-outline pointer-events-none"
                                style="font-size: 18px"
                                >expand_more</span
                            >
                        </div>
                        <p
                            v-if="availableDevices.length === 0"
                            class="text-xs text-outline mt-1"
                        >
                            暂无可用的在线设备
                        </p>
                    </div>
                    <div class="space-y-1">
                        <label
                            class="text-[10px] font-black text-outline block pl-1 uppercase"
                            >目标端口</label
                        >
                        <div :class="wrapperClass('targetPort')">
                            <span
                                class="material-symbols-outlined absolute left-3 text-outline"
                                style="font-size: 20px"
                                >call_received</span
                            >
                            <input
                                v-model="newRule.targetPort"
                                type="text"
                                class="w-full bg-transparent border-none py-3 pl-10 pr-4 text-sm font-medium focus:ring-0 placeholder:text-outline/40 font-mono"
                                placeholder="例如: 80"
                                @input="clearFieldError('targetPort')"
                            />
                        </div>
                    </div>
                </div>
            </section>

            <div
                class="p-4 bg-surface-container-low rounded-xl border-l-4 border-primary text-xs leading-relaxed italic opacity-80"
            >
                注意：确保目标设备防火墙已允许入站流量。建议先测试连通性。
            </div>

            <!-- 验证错误提示 -->
            <p
                v-if="validationError"
                class="text-center text-xs text-red-500 font-bold -mb-2"
            >
                {{ validationError }}
            </p>
        </div>
        <div class="p-4 bg-white border-t border-outline-variant flex gap-4">
            <button
                @click="resetForm"
                :disabled="submitting"
                class="flex-1 py-3 bg-surface-container text-outline font-bold rounded-xl disabled:opacity-40"
            >
                重置
            </button>
            <button
                @click="addRule"
                :disabled="submitting"
                class="flex-[2] py-3 bg-primary text-white font-bold rounded-xl shadow-lg shadow-primary/20 disabled:opacity-40 flex items-center justify-center gap-2"
            >
                <span
                    v-if="submitting"
                    class="w-4 h-4 border-2 border-white/30 border-t-white rounded-full animate-spin"
                ></span>
                {{ submitting ? "创建中..." : "确认创建" }}
            </button>
        </div>
    </div>
</template>
