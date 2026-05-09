import request from './request';

/**
 * 获取组网设备列表（含虚拟 IP）
 */
export function getMeshDevices() {
  return request.get('/mesh/devices');
}

/**
 * 将设备添加到组网
 * @param {Object} data - { device_id, virtual_ip }
 */
export function addToMesh(data) {
  return request.post('/mesh/devices', data);
}

/**
 * 将设备从组网移除
 * @param {string} id - 组网记录 ID
 */
export function removeFromMesh(id) {
  return request.delete(`/mesh/devices/${id}`);
}

/**
 * 修改设备虚拟 IP
 * @param {string} id - 组网记录 ID
 * @param {Object} data - { virtual_ip }
 */
export function updateMeshDevice(id, data) {
  return request.patch(`/mesh/devices/${id}`, data);
}
