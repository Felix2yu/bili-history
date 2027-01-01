import { ApiError, createHttpClient } from './http-client';

const DEFAULT_URL =
  (typeof import.meta !== 'undefined' && import.meta.env?.VITE_DEFAULT_BACKEND_URL) || '/api';

const getBaseUrl = () => {
  try {
    return localStorage.getItem('baseUrl') || DEFAULT_URL;
  } catch {
    return DEFAULT_URL;
  }
};

const BASE_URL = getBaseUrl();

// 服务器地址列表
export const SERVER_URLS = [
  '/api',
  'http://127.0.0.1:8899',
  'http://localhost:8899',
  'http://0.0.0.0:8899'
];

if (!SERVER_URLS.includes(DEFAULT_URL)) {
  SERVER_URLS.unshift(DEFAULT_URL);
}

// 设置服务器地址
export const setBaseUrl = (url) => {
  localStorage.setItem('baseUrl', url);
  updateInstanceBaseUrl(url);
  try {
    const event = new CustomEvent('api-baseurl-updated', { detail: { url } });
    window.dispatchEvent(event);
  } catch (error) {
    console.error('触发API BaseURL更新事件失败:', error);
  }
  window.location.reload();
};

// 重置服务器地址
export const resetBaseUrl = () => {
  localStorage.removeItem('baseUrl');
  window.location.reload();
};

// 获取当前服务器地址
export const getCurrentBaseUrl = () => {
  return getBaseUrl();
};

// 更新 axios 兼容实例的 baseURL
export const updateInstanceBaseUrl = (newBaseUrl) => {
  instance.defaults.baseURL = newBaseUrl;
};

const resolveStandardErrorMessage = (ctx) => {
  const body = ctx.json;
  if (body && typeof body === 'object') {
    if (typeof body.message === 'string' && body.message) return body.message;
    if (typeof body.error === 'string' && body.error) return body.error;
  }
  return undefined;
};

const standardHttpClient = createHttpClient({
  baseUrl: BASE_URL,
  timeoutMs: 15000,
  credentials: 'same-origin',
  resolveErrorMessage: resolveStandardErrorMessage
});

// responseType='text' 的调用方（弹幕文件等）要求拿到原始文本而不是 JSON 解析结果
const textHttpClient = createHttpClient({
  baseUrl: BASE_URL,
  timeoutMs: 15000,
  credentials: 'same-origin',
  resolveErrorMessage: resolveStandardErrorMessage,
  normalize: (ctx) => ctx.text
});

const appendQueryParams = (path, params) => {
  if (!params) return path;
  const search = new URLSearchParams();
  Object.entries(params).forEach(([key, value]) => {
    if (value !== undefined && value !== null) search.append(key, String(value));
  });
  const query = search.toString();
  if (!query) return path;
  return `${path}${path.includes('?') ? '&' : '?'}${query}`;
};

const toAxiosLikeError = (error) => {
  if (!(error instanceof ApiError)) return error;
  const axiosLikeError = new Error(error.message);
  axiosLikeError.name = 'AxiosError';
  axiosLikeError.response = {
    status: error.status,
    statusText: '',
    data: error.body
  };
  axiosLikeError.request = {};
  return axiosLikeError;
};

export const standardRequest = (path, options = {}) => {
  return standardHttpClient.request(path, options);
};

const buildRequestInit = (config) => {
  const method = String(config.method || 'get').toUpperCase();
  const path = appendQueryParams(config.url || '', config.params);
  const headers = { ...(config.headers || {}) };
  let body = config.data;

  if (body !== undefined && body !== null && typeof body === 'object') {
    if (
      !(typeof FormData !== 'undefined' && body instanceof FormData) &&
      !(typeof URLSearchParams !== 'undefined' && body instanceof URLSearchParams) &&
      !(typeof Blob !== 'undefined' && body instanceof Blob)
    ) {
      body = JSON.stringify(body);
      if (!Object.keys(headers).some((key) => key.toLowerCase() === 'content-type')) {
        headers['Content-Type'] = 'application/json';
      }
    }
  }

  return { method, path, headers, body };
};

const fetchBlobResponse = async (config) => {
  const { method, path, headers, body } = buildRequestInit(config);
  const baseUrl = instance.defaults.baseURL || BASE_URL;
  const url = /^https?:\/\//i.test(path) ? path : `${String(baseUrl).replace(/\/+$/, '')}${path}`;
  const signals = [];
  if (config.timeout > 0) signals.push(AbortSignal.timeout(config.timeout));
  if (config.signal) signals.push(config.signal);
  const signal =
    signals.length === 0 ? undefined : signals.length === 1 ? signals[0] : AbortSignal.any(signals);

  let response;
  try {
    response = await fetch(url, {
      method,
      headers,
      body: body === undefined || body === null ? undefined : body,
      credentials: 'same-origin',
      signal
    });
  } catch (error) {
    if (config.signal?.aborted) throw error;
    throw new ApiError({
      status: 0,
      code: 'NETWORK',
      message: error instanceof Error ? error.message : '网络请求失败'
    });
  }

  if (!response.ok) {
    const text = await response.text();
    let parsed;
    try {
      parsed = JSON.parse(text);
    } catch {
      parsed = undefined;
    }
    let message = `HTTP ${response.status}`;
    if (parsed && typeof parsed === 'object') {
      if (typeof parsed.message === 'string' && parsed.message) message = parsed.message;
      else if (typeof parsed.error === 'string' && parsed.error) message = parsed.error;
      else if (typeof parsed.detail === 'string' && parsed.detail) message = parsed.detail;
    }
    throw toAxiosLikeError(
      new ApiError({ status: response.status, message, body: parsed !== undefined ? parsed : text })
    );
  }

  const headersObj = {};
  response.headers.forEach((value, key) => {
    headersObj[key] = value;
  });
  return {
    data: await response.blob(),
    status: response.status,
    statusText: response.statusText,
    headers: headersObj,
    config
  };
};

export const standardAxiosRequest = async (config = {}) => {
  if (config.responseType === 'blob') {
    try {
      return await fetchBlobResponse(config);
    } catch (error) {
      throw toAxiosLikeError(error);
    }
  }

  const { method, path, headers, body } = buildRequestInit(config);
  const client = config.responseType === 'text' ? textHttpClient : standardHttpClient;

  try {
    const data = await client.request(path, {
      method,
      headers,
      body,
      signal: config.signal,
      timeoutMs: config.timeout
    });
    return { data, status: 200, statusText: 'OK', headers: {}, config };
  } catch (error) {
    throw toAxiosLikeError(error);
  }
};

// axios 兼容实例：方法签名/返回值形状与 axios 保持一致，传输层走 http-client 预置
export const instance = {
  defaults: {
    baseURL: BASE_URL,
    timeout: 15000
  },
  get(url, config = {}) {
    return standardAxiosRequest({ ...config, method: 'GET', url });
  },
  delete(url, config = {}) {
    return standardAxiosRequest({ ...config, method: 'DELETE', url });
  },
  post(url, data, config = {}) {
    return standardAxiosRequest({ ...config, method: 'POST', url, data });
  },
  put(url, data, config = {}) {
    return standardAxiosRequest({ ...config, method: 'PUT', url, data });
  },
  patch(url, data, config = {}) {
    return standardAxiosRequest({ ...config, method: 'PATCH', url, data });
  }
};

// 历史记录相关接口
export const getBiliHistory2024 = (
  page,
  size,
  sortOrder,
  tagName,
  mainCategory,
  dateRange,
  useLocalImages = false,
  business = '',
  signal
) => {
  return instance.get(`/history/all`, {
    params: {
      page,
      size,
      sort_order: sortOrder,
      tag_name: tagName,
      main_category: mainCategory,
      date_range: dateRange,
      use_local_images: useLocalImages,
      business: business
    },
    signal
  });
};

export const getHistoryDates = () => {
  return instance.get(`/history/dates`);
};

export const searchBiliHistory2024 = (
  search,
  searchType = 'all',
  page = 1,
  size = 30,
  useLocalImages = false,
  useSessdata = true
) => {
  return instance.get(`/history/search`, {
    params: {
      page,
      size,
      search,
      search_type: searchType,
      use_local_images: useLocalImages,
      use_sessdata: useSessdata
    }
  });
};

// 获取可用年份列表
export const getAvailableYears = () => {
  return instance.get(`/history/available-years`);
};

// 分类相关接口
export const getVideoCategories = () => {
  return instance.get(`/categories/categories`); // 使用新的分类接口
};

export const getMainCategories = () => {
  return instance.get(`/categories/main-categories`);
};

// 观看时间分析相关接口已拆分为以下独立接口：
// - getViewingMonthlyStats: 月度统计分析
// - getViewingWeeklyStats: 周度统计分析
// - getViewingTimeSlots: 时段分析
// - getViewingContinuity: 观看连续性分析
// 更多维度接口将逐步添加...

// 获取月度观看统计分析
export const getViewingMonthlyStats = (year, useCache = true) => {
  return instance.get(`/viewing/monthly-stats`, {
    params: {
      year,
      use_cache: useCache
    }
  });
};

// 获取周度观看统计分析
export const getViewingWeeklyStats = (year, useCache = true) => {
  return instance.get(`/viewing/weekly-stats`, {
    params: {
      year,
      use_cache: useCache
    }
  });
};

// 获取时段观看分析
export const getViewingTimeSlots = (year, useCache = true) => {
  return instance.get(`/viewing/time-slots`, {
    params: {
      year,
      use_cache: useCache
    }
  });
};

// 获取观看连续性分析
export const getViewingContinuity = (year, useCache = true) => {
  return instance.get(`/viewing/continuity`, {
    params: {
      year,
      use_cache: useCache
    }
  });
};

// 获取重复观看分析
export const getViewingWatchCounts = (year, useCache = true) => {
  return instance.get(`/viewing/watch-counts`, {
    params: {
      year,
      use_cache: useCache
    }
  });
};

// 获取视频完成率分析
export const getViewingCompletionRates = (year, useCache = true) => {
  return instance.get(`/viewing/completion-rates`, {
    params: {
      year,
      use_cache: useCache
    }
  });
};

// 获取UP主完成率分析
export const getViewingAuthorCompletion = (year, useCache = true) => {
  return instance.get(`/viewing/author-completion`, {
    params: {
      year,
      use_cache: useCache
    }
  });
};

// 获取标签分析
export const getViewingTagAnalysis = (year, useCache = true) => {
  return instance.get(`/viewing/tag-analysis`, {
    params: {
      year,
      use_cache: useCache
    }
  });
};

// 获取视频时长分析
export const getViewingDurationAnalysis = (year, useCache = true) => {
  return instance.get(`/viewing/duration-analysis`, {
    params: {
      year,
      use_cache: useCache
    }
  });
};

// 原始的观看时间分析接口已删除，现在使用拆分后的独立接口

// 获取观看行为数据分析（年度总览）
// 注意路径是 /viewing/ 而不是 /viewing/viewing/：后者在后端不存在，
// 之前一直 404，概览页的结论文案因此从未渲染出来。
export const getViewingBehavior = async (year, useCache = false) => {
  return instance.get(`/viewing/`, {
    params: {
      year,
      use_cache: useCache
    }
  });
};

/**
 * 一次取回分析页需要的全部模块。
 * 后端把十个年度模块 + 三个跨年份模块合并成一个响应，前端只发一次请求。
 */
export const getViewingBundle = async (year, useCache = true) => {
  return instance.get(`/viewing/overview`, {
    params: {
      year,
      use_cache: useCache
    }
  });
};

// 获取热力图数据（日期 -> 观看数量）
export const getHeatmapData = async (year) => {
  return instance.get(`/heatmap/data`, {
    params: { year }
  });
};

// 获取点赞分析数据
export const getLikesAnalysis = async () => {
  return instance.get('/viewing/likes-analysis');
};

// 获取收藏分析数据
export const getFavoritesAnalysis = async () => {
  return instance.get('/viewing/favorites-analysis');
};

// 获取稍后再看分析数据
export const getWatchLaterAnalysis = async () => {
  return instance.get('/viewing/watchlater-analysis');
};

// 实时更新历史记录
export const updateBiliHistoryRealtime = (syncDeleted = false) => {
  return instance
    .get(`/fetch/bili-history-realtime`, {
      params: {
        sync_deleted: syncDeleted
      }
    })
    .then((response) => {
      // 检查响应格式
      if (!response.data) {
        throw new Error('响应数据格式错误');
      }

      // 如果返回未找到本地历史记录错误，则调用完整获取接口
      if (response.data.status === 'error' && response.data.message === '未找到本地历史记录') {
        return getBiliHistory();
      }

      return response;
    })
    .catch((error) => {
      console.error('API 请求错误:', error);
      // 重新抛出错误，让调用者处理
      throw error;
    });
};

// 获取完整历史记录
export const getBiliHistory = () => {
  return instance
    .get('/fetch/bili-history')
    .then(async (response) => {
      // 检查响应格式
      if (!response.data) {
        throw new Error('响应数据格式错误');
      }

      // 如果获取历史记录成功，调用导入SQLite接口
      if (response.data.status === 'success') {
        try {
          await importSqliteData();
          // 1秒后刷新页面，让用户看到成功提示
          setTimeout(() => {
            window.location.reload();
          }, 1000);
        } catch (error) {
          console.error('导入SQLite失败:', error);
          // 即使导入失败也返回历史记录的响应
        }
      }

      return response;
    })
    .catch((error) => {
      console.error('获取历史记录失败:', error);
      throw error;
    });
};

// 获取每日视频统计
export const getDailyStats = async (date, year) => {
  return instance.get(`/daily/daily-count`, {
    params: {
      date,
      year
    }
  });
};

/**
 * 批量获取多个日期的观看统计。
 * 列表页一屏可能有上百个不同日期，逐日请求会把接口打成 N+1；
 * 这里合并成一次请求，后端用一次区间聚合返回全部。
 * @param {number|string} year
 * @param {string[]} dates MMDD 形式
 */
export const getDailyStatsBatch = async (year, dates) => {
  return instance.post(`/daily/batch-counts`, {
    year: String(year),
    dates
  });
};

// 导入SQLite数据
export const importSqliteData = () => {
  return instance.post(`/importSqlite/import_data_sqlite`);
};

// 导出相关接口
// 导出历史记录到Excel
export const exportHistory = (options = {}) => {
  // 只传递非空参数
  const params = {};

  // 年份参数
  if (options.year !== undefined && options.year !== null) {
    params.year = options.year;
  }

  // 月份参数
  if (options.month !== undefined && options.month !== null) {
    params.month = options.month;
  }

  // 开始日期参数
  if (options.start_date) {
    params.start_date = options.start_date;
  }

  // 结束日期参数
  if (options.end_date) {
    params.end_date = options.end_date;
  }

  console.log('导出参数:', params);

  return instance
    .post('/export/export_history', null, {
      params,
      responseType: 'blob'
    })
    .then((response) => {
      // 创建blob链接并下载
      const blob = new Blob([response.data], {
        type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet'
      });
      const url = window.URL.createObjectURL(blob);
      const link = document.createElement('a');
      link.href = url;
      link.setAttribute('download', 'bilibili_history.xlsx');
      document.body.appendChild(link);
      link.click();
      document.body.removeChild(link);
      window.URL.revokeObjectURL(url);
      return { success: true };
    });
};

// 下载SQLite数据库
export const downloadDatabase = () => {
  return instance
    .get('/export/download_db', {
      responseType: 'blob',
      headers: {
        Accept: 'application/x-sqlite3'
      }
    })
    .then((response) => {
      // 创建blob链接并下载
      const blob = new Blob([response.data], {
        type: 'application/x-sqlite3'
      });
      const url = window.URL.createObjectURL(blob);
      const link = document.createElement('a');
      link.href = url;
      link.setAttribute('download', 'bilibili_history.db');
      document.body.appendChild(link);
      link.click();
      document.body.removeChild(link);
      window.URL.revokeObjectURL(url);
      return response;
    });
};

// 登录相关接口
// 生成登录二维码
export const generateLoginQRCode = () => {
  return instance.get('/login/qrcode/generate');
};

// 获取二维码图片URL
export const getQRCodeImageURL = () => {
  return `${BASE_URL}/login/qrcode/image`;
};

// 获取二维码图片（返回blob URL）
export const getQRCodeImageBlob = async () => {
  try {
    const response = await instance.get('/login/qrcode/image', {
      responseType: 'blob'
    });

    // 创建blob URL
    const blob = new Blob([response.data], {
      type: response.headers['content-type'] || 'image/png'
    });
    return URL.createObjectURL(blob);
  } catch (error) {
    console.error('获取二维码图片失败:', error);
    throw error;
  }
};

// 轮询二维码状态
export const pollQRCodeStatus = (qrcodeKey) => {
  return instance.get('/login/qrcode/poll', {
    params: {
      qrcode_key: qrcodeKey
    }
  });
};

// 退出登录
export const logout = () => {
  return instance.post('/login/logout');
};

// 获取登录状态
export const getLoginStatus = () => {
  return instance.get('/login/check');
};

// 批量删除历史记录
export const batchDeleteHistory = (items) => {
  return instance.delete('/delete/batch-delete', {
    data: items // 直接发送数组，不要包装在 items 对象中
  });
};

// 删除B站历史记录
export const deleteBilibiliHistory = (kid, syncToBilibili = true) => {
  return instance.delete(`/bilibili/history/single`, {
    params: {
      kid
    },
    data: {
      sync_to_bilibili: syncToBilibili
    }
  });
};

// 批量删除B站历史记录
export const batchDeleteBilibiliHistory = (items) => {
  return instance.delete('/bilibili/history/batch', {
    data: {
      items
    }
  });
};

// =============================
// 热门视频数据清理（按年分库）
// =============================

/**
 * 获取热门视频数据库可用年份（降序）
 * GET /bilibili/popular/years
 * @returns {Promise<any>}
 */
export const getPopularCleanupYears = () => {
  return instance.get('/bilibili/popular/years');
};

// 数据库管理相关接口
// 重置数据库
export const resetDatabase = () => {
  return instance.post('/history/reset-database');
};

// 备注相关接口
// 更新视频备注
export const updateVideoRemark = (bvid, viewAt, remark) => {
  return instance.post('/history/update-remark', {
    bvid,
    view_at: viewAt,
    remark
  });
};

// 批量获取视频备注
export const batchGetRemarks = (records) => {
  return instance.post('/history/batch-remarks', {
    items: records
  });
};

// 获取所有备注记录
export const getAllRemarks = (page = 1, size = 10, sortOrder = 0) => {
  return instance.get('/history/remarks', {
    params: {
      page,
      size,
      sort_order: sortOrder
    }
  });
};

// 图片管理相关接口
// 获取图片下载状态
export const getImagesStatus = () => {
  return standardAxiosRequest({ method: 'GET', url: '/images/status' });
};

// 开始下载图片
export const startImagesDownload = (year = null, useSessdata = true) => {
  return standardAxiosRequest({
    method: 'POST',
    url: '/images/start',
    params: {
      year,
      use_sessdata: useSessdata
    }
  });
};

// 停止下载图片
export const stopImagesDownload = () => {
  return standardAxiosRequest({ method: 'POST', url: '/images/stop' });
};

// 清空图片
export const clearImages = () => {
  return standardAxiosRequest({ method: 'POST', url: '/images/clear' });
};

// SSE 下载流：后端每条 data 是一个 JSON 事件（log / progress / done）。
// onMessage 继续收文本，onEvent 收结构化进度；纯文本帧按旧协议直接透出。
async function readSseStream(response, { onMessage, onEvent } = {}) {
  const reader = response.body.getReader();
  const decoder = new TextDecoder();
  let buffer = '';

  const dispatch = (raw) => {
    if (!raw || raw === 'close') return;
    let event;
    try {
      event = JSON.parse(raw);
    } catch {
      if (onMessage) onMessage(raw);
      return;
    }
    if (typeof event !== 'object' || event === null) {
      if (onMessage) onMessage(raw);
      return;
    }
    if (onEvent) onEvent(event);
    if (onMessage && event.text) onMessage(event.text);
  };

  const consume = (chunk, flush) => {
    buffer += chunk;
    const lines = buffer.split('\n');
    buffer = flush ? '' : lines.pop();
    for (const line of lines) {
      if (line.startsWith('data: ')) dispatch(line.substring(6).trim());
    }
    if (flush && buffer.startsWith('data: ')) {
      dispatch(buffer.substring(6).trim());
    }
    buffer = '';
  };

  while (true) {
    const { value, done } = await reader.read();
    if (done) break;
    consume(decoder.decode(value, { stream: true }), false);
  }
  consume(decoder.decode(), true);
}

const downloadHeaders = () => {
  const headers = { 'Content-Type': 'application/json' };
  const apiKey = localStorage.getItem('apiKey');
  if (apiKey) headers['X-API-Key'] = apiKey;
  return headers;
};

// postSse 发起一次下载并消费事件流；signal 用于取消（服务端随连接断开中止下载）。
const postSse = async (path, body, { onMessage, onEvent, signal } = {}) => {
  const response = await fetch(`${BASE_URL}${path}`, {
    method: 'POST',
    headers: downloadHeaders(),
    body: JSON.stringify(body),
    signal
  });

  if (!response.ok) {
    const errorData = await response.json().catch(() => ({}));
    throw new Error(errorData.detail || '下载请求失败');
  }

  await readSseStream(response, { onMessage, onEvent });
};

// downloadPayload 把界面选项映射成后端下载请求体，四个下载入口共用。
const downloadPayload = (options = {}) => {
  const {
    sessdata,
    downloadCover = true,
    onlyAudio = false,
    videoQuality = 0,
    videoCodec = '',
    audioQuality = 0,
    page = 0,
    batch = false,
    collection = false,
    danmaku = false,
    subtitle = false,
    rateLimit = '',
    download_cover,
    only_audio,
    ...rest
  } = options;

  return {
    sessdata,
    // 兼容旧调用方已用 snake_case 传参的情况，显式传参优先。
    download_cover: download_cover ?? downloadCover,
    only_audio: only_audio ?? onlyAudio,
    video_quality: videoQuality,
    video_codec: videoCodec,
    audio_quality: audioQuality,
    page,
    batch,
    collection,
    danmaku,
    subtitle,
    rate_limit: rateLimit,
    ...rest
  };
};

// 下载单个视频（url 可以是 BV 号、完整链接或番剧链接）
export const downloadVideo = async (url, options = {}, callbacks = {}) => {
  const { signal, ...payload } = options;
  return postSse(
    '/download/download_video',
    { url, ...downloadPayload(payload) },
    { ...callbacks, signal }
  );
};

// 检查 FFmpeg 安装状态
export const checkFFmpeg = () => {
  return instance.get('/download/check_ffmpeg');
};

// 计划任务管理相关接口
export const getAllSchedulerTasks = (params = {}) => {
  return instance
    .get('/scheduler/tasks', { params })
    .then((response) => {
      return response;
    })
    .catch((error) => {
      console.error('getAllSchedulerTasks API错误:', error);
      throw error;
    });
};

export const getSchedulerTaskDetail = (taskId, params = {}) => {
  return instance
    .get(`/scheduler/tasks`, {
      params: {
        task_id: taskId,
        include_subtasks: true, // 默认包含子任务
        ...params
      }
    })
    .then((response) => {
      return response;
    })
    .catch((error) => {
      console.error('API - 获取任务详情出错:', error);
      throw error;
    });
};

export const createSchedulerTask = (taskData) => {
  return instance.post('/scheduler/tasks', taskData);
};

export const updateSchedulerTask = (taskId, taskData) => {
  return instance.put(`/scheduler/tasks/${encodeURIComponent(taskId)}`, taskData);
};

export const deleteSchedulerTask = (taskId) => {
  return instance.delete(`/scheduler/tasks/${encodeURIComponent(taskId)}`);
};

export const executeSchedulerTask = (taskId, options = {}) => {
  return instance.post(`/scheduler/tasks/${encodeURIComponent(taskId)}/execute`, options);
};

// 子任务管理接口
export const addSubTask = (taskId, subTaskData) => {
  console.log('调用addSubTask API:', { taskId, subTaskData });
  return instance
    .post(`/scheduler/tasks/${encodeURIComponent(taskId)}/subtasks`, subTaskData)
    .then((response) => {
      console.log('addSubTask API响应:', response);
      return response;
    })
    .catch((error) => {
      console.error('addSubTask API错误:', error);
      throw error;
    });
};

export const deleteSubTask = (taskId, subTaskId) => {
  return instance.delete(
    `/scheduler/tasks/${encodeURIComponent(taskId)}/subtasks/${encodeURIComponent(subTaskId)}`
  );
};

// 获取任务历史记录
export const getTaskHistory = ({
  task_id = null,
  include_subtasks = true,
  status = null,
  start_date = null,
  end_date = null,
  page = 1,
  page_size = 20
}) => {
  return instance.get(`/scheduler/tasks/history`, {
    params: {
      task_id,
      include_subtasks,
      status,
      start_date,
      end_date,
      page,
      page_size
    }
  });
};

// 系统接口
export const getAvailableEndpoints = () => {
  return instance.get('/scheduler/available-endpoints');
};

// 启用/禁用任务
export const setTaskEnabled = (taskId, enabled) => {
  return instance.post(`/scheduler/tasks/${encodeURIComponent(taskId)}/enable`, {
    enabled
  });
};

// 通知配置相关接口
export const getNotifyConfig = () => {
  return instance.get('/config/notify');
};

export const updateNotifyConfig = (config) => {
  return instance.post('/config/notify', config);
};

export const testNotifyPush = () => {
  return instance.post('/config/notify/test');
};

// MCP配置相关接口
export const getMcpConfig = () => {
  return instance
    .get('/config/mcp-config')
    .then((response) => {
      console.log('MCP配置API响应成功:', response);
      return response;
    })
    .catch((error) => {
      console.error('MCP配置API错误:', error);
      throw error;
    });
};

export const updateMcpConfig = (config) => {
  return instance
    .post('/config/mcp-config', config)
    .then((response) => {
      console.log('更新MCP配置API响应成功:', response);
      return response;
    })
    .catch((error) => {
      console.error('更新MCP配置API错误:', error);
      throw error;
    });
};

// API安全相关接口已移除

// 检查视频是否已下载（按 BV 号，产物文件名里带 BV）
// 列表页一次要查上万个 bvid，塞进查询串会超过 nginx 的请求头缓冲，改走 POST。
export const checkVideoDownload = (bvids) => {
  const list = Array.isArray(bvids) ? bvids : String(bvids || '').split(',');
  const cleaned = list.map((bvid) => String(bvid).trim()).filter(Boolean);
  if (cleaned.length === 0) {
    return Promise.resolve({ data: { status: 'success', data: {} } });
  }
  return instance.post(`/download/check_video_download`, { bvids: cleaned });
};

// 获取已下载视频列表
export const getDownloadedVideos = (searchTerm = '', page = 1, limit = 20) => {
  return instance.get(`/download/list_downloaded_videos`, {
    params: {
      search_term: searchTerm,
      page,
      limit
    }
  });
};

/**
 * 删除已下载的视频
 * @param {number|null} cid 视频的CID，若为null则必须指定directory
 * @param {boolean} deleteDirectory 是否删除整个目录，默认为false（只删除视频文件）
 * @param {string|null} directory 可选，指定要删除文件的目录路径
 *                               若提供则在该目录中查找和删除文件
 *                               对于从收藏夹下载的视频，由于没有CID，
 *                               可以设置cid为null并通过directory参数指定目录路径
 * @returns {Promise<object>} 包含删除结果信息的响应
 */
export const deleteDownloadedVideo = (bvid, deleteDirectory = false, directory = null) => {
  return instance.delete(`/download/delete_downloaded_video`, {
    params: {
      bvid,
      delete_directory: deleteDirectory,
      directory: directory
    }
  });
};

// 服务器健康检查
export const checkServerHealth = () => {
  return instance.get('/health');
};

/**
 * 获取视频流地址
 * @param {string} file_path 视频文件路径
 * @returns {string} 视频流URL
 */
export const getVideoStream = (file_path) => {
  if (!file_path) return '';
  const baseUrl = instance.defaults.baseURL;

  // 构建基本URL
  return `${baseUrl}/download/stream_video?file_path=${encodeURIComponent(file_path)}&t=${Date.now()}`;
};

/**
 * 获取弹幕文件内容
 * @param {string} file_path 视频成品路径或弹幕文件路径，sidecar 命名由后端解析
 * @param {string} bvid 仅知 BV 号时用于在下载目录检索弹幕文件
 * @returns {Promise<Object>} 响应对象
 */
export const getDanmakuFile = async (file_path = '', bvid = '') => {
  try {
    const params = {};
    if (file_path) params.file_path = file_path;
    if (bvid) params.bvid = bvid;

    return await instance.get(`/download/stream_danmaku`, {
      params,
      responseType: 'text' // 获取纯文本格式的弹幕文件
    });
  } catch (error) {
    console.error('获取弹幕文件失败:', error);
    throw error;
  }
};

// 数据同步相关接口
/**
 * 数据状态API
 * @returns {Promise} - API响应
 */
export const syncData = () => {
  return instance.post('/data_sync/sync', {});
};

/**
 * 获取最新同步结果API
 * @returns {Promise} - API响应
 */
export const getSyncResult = () => {
  return instance.get('/data_sync/sync/result');
};

/**
 * 检查数据完整性API
 * @param {boolean} force_check - 是否强制执行检查，忽略配置设置
 * @returns {Promise} - API响应
 */
export const checkDataIntegrity = (force_check = false) => {
  return instance.post('/data_sync/check', {
    force_check
  });
};

/**
 * 获取数据完整性校验配置API
 * @returns {Promise} - API响应
 */
export const getIntegrityCheckConfig = () => {
  return instance.get('/data_sync/config');
};

/**
 * 获取数据完整性报告API
 * @returns {Promise} - API响应
 */
export const getIntegrityReport = () => {
  return instance.get('/data_sync/report');
};

/**
 * 更新数据完整性校验配置API
 * @param {boolean} checkOnStartup - 是否在启动时进行数据完整性校验
 * @returns {Promise} - API响应
 */
export const updateIntegrityCheckConfig = (checkOnStartup) => {
  return instance.post('/data_sync/config', {
    check_on_startup: checkOnStartup
  });
};

/**
 * 获取同步删除配置API
 * @returns {Promise} - API响应
 */
export const getSyncConfig = () => {
  return instance.get('/data_sync/sync-config');
};

/**
 * 更新同步删除配置API
 * @param {Object} params - 配置参数
 * @param {boolean} [params.sync_deleted] - 同步已删除记录
 * @param {boolean} [params.sync_delete_to_bilibili] - 同步删除到B站
 * @returns {Promise} - API响应
 */
export const updateSyncConfig = (params) => {
  return instance.post('/data_sync/sync-config', params);
};

/**
 * 获取外观配置API
 * @returns {Promise} - API响应
 */
export const getAppearanceConfig = () => {
  return instance.get('/data_sync/appearance-config');
};

/**
 * 更新外观配置API
 * @param {Object} params - 配置参数
 * @param {string} [params.dark_mode] - 深色模式: system/light/dark
 * @param {string} [params.theme_color] - 主题色 id
 * @returns {Promise} - API响应
 */
export const updateAppearanceConfig = (params) => {
  return instance.post('/data_sync/appearance-config', params);
};

/**
 * 获取指定用户创建的所有收藏夹信息
 * @param {Object} params 请求参数
 * @param {number} [params.up_mid] 目标用户mid，不提供则使用当前登录用户
 * @param {number} [params.type] 目标内容属性，0=全部(默认)，2=视频稿件
 * @param {number} [params.rid] 目标内容id，视频稿件为avid
 * @param {string} [params.sessdata] 用户的SESSDATA，不提供则从配置文件读取
 * @returns {Promise<Object>} 收藏夹列表
 */
export const getCreatedFavoriteFolders = (params = {}) => {
  return instance.get('/favorite/list', { params });
};

/**
 * 获取指定用户收藏的视频收藏夹列表
 * @param {Object} params 请求参数
 * @param {number} [params.up_mid] 目标用户mid，不提供则使用当前登录用户
 * @param {number} [params.pn] 页码，默认为1
 * @param {number} [params.ps] 每页项数，默认为20
 * @param {string} [params.keyword] 搜索关键词
 * @param {string} [params.sessdata] 用户的SESSDATA，不提供则从配置文件读取
 * @returns {Promise<Object>} 收藏夹列表
 */
export const getCollectedFavoriteFolders = (params = {}) => {
  return instance.get('/favorite/collected/list', { params });
};

/**
 * 获取收藏夹内容列表
 * @param {Object} params 请求参数
 * @param {number} params.media_id 目标收藏夹id（完整id）
 * @param {number} [params.pn] 页码，默认为1
 * @param {number} [params.ps] 每页项数，默认为20
 * @param {string} [params.keyword] 搜索关键词
 * @param {string} [params.order] 排序方式，mtime(收藏时间，默认)或view(播放量)
 * @param {number} [params.type] 筛选类型，0=全部(默认)，2=视频
 * @param {number} [params.tid] 分区ID，0=全部(默认)
 * @param {string} [params.platform] 平台标识，默认为web
 * @param {string} [params.sessdata] 用户的SESSDATA，不提供则从配置文件读取
 * @returns {Promise<Object>} 收藏夹内容列表
 */
export const getFavoriteContents = (params = {}) => {
  return instance.get('/favorite/content/list', { params });
};

/**
 * 获取数据库中的收藏夹列表
 * @param {Object} params 请求参数
 * @param {number} [params.mid] 用户UID，不提供则返回所有收藏夹
 * @param {number} [params.page] 页码，默认为1
 * @param {number} [params.size] 每页数量，默认为20
 * @returns {Promise<Object>} 收藏夹列表
 */
export const getLocalFavoriteFolders = (params = {}) => {
  return instance.get('/favorite/local/list', { params });
};

/**
 * 获取本地收藏的合集列表
 * @param {Object} params 请求参数
 * @param {number} [params.page] 页码，默认为1
 * @param {number} [params.size] 每页数量，默认为20
 * @returns {Promise<Object>} 合集列表
 */
export const getLocalCollectedFolders = (params = {}) => {
  return instance.get('/favorite/collected/local/list', { params });
};

/**
 * 获取数据库中的收藏内容列表
 * @param {Object} params 请求参数
 * @param {number} params.media_id 收藏夹ID
 * @param {number} [params.page] 页码，默认为1
 * @param {number} [params.size] 每页数量，默认为20
 * @returns {Promise<Object>} 内容列表
 */
export const getLocalFavoriteContents = (params = {}) => {
  return instance.get('/favorite/content/list', { params });
};

/**
 * 从B站在线获取收藏夹内容
 * @param {Object} params 请求参数
 * @param {number} params.media_id 收藏夹ID
 * @param {number} [params.pn] 页码，默认为1
 * @param {number} [params.ps] 每页数量，默认为20
 * @returns {Promise<Object>} 内容列表
 */
export const getOnlineFavoriteContents = (params = {}) => {
  return instance.get('/favorite/content/online', { params });
};
// #endregion

/**
 * 收藏或取消收藏视频
 * @param {Object} params 请求参数
 * @param {number} params.rid 稿件avid (不含av前缀)
 * @param {string} [params.add_media_ids] 需要加入的收藏夹ID，多个用逗号分隔
 * @param {string} [params.del_media_ids] 需要取消的收藏夹ID，多个用逗号分隔
 * @param {string} [params.sessdata] 用户的SESSDATA，不提供则从配置文件读取
 * @returns {Promise<Object>} 操作结果
 */
export const favoriteResource = (params = {}) => {
  return instance.post('/favorite/resource/deal', params);
};

/**
 * 批量收藏或取消收藏视频
 * @param {Object} params 请求参数
 * @param {string} params.rids 稿件avid列表 (不含av前缀)，多个用逗号分隔
 * @param {string} [params.add_media_ids] 需要加入的收藏夹ID，多个用逗号分隔
 * @param {string} [params.del_media_ids] 需要取消的收藏夹ID，多个用逗号分隔
 * @param {string} [params.sessdata] 用户的SESSDATA，不提供则从配置文件读取
 * @returns {Promise<Object>} 操作结果
 */
export const batchFavoriteResource = (params = {}) => {
  return instance.post('/favorite/resource/batch-deal', params);
};

/**
 * 本地批量收藏或取消收藏视频
 * @param {Object} params 请求参数
 * @param {string} params.rids 稿件avid列表 (不含av前缀)，多个用逗号分隔
 * @param {string} [params.add_media_ids] 需要加入的收藏夹ID，多个用逗号分隔
 * @param {string} [params.del_media_ids] 需要取消的收藏夹ID，多个用逗号分隔
 * @param {string} [params.operation_type] 操作类型，`sync`=同步到远程，`local`=仅本地操作，默认为`sync`
 * @param {string} [params.sessdata] 用户的SESSDATA，不提供则从配置文件读取
 * @returns {Promise<Object>} 操作结果
 */
export const localBatchFavoriteResource = (params = {}) => {
  return instance.post('/favorite/resource/local-batch-deal', params);
};

/**
 * 批量检查视频收藏状态
 * @param {Object} params 请求参数
 * @param {Array<number>|string} params.oids 视频av号列表，可以是数组或逗号分隔的字符串
 * @param {string} [params.sessdata] 用户的SESSDATA，不提供则从配置文件读取
 * @returns {Promise<Object>} 视频收藏状态
 */
export const batchCheckFavoriteStatus = (params = {}) => {
  const requestParams = { ...params };

  // 确保 oids 是数组格式
  if (typeof requestParams.oids === 'string') {
    requestParams.oids = requestParams.oids
      .split(',')
      .map((id) => parseInt(id.trim(), 10))
      .filter((id) => !isNaN(id));
  } else if (!Array.isArray(requestParams.oids)) {
    console.error('批量检查收藏状态参数错误：oids必须是数组或逗号分隔的字符串');
    requestParams.oids = [];
  }

  return instance.post('/favorite/check/batch', requestParams);
};

/**
 * 下载用户收藏夹视频
 * @param {Object} options 下载选项，含 user_id、fid 与 downloadPayload 支持的字段
 * @param {Function} onMessage 文本消息回调
 * @param {Function} [onEvent] 结构化进度回调
 * @returns {Promise<void>}
 */
export const downloadFavorites = async (options, onMessage, onEvent) => {
  const { user_id, fid, signal, ...payload } = options;
  return postSse(
    '/download/download_favorites',
    { user_id, fid, ...downloadPayload(payload) },
    { onMessage, onEvent, signal }
  );
};

/**
 * 批量下载多个视频
 * @param {Object} options 下载选项
 * @param {Array} options.videos 要下载的视频列表，每个视频包含bvid、cid、title、author、cover
 * @param {string} [options.sessdata] 用户的SESSDATA，不提供则从配置文件读取
 * @param {boolean} [options.download_cover] 是否下载封面，默认true
 * @param {boolean} [options.only_audio] 是否仅下载音频，默认false
 * @param {Function} onMessage 消息处理回调函数
 * @returns {Promise<void>}
 */
export const batchDownloadVideos = async (options, onMessage, onEvent) => {
  const { videos, signal, ...payload } = options;
  return postSse(
    '/download/batch_download',
    { videos, ...downloadPayload(payload) },
    { onMessage, onEvent, signal }
  );
};

/**
 * 下载用户全部投稿视频
 * @param {Object} options 下载选项
 * @param {string} options.user_id 用户UID
 * @param {string} [options.sessdata] 用户的SESSDATA，不提供则从配置文件读取
 * @param {boolean} [options.download_cover] 是否下载封面，默认true
 * @param {boolean} [options.only_audio] 是否仅下载音频，默认false
 * @param {Function} onMessage 消息处理回调函数
 * @returns {Promise<void>}
 */
export const downloadUserVideos = async (options, onMessage, onEvent) => {
  const { user_id, signal, ...payload } = options;
  return postSse(
    '/download/download_user_videos',
    { user_id, ...downloadPayload(payload) },
    { onMessage, onEvent, signal }
  );
};

/**
 * 获取B站视频详细信息
 * @param {Object} params 参数对象
 * @param {string} [params.aid] 视频的avid
 * @param {string} [params.bvid] 视频的bvid
 * @returns {Promise<object>} 包含视频详细信息的响应
 */
export const getVideoInfo = (params) => {
  return instance.get(`/download/video_info`, {
    params
  });
};

// 获取用户投稿视频列表
export const getUserVideos = (params) => {
  return instance.get('/download/user_videos', {
    params: {
      mid: params.mid,
      pn: params.pn || 1,
      ps: params.ps || 30,
      tid: params.tid || 0,
      keyword: params.keyword || '',
      order: params.order || 'pubdate',
      sessdata: params.sessdata || ''
    }
  });
};

/**
 * 批量获取视频详情（使用新的超详细接口）
 * @param {object} params - 请求参数
 * @param {number} params.max_videos - 最多处理的视频数量，0表示全部
 * @param {string} params.specific_videos - 要获取的特定视频ID列表，用逗号分隔（可选）
 * @param {boolean} params.use_sessdata - 是否使用SESSDATA获取详情，某些视频需要登录才能查看（可选，默认为true）
 * @returns {Promise<object>} - 包含获取结果的响应
 */
export const fetchVideoDetails = (params, legacySpecificVideos) => {
  let maxVideos = 100;
  let specificVideos = '';
  let useSessdata = true;

  // 兼容旧版调用方式，同时支持对象参数和独立参数
  if (typeof params === 'object') {
    maxVideos = params.max_videos !== undefined ? params.max_videos : 100;
    specificVideos = params.specific_videos || '';
    useSessdata = params.use_sessdata !== undefined ? params.use_sessdata : true;
  } else if (typeof params === 'number') {
    // 旧版调用方式: fetchVideoDetails(maxVideos, specificVideos)
    maxVideos = params;
    specificVideos = legacySpecificVideos || '';
  }

  // 使用新的超详细视频详情接口
  return instance.get('/video_details/batch_fetch_from_history', {
    params: {
      max_videos: maxVideos,
      specific_videos: specificVideos,
      use_sessdata: useSessdata
    }
  });
};

/**
 * 创建视频详情进度的SSE连接（使用新的超详细接口）
 * @param {object|number} params - 请求参数或更新间隔
 * @param {number} params.update_interval - 更新间隔，单位秒
 * @returns {EventSource} - SSE事件源对象
 */
export const createVideoDetailsProgressSSE = (params) => {
  let updateInterval = 0.1;

  // 兼容旧版调用方式，同时支持对象参数和数字参数
  if (typeof params === 'object') {
    updateInterval = params.update_interval !== undefined ? params.update_interval : 0.1;
  } else if (typeof params === 'number') {
    updateInterval = params;
  }

  const baseUrl = instance.defaults.baseURL;

  // 构建基本URL，使用新的超详细接口
  let url = `${baseUrl}/video_details/progress?update_interval=${updateInterval}`;

  return new EventSource(url);
};

/**
 * 获取视频详情统计数据（使用新的超详细接口）
 * @returns {Promise<object>} - 包含视频详情统计的响应
 */
export const getVideoDetailsStats = () => {
  return instance.get('/video_details/stats');
};

/**
 * 停止视频详情获取任务
 * @returns {Promise<object>} - 包含停止结果的响应
 */
export const stopVideoDetailsFetch = () => {
  return instance.post('/video_details/stop');
};

/**
 * 检查视频是否为合集
 * @param {string} url 视频URL
 * @param {string} [sessdata] 可选的SESSDATA用于认证
 * @returns {Promise<object>} 包含合集信息的响应
 */
export const checkCollection = (url, sessdata = null) => {
  const params = { url };
  if (sessdata) {
    params.sessdata = sessdata;
  }
  return instance.get('/collection/check_collection', {
    params
  });
};

/**
 * 下载整个合集
 * @param {Object} params 下载参数
 * @param {string} params.url 合集URL
 * @param {number} params.cid 视频的CID
 * @param {Function} onMessage 消息回调函数
 * @returns {Promise<void>}
 */
export const downloadCollection = async (params = {}, onMessage, onEvent) => {
  const { url, cid, signal, ...rest } = params;
  const payload = downloadPayload({ collection: true, ...rest });
  try {
    await postSse(
      '/collection/download_collection',
      { url, ...payload },
      { onMessage, onEvent, signal }
    );
  } catch (error) {
    console.error('下载合集失败:', error);
    throw error;
  }
};

// =============================
// 动态相关接口（/dynamic）
// =============================

/**
 * 列出已抓取的 UP（来自数据库）
 * GET /dynamic/db/hosts
 * @param {number} [limit=50] - 每页数量（1-200）
 * @param {number} [offset=0] - 偏移量（>=0）
 */
export const getDynamicDbHosts = (limit = 50, offset = 0) => {
  return instance.get('/dynamic/db/hosts', {
    params: { limit, offset }
  });
};

/**
 * 从B站获取用户卡片信息
 * GET /dynamic/user_card/{mid}
 * @param {string|number} mid - 用户 MID
 */
export const getDynamicUserCard = (mid) => {
  return instance.get(`/dynamic/user_card/${mid}`);
};

/**
 * 列出指定 UP 的动态（来自数据库）
 * GET /dynamic/db/space/{host_mid}
 * @param {string|number} hostMid - UP 的 mid
 * @param {number} [limit=20] - 每页数量（1-200）
 * @param {number} [offset=0] - 偏移量（>=0）
 */
export const getDynamicDbSpace = (hostMid, limit = 20, offset = 0) => {
  return instance.get(`/dynamic/db/space/${hostMid}`, {
    params: { limit, offset }
  });
};
/**
 * 自动从上次位置继续抓取（页级延迟 3-5 秒，支持"页级停止"）
 * GET /dynamic/space/auto/{host_mid}
 * @param {string|number} hostMid - UP 的 mid
 * @param {Object} params - 查询参数
 * @param {boolean} [params.need_top=false]
 * @param {boolean} [params.save_to_db=true]
 * @param {boolean} [params.save_media=true]
 * @param {string[]} [params.dynamic_types=[]] - 要获取的动态类型
 */
export const startDynamicAutoFetch = (hostMid, params = {}) => {
  const { need_top = false, save_to_db = true, save_media = true, dynamic_types = [] } = params;
  return instance.get(`/dynamic/space/auto/${hostMid}`, {
    params: { need_top, save_to_db, save_media, dynamic_types: dynamic_types.join(',') }
  });
};

/**
 * 创建动态抓取进度的 SSE 连接
 * GET /dynamic/space/auto/{host_mid}/progress
 * @param {string|number} hostMid - UP 的 mid
 * @returns {EventSource}
 */
export const createDynamicProgressSSE = (hostMid) => {
  const baseUrl = instance.defaults.baseURL;
  const url = `${baseUrl}/dynamic/space/auto/${hostMid}/progress`;
  return new EventSource(url);
};

/**
 * 发送停止信号（当前页抓取完成后停止并记录 offset）
 * POST /dynamic/space/auto/{host_mid}/stop
 * @param {string|number} hostMid - UP 的 mid
 */
export const stopDynamicAutoFetch = (hostMid) => {
  return instance.post(`/dynamic/space/auto/${hostMid}/stop`);
};
// =============================
// 动态删除接口（/dynamic）
// =============================

/**
 * 清理指定 UP 的动态及媒体文件
 * DELETE /dynamic/space/{host_mid}
 * @param {string|number} hostMid - UP 的 mid
 * @returns {Promise<any>}
 */
export const deleteDynamicSpace = (hostMid) => {
  return instance.delete(`/dynamic/space/${hostMid}`);
};

/**
 * 删除单条动态及其媒体文件
 * DELETE /dynamic/item/{id_str}
 * @param {string} idStr - 动态 ID
 * @returns {Promise<any>}
 */
export const deleteDynamicItem = (idStr) => {
  return instance.delete(`/dynamic/item/${idStr}`);
};
// =============================
// 稍后再看接口（/watchlater）
// =============================

/**
 * 获取稍后再看列表
 * GET /watchlater/list
 */
export const getWatchLaterList = () => {
  return instance.get('/watchlater/list');
};

/**
 * 从本地数据库获取稍后再看列表
 * GET /watchlater/local
 */
export const getWatchLaterLocal = (params = {}) => {
  return instance.get('/watchlater/local', { params });
};

/**
 * 删除单个稍后再看视频
 * DELETE /watchlater/{bvid}
 * @param {string} bvid
 * @returns {Promise<any>}
 */
export const removeFromWatchLater = (bvid) => {
  return instance.delete(`/watchlater/${bvid}`);
};

/**
 * 批量删除稍后再看视频
 * POST /watchlater/batch-delete
 * @param {string[]} bvids
 * @returns {Promise<any>}
 */
export const batchRemoveFromWatchLater = (bvids) => {
  return instance.post('/watchlater/batch-delete', { bvids });
};

// =============================
// 稍后再看待看台账（冷库）
// =============================

/**
 * 冷库/台账列表
 * GET /watchlater/backlog
 */
export const getWatchLaterBacklog = (params = {}) => {
  return instance.get('/watchlater/backlog', { params });
};

/**
 * 容量统计（热区条数、冷库条数、水位）
 * GET /watchlater/backlog/stats
 */
export const getWatchLaterBacklogStats = () => {
  return instance.get('/watchlater/backlog/stats');
};

/**
 * 补回官方稍后再看；满额时后端会先腾位，耗时可能较长
 * POST /watchlater/backlog/restore
 */
export const restoreWatchLaterBacklog = (bvids) => {
  return instance.post('/watchlater/backlog/restore', { bvids }, { timeout: 120000 });
};

/**
 * 手动移出官方列表（保留在冷库）
 * POST /watchlater/backlog/evict
 */
export const evictWatchLaterBacklog = (bvids, reason = 'manual_evict') => {
  return instance.post('/watchlater/backlog/evict', { bvids, reason }, { timeout: 120000 });
};

/**
 * 标记已看完并释放热区名额
 * POST /watchlater/backlog/consume
 */
export const consumeWatchLaterBacklog = (bvids) => {
  return instance.post('/watchlater/backlog/consume', { bvids }, { timeout: 120000 });
};

/**
 * 置顶/调整优先级
 * POST /watchlater/backlog/pin
 */
export const pinWatchLaterBacklog = (bvid, pinned, priority = 0) => {
  return instance.post('/watchlater/backlog/pin', { bvid, pinned, priority });
};

/**
 * 标签与备注
 * POST /watchlater/backlog/meta
 */
export const metaWatchLaterBacklog = (bvid, tags, note) => {
  return instance.post('/watchlater/backlog/meta', { bvid, tags, note });
};

/**
 * 粘贴 BV 号/链接导入
 * POST /watchlater/backlog/import
 */
export const importWatchLaterBacklog = (text) => {
  return instance.post('/watchlater/backlog/import', { text }, { timeout: 120000 });
};

/**
 * 库存维护：先拉取远端快照，再按水位腾位；耗时可能较长
 * POST /watchlater/backlog/sync/wait
 */
export const syncWatchLaterBacklog = () => {
  return instance.post('/watchlater/backlog/sync/wait', {}, { timeout: 180000 });
};

/**
 * 仅按本地台账腾位（不拉取远端）
 * POST /watchlater/backlog/maintain
 */
export const maintainWatchLaterBacklog = (dryRun = false) => {
  return instance.post('/watchlater/backlog/maintain', { dry_run: dryRun }, { timeout: 180000 });
};

/**
 * 单条操作记录
 * GET /watchlater/backlog/events
 */
export const getWatchLaterBacklogEvents = (bvid) => {
  return instance.get('/watchlater/backlog/events', { params: { bvid } });
};
// =============================
// 我的点赞接口（/like）
// =============================

/**
 * 获取点赞视频列表
 * GET /like/list
 */
export const getLikeList = () => {
  return instance.get('/like/list');
};

/**
 * 从B站同步点赞数据到本地
 * POST /like/sync
 */
export const syncLikes = () => {
  return instance.post('/like/sync');
};

/**
 * 同步收藏夹数据到本地
 * POST /favorite/sync
 */
export const syncFavorites = () => {
  return instance.post('/favorite/sync');
};

/**
 * 查询异步任务状态
 * GET /task/:id/status
 */
export const getTaskStatus = (taskId) => {
  return instance.get(`/task/${taskId}/status`);
};

/**
 * 从本地数据库获取点赞视频列表
 * GET /like/local
 */
export const getLikeLocal = (params = {}) => {
  return instance.get('/like/local', { params });
};

/**
 * 点赞/取消点赞视频
 * POST /like/toggle
 */
export const toggleLike = (bvid, like = true) => {
  return instance.post('/like/toggle', { bvid, like });
};
// =============================

// =============================
// 周报月报相关接口
// =============================

/**
 * 获取周报数据
 * GET /report/weekly?year=2025&week=28
 */
export const getWeeklyReport = (year, week) => {
  return instance.get('/report/weekly', { params: { year, week } });
};

/**
 * 获取月报数据
 * GET /report/monthly?year=2025&month=7
 */
export const getMonthlyReport = (year, month) => {
  return instance.get('/report/monthly', { params: { year, month } });
};

/**
 * 获取有数据的周列表
 * GET /report/available-weeks?year=2025
 */
export const getAvailableWeeks = (year) => {
  return instance.get('/report/available-weeks', { params: { year } });
};

/**
 * 获取有数据的月列表
 * GET /report/available-months?year=2025
 */
export const getAvailableMonths = (year) => {
  return instance.get('/report/available-months', { params: { year } });
};
// =============================
