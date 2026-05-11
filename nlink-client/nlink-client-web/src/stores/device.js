import { ref, computed } from "vue";
import { defineStore } from "pinia";
import {
  getDevices as apiGetDevices,
  deleteDevice as apiDeleteDevice,
  updateDevice as apiUpdateDevice,
} from "../api/device";
import { db } from "../db";

/**
 * 将服务端 DeviceResponse 字段映射为前端 DeviceCard 期望的字段
 */
const OS_MAP = { 1: "Windows", 2: "Linux", 3: "macOS", 4: "Android", 5: "iOS" };

function mapDevice(d) {
  return {
    id: d.id,
    name: d.device_name || d.name || "",
    type: d.type || "device_unknown",
    innerIp: d.lan_ip || d.innerIp || "",
    outerIp: d.public_ip || d.outerIp || "",
    os: OS_MAP[d.os_type] || d.os || "",
    version: d.client_version || d.version || "",
    ipv6: d.ipv6 || "",
    status: (d.status || "offline").toUpperCase(),
    deviceCode: d.device_code || "",
    natType: d.nat_type || "",
    lastSeen: d.last_seen || "",
    createdAt: d.created_at || "",
  };
}

export const useDeviceStore = defineStore("device", () => {
  const devices = ref([]);
  const loading = ref(false);
  const onlineCount = computed(
    () => devices.value.filter((d) => d.status === "ONLINE").length,
  );

  async function fetchDevices() {
    loading.value = true;
    try {
      const res = await apiGetDevices();
      // 拦截器已解包 data，res 即为 { count: N, devices: [...] }
      const rawList = res.devices || (Array.isArray(res) ? res : []);
      const mapped = rawList.map(mapDevice);
      devices.value = mapped;
      // 缓存到本地 IndexedDB（用 mapped 而非 devices.value，避免 Vue reactive proxy 无法克隆）
      try {
        await db.devices.clear();
        if (mapped.length > 0) {
          await db.devices.bulkAdd(mapped);
        }
      } catch (cacheErr) {
        console.warn("[DeviceStore] IndexedDB cache failed:", cacheErr.message);
      }
    } catch (err) {
      // API 失败时从本地缓存加载
      console.error("[DeviceStore] fetch error:", err.message);
      devices.value = await db.devices.toArray();
    } finally {
      loading.value = false;
    }
  }

  async function removeDevice(id) {
    try {
      await apiDeleteDevice(id);
    } catch {
      // API 失败时仅删除本地
    }
    devices.value = devices.value.filter((d) => d.id !== id);
    await db.devices.delete(id);
  }

  async function editDevice(id, data) {
    try {
      await apiUpdateDevice(id, data);
    } catch {
      // API 失败时仅更新本地
    }
    const index = devices.value.findIndex((d) => d.id === id);
    if (index !== -1) {
      devices.value[index] = { ...devices.value[index], ...data };
      await db.devices.update(id, data);
    }
  }

  function addDeviceLocal(device) {
    devices.value.push(device);
  }

  return {
    devices,
    loading,
    onlineCount,
    fetchDevices,
    removeDevice,
    editDevice,
    addDeviceLocal,
  };
});
