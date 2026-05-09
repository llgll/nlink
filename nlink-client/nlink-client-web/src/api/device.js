import request from './request';

/**
 * 获取当前用户设备列表
 */
export function getDevices() {
  return request.get('/devices');
}

/**
 * 获取单个设备详情
 * @param {string} id - 设备 ID
 */
export function getDevice(id) {
  return request.get(`/devices/${id}`);
}

/**
 * 删除设备
 * @param {string} id - 设备 ID
 */
export function deleteDevice(id) {
  return request.delete(`/devices/${id}`);
}

/**
 * 更新设备信息
 * @param {string} id - 设备 ID
 * @param {Object} data - 更新数据
 */
export function updateDevice(id, data) {
  return request.put(`/devices/${id}`, data);
}
