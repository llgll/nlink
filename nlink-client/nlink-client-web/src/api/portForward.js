import request from "./request";

/**
 * 获取端口转发规则列表
 * @param {string} [deviceCode] - 设备 Code（可选，不传则获取当前用户所有规则）
 */
export function getPortForwards(deviceCode) {
  if (deviceCode) {
    return request.get("/rules", { params: { device_code: deviceCode } });
  }
  return request.get("/rules");
}

/**
 * 创建端口转发规则
 * @param {Object} data - { rule_name, local_device_code, local_port, protocol, target_device_code, target_port }
 */
export function addPortForward(data) {
  return request.post("/rules", data);
}

/**
 * 根据规则 Code 获取规则详情
 * @param {string} ruleCode - 规则业务 Code
 */
export function getPortForward(ruleCode) {
  return request.get(`/rules/${ruleCode}`);
}

/**
 * 根据规则 Code 更新规则
 * @param {string} ruleCode - 规则业务 Code
 * @param {Object} data - 更新数据
 */
export function updatePortForward(ruleCode, data) {
  return request.put(`/rules/${ruleCode}`, data);
}

/**
 * 根据规则 Code 删除规则
 * @param {string} ruleCode - 规则业务 Code
 */
export function deletePortForward(ruleCode) {
  return request.delete(`/rules/${ruleCode}`);
}
