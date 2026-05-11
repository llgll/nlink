<script setup>
import { ref, computed, onMounted } from "vue";
import { useRoute } from "vue-router";
import { useRuleStore } from "../stores/rule";
import { useDeviceStore } from "../stores/device";
import RuleCard from "../components/RuleCard.vue";
import AddRuleModal from "../components/AddRuleModal.vue";

const route = useRoute();
const ruleStore = useRuleStore();
const deviceStore = useDeviceStore();
const showAddRule = ref(false);
const deviceCode = computed(() => route.params.deviceCode);
const device = computed(() =>
    deviceStore.devices.find((d) => d.deviceCode === deviceCode.value),
);

onMounted(async () => {
    // 确保设备列表已加载
    if (deviceStore.devices.length === 0) {
        await deviceStore.fetchDevices();
    }
    if (deviceCode.value) {
        await ruleStore.fetchRules(deviceCode.value);
    } else {
        await ruleStore.fetchAllRules();
    }
});

async function handleDelete(ruleCode) {
    if (confirm("确定要删除该规则吗？")) {
        await ruleStore.removeRule(ruleCode);
    }
}
</script>

<template>
    <div class="space-y-4">
        <!-- 加载状态 -->
        <div
            v-if="ruleStore.loading"
            class="text-center py-8 text-outline text-sm"
        >
            加载中...
        </div>

        <!-- 规则列表 -->
        <RuleCard
            v-for="rule in ruleStore.rules"
            :key="rule.id"
            :rule="rule"
            @delete="handleDelete"
        />

        <!-- 空状态 -->
        <div
            v-if="!ruleStore.loading && ruleStore.rules.length === 0"
            class="text-center py-12 text-outline"
        >
            <span
                class="material-symbols-outlined !text-[48px] mb-2 block opacity-30"
                >sync_alt</span
            >
            <p class="text-sm">暂无转发规则，点击上方按钮添加</p>
        </div>

        <!-- FAB 新增按钮 -->
        <div
            class="fixed bottom-20 inset-x-0 flex justify-end max-w-md mx-auto px-4 z-40 pointer-events-none"
        >
            <button
                @click="showAddRule = true"
                class="w-14 h-14 bg-primary text-white rounded-full shadow-2xl flex items-center justify-center active:scale-90 transition-transform pointer-events-auto"
            >
                <span class="material-symbols-outlined !text-[32px]">add</span>
            </button>
        </div>

        <!-- 添加规则弹窗 -->
        <AddRuleModal
            :show="showAddRule"
            :device-code="deviceCode"
            @close="showAddRule = false"
        />
    </div>
</template>
