/** 在 effect 中递归读取代理对象，以订阅深层属性变化（等价于深层依赖收集） */
export function trackDeep(value: unknown, seen = new WeakSet<object>()): void {
  if (value === null || typeof value !== 'object') return;
  if (seen.has(value)) return;
  seen.add(value);
  if (Array.isArray(value)) {
    for (const item of value) trackDeep(item, seen);
    return;
  }
  for (const key of Object.keys(value)) {
    trackDeep((value as Record<string, unknown>)[key], seen);
  }
}
