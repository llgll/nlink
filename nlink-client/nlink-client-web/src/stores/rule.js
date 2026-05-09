import { ref, computed } from 'vue';
import { defineStore } from 'pinia';
import {
  getPortForwards,
  addPortForward,
  deletePortForward,
  updatePortForward,
  togglePortForward,
} from '../api/portForward';
import { db } from '../db';

export const useRuleStore = defineStore('rule', () => {
  const rules = ref([]);
  const loading = ref(false);
  const activeCount = computed(() =>
    rules.value.filter((r) => r.status === 'active' || r.enabled).length
  );

  async function fetchRules(deviceId) {
    loading.value = true;
    try {
      const res = await getPortForwards(deviceId);
      const mapped = Array.isArray(res) ? res : [];
      rules.value = mapped;
      // 缓存到本地
      try {
        await db.rules.clear();
        if (mapped.length > 0) {
          await db.rules.bulkAdd(mapped);
        }
      } catch (cacheErr) {
        console.warn('[RuleStore] IndexedDB cache failed:', cacheErr.message);
      }
    } catch {
      // API 失败时从本地缓存加载
      rules.value = await db.rules.toArray();
    } finally {
      loading.value = false;
    }
  }

  async function fetchAllRules() {
    loading.value = true;
    try {
      // 如果没有指定设备，尝试从本地加载
      rules.value = await db.rules.toArray();
    } finally {
      loading.value = false;
    }
  }

  async function addRule(deviceId, data) {
    try {
      const res = await addPortForward(deviceId, data);
      // 拦截器已解包 data，res 即为 rule 对象
      const newRule = res;
      rules.value.push(newRule);
      await db.rules.add(newRule);
      return newRule;
    } catch {
      // API 失败时添加到本地
      const localRule = { ...data, id: Date.now(), status: 'active' };
      rules.value.push(localRule);
      await db.rules.add(localRule);
      return localRule;
    }
  }

  async function removeRule(deviceId, ruleId) {
    try {
      await deletePortForward(deviceId, ruleId);
    } catch {
      // API 失败时仅删除本地
    }
    rules.value = rules.value.filter((r) => r.id !== ruleId);
    await db.rules.delete(ruleId);
  }

  async function editRule(deviceId, ruleId, data) {
    try {
      await updatePortForward(deviceId, ruleId, data);
    } catch {
      // API 失败时仅更新本地
    }
    const index = rules.value.findIndex((r) => r.id === ruleId);
    if (index !== -1) {
      rules.value[index] = { ...rules.value[index], ...data };
      await db.rules.update(ruleId, data);
    }
  }

  async function toggleRule(deviceId, ruleId, enabled) {
    try {
      await togglePortForward(deviceId, ruleId, { enabled });
    } catch {
      // API 失败时仅更新本地
    }
    const index = rules.value.findIndex((r) => r.id === ruleId);
    if (index !== -1) {
      const status = enabled ? 'active' : 'inactive';
      rules.value[index] = { ...rules.value[index], enabled, status };
      await db.rules.update(ruleId, { enabled, status });
    }
  }

  function addRuleLocal(rule) {
    rules.value.push(rule);
  }

  return {
    rules,
    loading,
    activeCount,
    fetchRules,
    fetchAllRules,
    addRule,
    removeRule,
    editRule,
    toggleRule,
    addRuleLocal,
  };
});
