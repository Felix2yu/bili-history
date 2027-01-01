export type ClassValue =
  string | number | boolean | null | undefined | ClassValue[] | Record<string, unknown>;

/** 拼接 class 字符串：支持字符串、数字、条件对象与嵌套数组 */
export function toClass(...values: ClassValue[]): string {
  const classes: string[] = [];
  const append = (value: ClassValue) => {
    if (!value) return;
    if (typeof value === 'string' || typeof value === 'number') {
      classes.push(String(value));
      return;
    }
    if (Array.isArray(value)) {
      for (const item of value) append(item);
      return;
    }
    for (const [key, enabled] of Object.entries(value)) {
      if (enabled) classes.push(key);
    }
  };
  for (const value of values) append(value);
  return classes.join(' ');
}

const UNITLESS_STYLES = new Set([
  'animationIterationCount',
  'aspectRatio',
  'borderImageOutset',
  'borderImageSlice',
  'borderImageWidth',
  'boxFlex',
  'boxFlexGroup',
  'boxOrdinalGroup',
  'columnCount',
  'columns',
  'flex',
  'flexGrow',
  'flexPositive',
  'flexShrink',
  'flexNegative',
  'flexOrder',
  'gridArea',
  'gridRow',
  'gridRowEnd',
  'gridRowSpan',
  'gridRowStart',
  'gridColumn',
  'gridColumnEnd',
  'gridColumnSpan',
  'gridColumnStart',
  'fontWeight',
  'lineClamp',
  'lineHeight',
  'opacity',
  'order',
  'orphans',
  'scale',
  'tabSize',
  'widows',
  'zIndex',
  'zoom',
  'fillOpacity',
  'floodOpacity',
  'stopOpacity',
  'strokeDasharray',
  'strokeDashoffset',
  'strokeMiterlimit',
  'strokeOpacity',
  'strokeWidth',
  '--tw-scale-x',
  '--tw-scale-y'
]);

function hyphenate(styleName: string): string {
  if (styleName.startsWith('--')) return styleName;
  return styleName.replace(/[A-Z]/g, (match) => `-${match.toLowerCase()}`);
}

export type StyleValue = string | Record<string, unknown> | null | undefined | false;

/** 把对象/字符串样式值序列化为内联 style 字符串 */
export function toStyle(...values: StyleValue[]): string {
  const declarations: string[] = [];
  for (const value of values) {
    if (!value) continue;
    if (typeof value === 'string') {
      const trimmed = value.trim();
      if (trimmed) declarations.push(trimmed.replace(/;+$/, ''));
      continue;
    }
    for (const [rawKey, rawValue] of Object.entries(value)) {
      if (rawValue === undefined || rawValue === null || rawValue === false || rawValue === '') {
        continue;
      }
      const key = rawKey.startsWith('--') ? rawKey : hyphenate(rawKey);
      let text = String(rawValue);
      if (typeof rawValue === 'number' && !UNITLESS_STYLES.has(rawKey) && rawValue !== 0) {
        text = `${rawValue}px`;
      }
      declarations.push(`${key}: ${text}`);
    }
  }
  return declarations.join('; ');
}

/** 生成 1..count 的序号数组，用于 `{#each}` 渲染固定次数 */
export function range(count: number): number[] {
  return Array.from({ length: Math.max(0, Number(count) || 0) }, (_, index) => index + 1);
}
