import { ref, computed } from "vue";
import { defineStore } from "pinia";
import {
  getPortForwards,
  addPortForward,
  deletePortForward,
  updatePortForward,
} from "../api/portForward";
import { db } from "../db";

export const useRuleStore = defineStore("rule", () => {
  const rules = ref([]);
  const loading = ref(false);
  const activeCount = computed(
    () => rules.value.filter((r) => r.status === "active" || r.enabled).length,
  );

  /**
   * 获取规则列表
   * @param {string} [deviceCode] - 设备 Code（可选，不传则获取当前用户所有规则）
   */
  async function fetchRules(deviceCode) {
    loading.value = true;
    try {
      const res = await getPortForwards(deviceCode);
      const mapped = Array.isArray(res) ? res : [];
      rules.value = mapped;
      // 缓存到本地
      try {
        await db.rules.clear();
        if (mapped.length > 0) {
          await db.rules.bulkAdd(mapped);
        }
      } catch (cacheErr) {
        console.warn("[RuleStore] IndexedDB cache failed:", cacheErr.message);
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
      // 没有指定设备，从本地缓存加载
      rules.value = await db.rules.toArray();
    } finally {
      loading.value = false;
    }
  }

  /**
   * 创建规则
   * @param {Object} data - 规则数据
   * @returns {Promise<Object>} 创建的规则对象
   * @throws {Error} 接口调用失败时抛出错误（已在本地兜底保存）
   */
  async function addRule(data) {
    try {
      const res = await addPortForward(data);
      const newRule = res;
      rules.value.push(newRule);
      await db.rules.add(newRule);
      return newRule;
    } catch (err) {
      // API 失败时添加到本地兜底
      const localRule = { ...data, id: Date.now(), status: "active" };
      rules.value.push(localRule);
      await db.rules.add(localRule);
      throw err;
    }
  }

  /**
   * 删除规则
   * @param {string} ruleCode - 规则业务 Code
   */
  async function removeRule(ruleCode) {
    try {
      await deletePortForward(ruleCode);
    } catch {
      // API 失败时仅删除本地
    }
    rules.value = rules.value.filter(
      (r) => r.rule_code !== ruleCode && r.id !== ruleCode,
    );
    // 清理本地缓存
    const local = await db.rules.where("rule_code").equals(ruleCode).first();
    if (local) await db.rules.delete(local.id);
  }

  /**
   * 更新规则
   * @param {string} ruleCode - 规则业务 Code
   * @param {Object} data - 更新数据
   */
  async function editRule(ruleCode, data) {
    try {
      await updatePortForward(ruleCode, data);
    } catch {
      // API 失败时仅更新本地
    }
    const index = rules.value.findIndex(
      (r) => r.rule_code === ruleCode || r.id === ruleCode,
    );
    if (index !== -1) {
      rules.value[index] = { ...rules.value[index], ...data };
      await db.rules.update(rules.value[index].id, data);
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
    addRuleLocal,
  };
});
