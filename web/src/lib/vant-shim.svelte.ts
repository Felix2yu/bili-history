/**
 * Vant 命令式 API 的 Svelte 5 兼容实现。
 *
 * 仅保留本仓实际使用/曾使用的五个入口（showNotify/showToast/showDialog/
 * showImagePreview/showLoading），签名与 Vant 4 对齐，内部状态由 VantHost 渲染。
 */
export interface NotifyOptions {
  type?: 'primary' | 'success' | 'warning' | 'danger' | string;
  message?: string;
  duration?: number;
  background?: string;
  color?: string;
  position?: 'top' | 'bottom';
  className?: string;
  onClick?: () => void;
}

export interface NotifyItem {
  id: number;
  type: string;
  message: string;
  background?: string;
  color?: string;
  position: 'top' | 'bottom';
  onClick?: () => void;
}

export interface ToastOptions {
  type?: 'text' | 'success' | 'fail' | 'loading' | string;
  message?: string;
  duration?: number;
  position?: 'top' | 'middle' | 'bottom';
  forbidClick?: boolean;
  loading?: boolean;
}

export interface ToastItem {
  id: number;
  type: string;
  message: string;
  position: 'top' | 'middle' | 'bottom';
  loading: boolean;
  forbidClick: boolean;
}

export interface DialogOptions {
  title?: string;
  message?: string;
  showCancelButton?: boolean;
  confirmButtonText?: string;
  cancelButtonText?: string;
  confirmButtonColor?: string;
  cancelButtonColor?: string;
  messageAlign?: 'left' | 'center' | 'right';
}

export interface DialogItem extends DialogOptions {
  id: number;
}

export interface ImagePreviewItem {
  url: string;
  alt?: string;
}

export interface ImagePreviewOptions {
  images?: Array<string | ImagePreviewItem>;
  startPosition?: number;
  showIndex?: boolean;
  closeable?: boolean;
  loop?: boolean;
}

export const notifyState = $state<{ items: NotifyItem[] }>({ items: [] });
export const toastState = $state<{ toast: ToastItem | null }>({ toast: null });
export const dialogState = $state<{ current: DialogItem | null }>({ current: null });
export const imagePreviewState = $state<{
  open: boolean;
  images: ImagePreviewItem[];
  index: number;
  showIndex: boolean;
  loop: boolean;
}>({
  open: false,
  images: [],
  index: 0,
  showIndex: true,
  loop: true
});

let notifySeq = 0;
const notifyTimers = new Map<number, ReturnType<typeof setTimeout>>();
let toastTimer: ReturnType<typeof setTimeout> | null = null;

function clearToastTimer() {
  if (toastTimer !== null) {
    clearTimeout(toastTimer);
    toastTimer = null;
  }
}

export function closeNotify(id?: number) {
  if (id !== undefined) {
    const timer = notifyTimers.get(id);
    if (timer) {
      clearTimeout(timer);
      notifyTimers.delete(id);
    }
    notifyState.items = notifyState.items.filter((item) => item.id !== id);
    return;
  }
  for (const timer of notifyTimers.values()) clearTimeout(timer);
  notifyTimers.clear();
  notifyState.items = [];
}

export function showNotify(options: NotifyOptions = {}) {
  const id = ++notifySeq;
  const rawType = String(options.type ?? 'primary');
  const type = rawType === 'error' ? 'danger' : rawType;
  const item: NotifyItem = {
    id,
    type,
    message: String(options.message ?? ''),
    background: options.background,
    color: options.color,
    position: options.position === 'bottom' ? 'bottom' : 'top',
    onClick: options.onClick
  };
  notifyState.items = [...notifyState.items, item];

  const duration = options.duration ?? 3000;
  if (duration > 0) {
    const timer = setTimeout(() => closeNotify(id), duration);
    notifyTimers.set(id, timer);
  }
  return id;
}

export function triggerNotify(id: number) {
  const item = notifyState.items.find((entry) => entry.id === id);
  if (item?.onClick) item.onClick();
  closeNotify(id);
}

export function closeToast() {
  clearToastTimer();
  toastState.toast = null;
}

export function showToast(options?: string | ToastOptions) {
  const normalized: ToastOptions =
    typeof options === 'string' ? { message: options } : (options ?? {});
  const type = normalized.type ?? (normalized.loading ? 'loading' : 'text');
  const isText = type === 'text';
  const previous = toastState.toast;
  clearToastTimer();
  const id = (previous?.id ?? 0) + 1;
  toastState.toast = {
    id,
    type,
    message: String(normalized.message ?? ''),
    position: normalized.position ?? 'middle',
    loading: type === 'loading' || Boolean(normalized.loading),
    forbidClick: Boolean(normalized.forbidClick) || !isText
  };

  const duration = normalized.duration ?? 2000;
  if (duration > 0) {
    toastTimer = setTimeout(() => {
      if (toastState.toast?.id === id) closeToast();
    }, duration);
  }
}

export function showLoadingToast(options?: string | ToastOptions) {
  showToast({
    ...(typeof options === 'string' ? { message: options } : (options ?? {})),
    type: 'loading',
    duration: 0,
    forbidClick: true
  });
}

export function showLoading(options?: string | ToastOptions) {
  showLoadingToast(options);
}

export function allowMultipleToast() {
  // 单实例 toast 已足够本仓使用；保留空实现对齐 Vant API 形状
}

export interface DialogResult {
  action: 'confirm' | 'cancel';
}

interface PendingDialog {
  item: DialogItem;
  resolve: (value: 'confirm') => void;
  reject: (reason: Error) => void;
}

const dialogQueue: PendingDialog[] = [];
let dialogSeq = 0;

function openNextDialog() {
  if (dialogState.current) return;
  const next = dialogQueue.shift();
  if (!next) return;
  dialogState.current = next.item;
  pendingDialog = next;
}

let pendingDialog: PendingDialog | null = null;

export function showDialog(options: DialogOptions = {}): Promise<'confirm'> {
  return new Promise<'confirm'>((resolve, reject) => {
    const item: DialogItem = {
      ...options,
      id: ++dialogSeq,
      title: options.title ?? '',
      message: options.message ?? '',
      showCancelButton: options.showCancelButton ?? false,
      confirmButtonText: options.confirmButtonText ?? '确认',
      cancelButtonText: options.cancelButtonText ?? '取消'
    };
    dialogQueue.push({ item, resolve, reject });
    openNextDialog();
  });
}

export function resolveDialog(action: DialogResult['action']) {
  const current = pendingDialog;
  if (!current || !dialogState.current) return;
  dialogState.current = null;
  pendingDialog = null;
  if (action === 'confirm') {
    current.resolve('confirm');
  } else {
    const error = new Error('cancel');
    error.name = 'cancel';
    current.reject(error);
  }
  // 允许调用方在 then/catch 中继续弹下一个确认框
  queueMicrotask(openNextDialog);
}

export function showImagePreview(options?: string | string[] | ImagePreviewOptions) {
  let normalized: ImagePreviewOptions = {};
  if (typeof options === 'string') normalized = { images: [options] };
  else if (Array.isArray(options)) normalized = { images: options };
  else if (options) normalized = options;

  const images: ImagePreviewItem[] = (normalized.images ?? [])
    .map((entry) => {
      if (typeof entry === 'string') return { url: entry };
      if (entry && typeof entry === 'object') {
        return { url: entry.url ?? '', alt: entry.alt };
      }
      return null;
    })
    .filter((entry): entry is ImagePreviewItem => entry !== null && Boolean(entry.url));

  imagePreviewState.images = images;
  imagePreviewState.index = Math.min(
    Math.max(0, normalized.startPosition ?? 0),
    Math.max(0, images.length - 1)
  );
  imagePreviewState.showIndex = normalized.showIndex ?? true;
  imagePreviewState.loop = normalized.loop ?? true;
  imagePreviewState.open = images.length > 0;
}

export function closeImagePreview() {
  imagePreviewState.open = false;
  imagePreviewState.images = [];
  imagePreviewState.index = 0;
}

export function stepImagePreview(delta: number) {
  const total = imagePreviewState.images.length;
  if (total === 0) return;
  if (imagePreviewState.loop) {
    imagePreviewState.index = (imagePreviewState.index + delta + total) % total;
  } else {
    imagePreviewState.index = Math.min(Math.max(0, imagePreviewState.index + delta), total - 1);
  }
}
