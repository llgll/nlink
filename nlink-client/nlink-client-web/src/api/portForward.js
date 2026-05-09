import request from './request';

/**
 * 获取设备的端口转发规则列表
 * @param {string} deviceId - 设备 ID
 */
export function getPortForwards(deviceId) {
  return request.get(`/devices/${deviceId}/port-forwards`);
}

/**
 * 添加端口转发规则
 * @param {string} deviceId - 设备 ID
 * @param {Object} data - { name, protocol, port, target_port, target_ip }
 */
export function addPortForward(deviceId, data) {
  return request.post(`/devices/${deviceId}/port-forwards`, data);
}

/**
 * 修改端口转发规则
 * @param {string} deviceId - 设备 ID
 * @param {string} ruleId - 规则 ID
 * @param {Object} data - 更新数据
 */
export function updatePortForward(deviceId, ruleId, data) {
  return request.put(`/devices/${deviceId}/port-forwards/${ruleId}`, data);
}

/**
 * 删除端口转发规则
 * @param {string} deviceId - 设备 ID
 * @param {string} ruleId - 规则 ID
 */
export function deletePortForward(deviceId, ruleId) {
  return request.delete(`/devices/${deviceId}/port-forwards/${ruleId}`);
}

/**
 * 启用/禁用端口转发规则
 * @param {string} deviceId - 设备 ID
 * @param {string} ruleId - 规则 ID
 * @param {Object} data - { enabled: boolean }
 */
export function togglePortForward(deviceId, ruleId, data) {
  return request.patch(`/devices/${deviceId}/port-forwards/${ruleId}`, data);
}
