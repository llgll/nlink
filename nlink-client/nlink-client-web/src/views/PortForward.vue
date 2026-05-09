<script setup>
import { ref } from 'vue';
import { useRuleStore } from '../stores/rule';
import RuleCard from '../components/RuleCard.vue';
import AddRuleModal from '../components/AddRuleModal.vue';

const ruleStore = useRuleStore();
const showAddRule = ref(false);

async function handleDelete(ruleId) {
  if (confirm('确定要删除该规则吗？')) {
    await ruleStore.removeRule(null, ruleId);
  }
}
</script>

<template>
  <div class="space-y-4">
    <!-- 统计卡片 -->
    <section class="bg-white border border-outline-variant p-4 rounded-xl flex justify-between items-center shadow-sm">
      <div>
        <p class="text-[10px] text-outline font-bold uppercase mb-1">活跃规则</p>
        <p class="text-2xl font-bold text-primary">{{ ruleStore.activeCount }}</p>
      </div>
      <div class="text-right">
        <p class="text-[10px] text-outline font-bold uppercase mb-1">流量趋势</p>
        <div class="flex items-center gap-1 text-secondary text-xs font-bold">
          <span class="material-symbols-outlined !text-[16px]">trending_up</span> 12.4 GB
        </div>
      </div>
    </section>

    <!-- 加载状态 -->
    <div v-if="ruleStore.loading" class="text-center py-8 text-outline text-sm">加载中...</div>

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
      <span class="material-symbols-outlined !text-[48px] mb-2 block opacity-30">sync_alt</span>
      <p class="text-sm">暂无转发规则，点击右下角按钮添加</p>
    </div>

    <!-- 安全提醒 -->
    <div class="bg-primary-fixed p-4 rounded-xl flex items-start gap-4 ring-1 ring-primary/20">
      <span class="material-symbols-outlined text-primary">info</span>
      <div>
        <p class="text-[11px] font-bold text-primary mb-1 uppercase tracking-wider">安全提醒</p>
        <p class="text-xs text-on-surface-variant leading-relaxed opacity-80">
          所有公网暴露端口建议开启双重认证，并定期检查未使用的转发规则。
        </p>
      </div>
    </div>

    <!-- FAB 按钮 -->
    <button
      @click="showAddRule = true"
      class="fixed bottom-20 right-6 w-14 h-14 bg-primary text-white rounded-full shadow-2xl flex items-center justify-center z-40 active:scale-90 transition-transform"
    >
      <span class="material-symbols-outlined !text-[32px]">add</span>
    </button>

    <!-- 添加规则弹窗 -->
    <AddRuleModal :show="showAddRule" @close="showAddRule = false" />
  </div>
</template>
