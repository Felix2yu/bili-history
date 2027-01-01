<!-- eslint-disable svelte/no-at-html-tags -- 既有 v-html 迁移：内容为受控 SVG 图标/内部转义字段 -->
<script>
  import { trackDeep } from '~/utils/reactivity';
  import { onMount, untrack } from 'svelte';
  import {
    getBiliHistory2024,
    getMainCategories,
    getDailyStatsBatch,
    batchDeleteHistory,
    getLoginStatus,
    updateBiliHistoryRealtime,
    checkVideoDownload,
    batchCheckFavoriteStatus,
    favoriteResource,
    localBatchFavoriteResource,
    batchDeleteBilibiliHistory,
    deleteBilibiliHistory
  } from '~/utils/api';
  import { showNotify, showDialog } from '~/lib/vant-shim.svelte';
  import VideoRecord from './VideoRecord.svelte';
  import LoginDialog from './LoginDialog.svelte';
  import DownloadDialog from './DownloadDialog.svelte';
  import FavoriteDialog from './FavoriteDialog.svelte';
  import { openInBrowser } from '~/utils/openUrl.js';
  import { formatTimestamp, getBusinessType } from '~/utils/format';
  import { highlightText as highlightKeyword } from '~/utils/escapeHtml';
  import VideoGridCard from './VideoGridCard.svelte';
  import { toClass, toStyle } from '~/utils/dom';
  import VantCalendar from '~/lib/VantCalendar.svelte';
  let {
    selectedYear = new Date().getFullYear(),
    currentDate = '',
    page = 1,
    show = false,
    showBottom: _showBottom = false,
    layout = 'list',
    searchKeyword = '',
    date = '',
    category = '',
    categoryType = '',
    business = '',
    isBatchMode = false,
    pageSize = 30,
    onUpdateTotalPages = undefined,
    onUpdateTotal = undefined,
    onUpdateRecordCount = undefined,
    onUpdateDate = undefined,
    onUpdateShow = undefined
  } = $props();

  let isSmallScreen = $state(false);
  $effect(() => {
    const mql = window.matchMedia('(max-width: 639px)');
    isSmallScreen = mql.matches;
    const handler = (event) => {
      isSmallScreen = event.matches;
    };
    mql.addEventListener('change', handler);
    return () => mql.removeEventListener('change', handler);
  });
  let activeLayout = $derived(isSmallScreen ? 'list' : layout);

  // 状态变量
  let records = $state([]);
  let sortOrder = $state(0);
  let size = $state(pageSize);
  let remarkData = $state({}); // 存储备注数据

  // 列表响应本身带 remark / remark_time，直接按 VideoRecord 的键格式建索引。
  const collectRemarks = (list) => {
    const map = {};
    for (const record of list) {
      if (!record?.bvid || !record.remark) continue;
      map[`${record.bvid}_${record.view_at}`] = {
        bvid: record.bvid,
        view_at: record.view_at,
        remark: record.remark,
        remark_time: record.remark_time
      };
    }
    return map;
  };
  let abortController = null; // 用于取消过期请求
  let fetchId = 0; // 请求序列号，防止旧响应覆盖新数据
  let downloadedVideos = $state(new Set()); // 存储已下载视频的 BV 号集合
  let favoriteStatus = $state({}); // 存储视频收藏状态信息

  let dateRange = $state('');

  let tagName = $state('');
  let mainCategory = $state('');

  // 每日统计数据
  let dailyStats = $state({});

  // 批量删除相关
  let selectedRecords = $state(new Set());

  // 在data区域添加
  let selectedRecord = $state(null);
  let showDownloadDialog = $state(false);
  let showFavoriteDialog = $state(false);
  let favoriteVideoInfo = $state(null); // 用于存储收藏相关的视频信息

  // 登录相关
  let isLoggedIn = $state(false);
  let isLoading = $state(false);
  let isLoaded = $state(false);
  let showLoginDialog = $state(false);

  // 选择/取消选择记录
  const toggleRecordSelection = (record) => {
    const key = `${record.bvid}_${record.view_at}`;
    if (selectedRecords.has(key)) {
      selectedRecords.delete(key);
    } else {
      selectedRecords.add(key);
    }
  };

  // 批量删除选中的记录
  const handleBatchDelete = async () => {
    if (selectedRecords.size === 0) {
      showNotify({
        type: 'warning',
        message: '请先选择要删除的记录'
      });
      return;
    }

    try {
      // 检查是否需要同步删除B站历史记录
      const { getSyncConfig } = await import('~/utils/api');
      const syncConfigRes = await getSyncConfig();
      const syncDeleteToBilibili = syncConfigRes.data?.sync_delete_to_bilibili || false;

      // 根据是否同步删除B站历史记录，显示不同的确认信息
      await showDialog({
        title: '确认删除',
        message: syncDeleteToBilibili
          ? `确定要删除选中的 ${selectedRecords.size} 条记录吗？此操作将同时删除B站服务器上的历史记录，不可恢复。`
          : `确定要删除选中的 ${selectedRecords.size} 条记录吗？此操作不可恢复。`,
        showCancelButton: true,
        confirmButtonText: '确认删除',
        cancelButtonText: '取消',
        confirmButtonColor: 'var(--accent)'
      });

      // 从记录中找到对应的完整信息
      const items = Array.from(selectedRecords).map((key) => {
        const [bvid, view_at] = key.split('_');
        return {
          bvid,
          view_at: parseInt(view_at)
        };
      });

      if (syncDeleteToBilibili) {
        // 构建B站历史记录删除请求的items
        const biliItems = items
          .map((item) => {
            // 查找对应的完整记录以获取业务类型
            const record = records.find((r) => r.bvid === item.bvid && r.view_at === item.view_at);
            if (!record) return null;

            // 根据业务类型构建kid
            const business = record.business || 'archive';
            let kid;

            switch (business) {
              case 'archive':
                // 使用oid而不是bvid
                kid = `${business}_${record.oid}`;
                break;
              case 'live':
                kid = `${business}_${record.oid}`;
                break;
              case 'article':
                kid = `${business}_${record.oid}`;
                break;
              case 'pgc':
                kid = `${business}_${record.oid || record.ssid}`;
                break;
              case 'article-list':
                kid = `${business}_${record.oid || record.rlid}`;
                break;
              default:
                kid = `${business}_${record.oid || record.bvid}`;
                break;
            }

            if (!kid) {
              return null;
            }

            return {
              kid,
              sync_to_bilibili: true
            };
          })
          .filter((item) => item !== null);

        if (biliItems.length > 0) {
          try {
            // 调用B站历史记录删除API
            const biliResponse = await batchDeleteBilibiliHistory(biliItems);
            if (
              biliResponse.data.status === 'success' ||
              biliResponse.data.status === 'partial_success'
            ) {
              console.log('B站历史记录删除成功或部分成功:', biliResponse.data);
            } else {
              console.error('B站历史记录删除失败:', biliResponse.data);
              throw new Error(biliResponse.data.message || '删除B站历史记录失败');
            }
          } catch (error) {
            console.error('B站历史记录删除失败:', error);
            // 即使B站删除失败，也继续删除本地记录
          }
        }
      }

      // 删除本地记录
      const response = await batchDeleteHistory(items);
      if (response.data.status === 'success') {
        showNotify({
          type: 'success',
          message: response.data.message + (syncDeleteToBilibili ? '，并已同步删除B站历史记录' : '')
        });
        selectedRecords.clear();
        await fetchHistoryByDateRange();
      } else {
        throw new Error(response.data.message || '删除失败');
      }
    } catch (error) {
      if (error.toString().includes('cancel')) return;

      showNotify({
        type: 'danger',
        message: error.response?.data?.detail || error.message || '删除失败'
      });
    }
  };

  // 监听批量模式变化
  const watch0Source = () => isBatchMode;
  let watch0Prev;
  let watch0Ready = false;
  $effect(() => {
    const watch0Next = watch0Source();
    if (!watch0Ready) {
      watch0Ready = true;
      watch0Prev = watch0Next;
      return;
    }
    if (Object.is(watch0Next, watch0Prev)) return;
    watch0Prev = watch0Next;
    untrack(() =>
      ((newVal) => {
        if (!newVal) {
          selectedRecords.clear();
        }
      })(watch0Next)
    );
  });

  // 辅助函数：格式化日期
  const pad = (n) => String(n).padStart(2, '0');
  const formatDate = (date) => `${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
  const formatDateWithYear = (date) =>
    `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
  const formatDateForAPI = (date) => {
    const year = date.getFullYear();
    const month = String(date.getMonth() + 1).padStart(2, '0');
    const day = String(date.getDate()).padStart(2, '0');
    return `${year}${month}${day}`;
  };

  // 处理日期区间确认
  const onConfirm = (values) => {
    const [start, end] = values;
    onUpdateShow?.(false);

    const startYear = start.getFullYear();
    const endYear = end.getFullYear();

    let dateText;
    if (startYear === selectedYear && endYear === selectedYear) {
      dateText = `${formatDate(start)} - ${formatDate(end)}`;
    } else {
      dateText = `${formatDateWithYear(start)} - ${formatDateWithYear(end)}`;
    }

    onUpdateDate?.(dateText);
    dateRange = `${formatDateForAPI(start)}-${formatDateForAPI(end)}`;
    fetchHistoryByDateRange();
  };

  // 批量检查视频下载状态
  const batchCheckDownloadStatus = async () => {
    try {
      if (records.length === 0) return;

      // 筛选出视频类型的记录
      const videoRecords = records.filter((record) => record.business === 'archive');
      if (videoRecords.length === 0) return;

      // 产物文件名里带 BV 号，已下载判定按 BV 关联
      const bvids = videoRecords.map((record) => record.bvid).filter((bvid) => bvid);
      if (bvids.length === 0) return;

      const response = await checkVideoDownload(bvids);

      if (response.data && response.data.status === 'success') {
        // 清空已有集合
        downloadedVideos.clear();

        // 后端返回 { bvid: true/false } 映射
        const results = response.data.data || {};

        Object.entries(results).forEach(([bvid, downloaded]) => {
          if (downloaded) {
            downloadedVideos.add(bvid.toString());
          }
        });
      }
    } catch (error) {
      console.error('批量检查下载状态失败:', error);
    }
  };

  // 检查视频是否已下载（按 BV 号）
  const isVideoDownloaded = (bvid) => {
    return bvid && downloadedVideos.has(bvid.toString());
  };

  // 获取分区名称，优先使用子分区，其次主分区
  function getCategoryName(record) {
    if (!record) return '';
    if (record.tag_name) return record.tag_name;
    if (record.tname) return record.tname;
    if (record.main_category) return record.main_category;
    return '';
  }

  // 检查视频是否已收藏
  const isVideoFavorited = (oid) => {
    if (!oid) return false;

    // 确保oid是字符串类型，方便比较
    const oidStr = String(oid);

    // 检查是否在收藏状态中
    return Object.keys(favoriteStatus).some((key) => {
      return String(key) === oidStr && favoriteStatus[key].is_favorited;
    });
  };

  // 获取视频被收藏到的收藏夹
  const getVideoFavoriteFolders = (oid) => {
    if (!oid) return [];

    // 确保oid是字符串类型，方便比较
    const oidStr = String(oid);

    // 查找匹配的收藏状态
    for (const key in favoriteStatus) {
      if (String(key) === oidStr) {
        return favoriteStatus[key].favorite_folders || [];
      }
    }

    return [];
  };

  // 批量检查视频收藏状态
  const batchCheckFavorites = async () => {
    try {
      if (records.length === 0) return;

      // 筛选出视频类型的记录
      const videoRecords = records.filter((record) => record.business === 'archive');
      if (videoRecords.length === 0) return;

      // 获取所有视频的avid
      const oids = videoRecords
        .map((record) => {
          // 使用 aid 或 avid 或 (oid 如果 business 是 archive)
          const id =
            record.aid || record.avid || (record.business === 'archive' ? record.oid : null);
          // 确保ID是数字类型
          return id ? parseInt(id, 10) : null;
        })
        .filter((oid) => oid !== null && !isNaN(oid));

      if (oids.length === 0) return;

      const response = await batchCheckFavoriteStatus({ oids }); // 直接传递数组

      if (response.data && response.data.status === 'success') {
        // 清空已有状态
        favoriteStatus = {};

        // 处理返回结果
        const results = response.data.data.results || [];
        results.forEach((item) => {
          favoriteStatus[item.oid] = {
            is_favorited: item.is_favorited,
            favorite_folders: item.favorite_folders || []
          };
        });
      }
    } catch (error) {
      console.error('批量检查收藏状态失败:', error);
    }
  };

  // 数据获取函数
  const fetchHistoryByDateRange = async () => {
    // 取消上一次未完成的请求
    if (abortController) {
      abortController.abort();
    }
    abortController = new AbortController();
    const currentFetchId = ++fetchId;

    try {
      isLoading = true;

      // 按日期模式：使用 currentDate 构造 date_range
      let effectiveDateRange = dateRange || '';
      let effectivePage = page;
      let effectiveSize = size;
      if (currentDate && currentDate.length === 8) {
        effectiveDateRange = `${currentDate}-${currentDate}`;
        effectivePage = 1;
        // 单日视图：取这一天的全部记录。后端单页上限 2000，正常一天远低于此。
        effectiveSize = 2000;
      }

      const response = await getBiliHistory2024(
        effectivePage,
        effectiveSize,
        sortOrder,
        tagName,
        mainCategory,
        effectiveDateRange,
        localStorage.getItem('useLocalImages') === 'true',
        business,
        abortController.signal
      );

      // 如果已有更新的请求在进行中，丢弃本次结果
      if (currentFetchId !== fetchId) return;

      isLoaded = true;
      if (response.data && response.data.data) {
        records = response.data.data.records;
        onUpdateTotalPages?.(Math.ceil(response.data.data.total / size));
        onUpdateTotal?.(response.data.data.total);
        onUpdateRecordCount?.(records.length);

        if (records.length > 0) {
          // 备注直接由列表响应提供（records 已含 remark / remark_time），
          // 过去再发一次 batch-remarks：实测上行 490KB 换回 1.5KB，纯冗余。
          remarkData = collectRemarks(records);
          // 并行获取下载状态、收藏状态
          await Promise.all([batchCheckDownloadStatus(), batchCheckFavorites()]);
        }
      }
    } catch (error) {
      if (error.name === 'AbortError') return;
      console.error('数据获取失败:', error);
      records = [];
      onUpdateTotalPages?.(0);
      onUpdateTotal?.(0);
    } finally {
      isLoading = false;
    }
  };

  // 监听年份、页码和日期变化
  const watch1Source = () => [selectedYear, page, currentDate];
  let watch1Prev;
  let watch1Ready = false;
  $effect(() => {
    const watch1Next = watch1Source();
    if (!watch1Ready) {
      watch1Ready = true;
      watch1Prev = watch1Next;
      return;
    }
    if (Object.is(watch1Next, watch1Prev)) return;
    watch1Prev = watch1Next;
    untrack(() =>
      (() => {
        fetchHistoryByDateRange();
      })()
    );
  });

  // 监听 pageSize 变化
  const watch2Source = () => pageSize;
  let watch2Prev;
  let watch2Ready = false;
  $effect(() => {
    const watch2Next = watch2Source();
    if (!watch2Ready) {
      watch2Ready = true;
      watch2Prev = watch2Next;
      return;
    }
    if (Object.is(watch2Next, watch2Prev)) return;
    watch2Prev = watch2Next;
    untrack(() =>
      ((newSize) => {
        size = newSize;
        // 保存到 localStorage
        localStorage.setItem('pageSize', newSize.toString());
        fetchHistoryByDateRange();
      })(watch2Next)
    );
  });

  // 监听父组件的 date 变化
  const watch3Source = () => date;
  let watch3Prev;
  let watch3Ready = false;
  $effect(() => {
    const watch3Next = watch3Source();
    if (!watch3Ready) {
      watch3Ready = true;
      watch3Prev = watch3Next;
      return;
    }
    if (Object.is(watch3Next, watch3Prev)) return;
    watch3Prev = watch3Next;
    untrack(() =>
      ((newDate) => {
        if (!newDate) {
          dateRange = '';
          fetchHistoryByDateRange();
        } else {
          // 解析日期区间格式 "YYYY/MM/DD 至 YYYY/MM/DD"
          const dates = newDate.split(' 至 ');
          if (dates.length === 2) {
            const startParts = dates[0].split('/');
            const endParts = dates[1].split('/');

            if (startParts.length === 3 && endParts.length === 3) {
              const startDate = `${startParts[0]}${startParts[1].padStart(2, '0')}${startParts[2].padStart(2, '0')}`;
              const endDate = `${endParts[0]}${endParts[1].padStart(2, '0')}${endParts[2].padStart(2, '0')}`;
              dateRange = `${startDate}-${endDate}`;
              fetchHistoryByDateRange();
            }
          }
        }
      })(watch3Next)
    );
  });

  // 监听父组件的 category 变化
  const watch4Source = () => [category, categoryType];
  let watch4Prev;
  let watch4Ready = false;
  $effect(() => {
    const watch4Next = watch4Source();
    if (!watch4Ready) {
      watch4Ready = true;
      watch4Prev = watch4Next;
      return;
    }
    if (Object.is(watch4Next, watch4Prev)) return;
    watch4Prev = watch4Next;
    untrack(() =>
      (([newCategory, newCategoryType]) => {
        if (!newCategory) {
          tagName = '';
          mainCategory = '';
        } else if (newCategoryType === 'sub') {
          // 子分区名称存储在 tag_name 字段中
          tagName = newCategory;
          mainCategory = '';
        } else {
          // 主分区名称存储在 main_category 字段中
          mainCategory = newCategory;
          tagName = '';
        }
        // 这里会触发数据获取
        fetchHistoryByDateRange();
      })(watch4Next)
    );
  });

  // 监听父组件的 business 变化
  const watch5Source = () => business;
  let watch5Prev;
  let watch5Ready = false;
  $effect(() => {
    const watch5Next = watch5Source();
    if (!watch5Ready) {
      watch5Ready = true;
      watch5Prev = watch5Next;
      return;
    }
    if (Object.is(watch5Next, watch5Prev)) return;
    watch5Prev = watch5Next;
    untrack(() =>
      (() => {
        fetchHistoryByDateRange();
      })()
    );
  });

  // 获取每日统计数据
  //
  // 之前是「页面上每个不同日期各发一次请求」：首页一屏 9999 条跨 189 天，就是
  // 189 次整表扫描。现在把所有缺失日期按年份分组，一次批量请求取回。
  let dailyStatsPending = $state(new Set());

  const fetchDailyStatsBatch = async (timestamps) => {
    // 按年份收集缺失日期（MMDD）
    const byYear = new Map();
    for (const timestamp of timestamps) {
      if (!timestamp) continue;
      const date = new Date(timestamp * 1000);
      const year = date.getFullYear();
      const month = String(date.getMonth() + 1).padStart(2, '0');
      const day = String(date.getDate()).padStart(2, '0');
      const dateKey = `${year}-${month}-${day}`;
      if (dailyStats[dateKey] || dailyStatsPending.has(dateKey)) continue;

      const mdd = `${month}${day}`;
      if (!byYear.has(year)) byYear.set(year, []);
      byYear.get(year).push(mdd);
      dailyStatsPending.add(dateKey);
    }
    if (byYear.size === 0) return;

    await Promise.all(
      Array.from(byYear.entries()).map(async ([year, dates]) => {
        // 同一天可能重复出现（多条记录），后端只关心唯一日期
        const uniqueDates = Array.from(new Set(dates));
        try {
          const response = await getDailyStatsBatch(year, uniqueDates);
          const days = response.data?.data?.days || {};
          for (const [mdd, stat] of Object.entries(days)) {
            dailyStats[`${year}-${mdd.slice(0, 2)}-${mdd.slice(2)}`] = stat;
          }
        } catch (error) {
          console.error('批量获取每日统计数据失败:', error);
        } finally {
          for (const mdd of uniqueDates) {
            dailyStatsPending.delete(`${year}-${mdd.slice(0, 2)}-${mdd.slice(2)}`);
          }
        }
      })
    );
  };

  // 监听记录变化，一次性补全缺失日期的统计
  const watch6Source = () => records;
  let watch6Ready = false;
  $effect(() => {
    const watch6Next = watch6Source();
    trackDeep(watch6Next);
    if (!watch6Ready) {
      watch6Ready = true;
      return;
    }
    untrack(() =>
      ((newRecords) => {
        if (newRecords && newRecords.length > 0) {
          fetchDailyStatsBatch(newRecords.map((record) => record.view_at));
        } else {
          dailyStats = {};
        }
      })(watch6Next)
    );
  });

  // 获取指定日期的统计数据
  const getDailyStatsForDate = (timestamp) => {
    const date = new Date(timestamp * 1000);
    const month = String(date.getMonth() + 1).padStart(2, '0');
    const day = String(date.getDate()).padStart(2, '0');
    const dateKey = `${date.getFullYear()}-${month}-${day}`;
    return dailyStats[dateKey]?.total_count || 0;
  };

  // 获取指定日期的总观看时长（秒）
  const getDailyWatchSecondsForDate = (timestamp) => {
    const date = new Date(timestamp * 1000);
    const month = String(date.getMonth() + 1).padStart(2, '0');
    const day = String(date.getDate()).padStart(2, '0');
    const dateKey = `${date.getFullYear()}-${month}-${day}`;
    return dailyStats[dateKey]?.total_watch_seconds || 0;
  };

  // 将秒格式化为中文时长（如 1小时23分45秒）
  const formatHMS = (seconds) => {
    const total = Math.max(0, Math.floor(seconds || 0));
    const h = Math.floor(total / 3600);
    const m = Math.floor((total % 3600) / 60);
    const s = total % 60;
    if (h > 0) {
      return `${h}小时${String(m).padStart(2, '0')}分${String(s).padStart(2, '0')}秒`;
    }
    if (m > 0) {
      return `${m}分${String(s).padStart(2, '0')}秒`;
    }
    return `${s}秒`;
  };

  // 获取指定日期的总时长（格式化）
  const formatDailyWatchTime = (timestamp) => {
    return formatHMS(getDailyWatchSecondsForDate(timestamp));
  };

  // 打开登录对话框
  const openLoginDialog = () => {
    showLoginDialog = true;
  };

  // 处理登录成功
  const handleLoginSuccess = async (userData) => {
    try {
      // 如果登录对话框传递了用户数据，直接使用
      if (userData && userData.isLogin) {
        isLoggedIn = userData.isLogin;

        // 触发全局事件，通知侧边栏更新登录状态，并传递用户信息
        window.dispatchEvent(
          new CustomEvent('login-status-changed', {
            detail: {
              isLoggedIn: true,
              userInfo: userData
            }
          })
        );
      } else {
        // 如果没有传递用户数据，则调用API获取
        const response = await getLoginStatus();
        if (response.data && response.data.code === 0) {
          isLoggedIn = response.data.data.isLogin;

          // 触发全局事件，通知侧边栏更新登录状态，并传递用户信息
          window.dispatchEvent(
            new CustomEvent('login-status-changed', {
              detail: {
                isLoggedIn: true,
                userInfo: response.data.data
              }
            })
          );
        }
      }

      // 刷新历史记录数据
      if (isLoggedIn) {
        fetchHistoryByDateRange();
      }
    } catch (error) {
      console.error('登录成功后获取状态失败:', error);
    }
  };

  // 检查登录状态
  const checkLoginStatus = async () => {
    try {
      const response = await getLoginStatus();
      isLoggedIn = response.data && response.data.code === 0 && response.data.data.isLogin;
    } catch (error) {
      console.error('获取登录状态失败:', error);
      isLoggedIn = false;
    }
  };

  // 刷新数据
  const refreshData = async () => {
    try {
      isLoading = true;
      showNotify({ type: 'success', message: '正在从B站获取历史记录...' });

      const { getSyncConfig } = await import('~/utils/api');
      const syncConfigRes = await getSyncConfig();
      const syncDeleted = syncConfigRes.data?.sync_deleted || false;
      const response = await updateBiliHistoryRealtime(syncDeleted);
      if (response.data.status === 'success') {
        showNotify({ type: 'success', message: response.data.message || '数据获取成功' });
        fetchHistoryByDateRange();
      } else {
        throw new Error(response.data.message || '获取失败');
      }
    } catch (error) {
      console.error('刷新数据失败:', error);
      showNotify({
        type: 'danger',
        message: error.response?.data?.message || error.message || '获取历史记录失败'
      });
    } finally {
      isLoading = false;
    }
  };

  // 暴露方法给父组件（必须在下面的顶层 await 之前同步调用，
  // 否则异步 setup 期间父组件通过模板 ref 访问不到这些方法）
  export { fetchHistoryByDateRange, refreshData, checkLoginStatus };

  // 初始数据初始化组件状态（仅登录状态和分类，记录由fetchHistoryByDateRange加载）
  const initialData = await (async () => {
    try {
      const loginResponse = await getLoginStatus();
      const loggedIn =
        loginResponse.data && loginResponse.data.code === 0 && loginResponse.data.data.isLogin;

      if (!loggedIn) {
        return { isLoggedIn: false, records: [], total: 0, categories: [], loginUserInfo: null };
      }

      const catResponse = await getMainCategories();
      const categories =
        catResponse.data.status === 'success' ? catResponse.data.data.map((cat) => cat.name) : [];

      return {
        isLoggedIn: true,
        records: [],
        total: 0,
        categories,
        loginUserInfo: loginResponse.data.data
      };
    } catch (error) {
      console.error('SSR 初始数据获取失败:', error);
      return { isLoggedIn: false, records: [], total: 0, categories: [], loginUserInfo: null };
    }
  })();

  // 初始数据初始化组件状态
  if (initialData) {
    isLoggedIn = initialData.isLoggedIn;
    onUpdateTotalPages?.(Math.ceil(initialData.total / size));
    onUpdateTotal?.(initialData.total);
    isLoading = false;

    // 客户端挂载后触发登录状态事件
    if (initialData.loginUserInfo) {
      window.dispatchEvent(
        new CustomEvent('login-status-changed', {
          detail: { isLoggedIn: true, userInfo: initialData.loginUserInfo }
        })
      );
    }
  }

  // 客户端挂载后获取数据
  onMount(async () => {
    // 并行获取历史数据和额外数据
    const historyPromise = fetchHistoryByDateRange();

    // 等待历史数据加载完成后获取备注等信息
    await historyPromise;

    if (isLoggedIn && records.length > 0) {
      // 备注已在列表响应里，无需额外请求
      remarkData = collectRemarks(records);
      await Promise.all([batchCheckDownloadStatus(), batchCheckFavorites()]);
    }
  });

  // 格式化分割线日期
  const formatDividerDate = (timestamp) => {
    const date = new Date(timestamp * 1000);
    const currentYear = new Date().getFullYear();
    const year = date.getFullYear();
    const month = date.getMonth() + 1;
    const day = date.getDate();

    if (year === currentYear) {
      return `${month}月${day}日`;
    } else {
      return `${year}年${month}月${day}日`;
    }
  };

  // 判断是否需要显示分割线
  const shouldShowDivider = (index) => {
    if (index === 0) return true;

    const currentDate = new Date(records[index].view_at * 1000);
    const prevDate = new Date(records[index - 1].view_at * 1000);

    return (
      currentDate.getDate() !== prevDate.getDate() ||
      currentDate.getMonth() !== prevDate.getMonth() ||
      currentDate.getFullYear() !== prevDate.getFullYear()
    );
  };

  // 处理视频点击
  const handleVideoClick = async (record) => {
    let url;

    switch (record.business) {
      case 'archive':
        url = `https://www.bilibili.com/video/${record.bvid}`;
        break;
      case 'article':
        url = `https://www.bilibili.com/read/cv${record.oid}`;
        break;
      case 'article-list':
        url = `https://www.bilibili.com/read/readlist/rl${record.oid}`;
        break;
      case 'live':
        url = `https://live.bilibili.com/${record.oid}`;
        break;
      case 'pgc':
        url = record.uri || `https://www.bilibili.com/bangumi/play/ep${record.epid}`;
        break;
      case 'cheese':
        url = record.uri || `https://www.bilibili.com/cheese/play/ep${record.epid}`;
        break;
      default:
        console.warn('未知的业务类型:', record.business);
        return;
    }

    if (url) {
      await openInBrowser(url);
    }
  };

  // 处理UP主点击
  const handleAuthorClick = async (record) => {
    const url = `https://space.bilibili.com/${record.author_mid}`;
    await openInBrowser(url);
  };

  // formatTimestamp 已从 ~/utils/format 导入

  // 高亮显示匹配的文本
  const highlightText = (text) => highlightKeyword(text, searchKeyword, 'text-[#FF6699]');

  // 处理删除记录
  const handleDelete = async (record) => {
    try {
      // 检查是否需要同步删除B站历史记录
      const { getSyncConfig } = await import('~/utils/api');
      const syncConfigRes = await getSyncConfig();
      const syncDeleteToBilibili = syncConfigRes.data?.sync_delete_to_bilibili || false;

      await showDialog({
        title: '确认删除',
        message: syncDeleteToBilibili
          ? '确定要删除这条记录吗？此操作将同时删除B站服务器上的历史记录，不可恢复。'
          : '确定要删除这条记录吗？此操作不可恢复。',
        showCancelButton: true,
        confirmButtonText: '确认删除',
        cancelButtonText: '取消',
        confirmButtonColor: 'var(--accent)'
      });

      // 如果需要同步删除B站历史记录
      if (syncDeleteToBilibili) {
        // 构建B站历史记录删除请求
        const business = record.business || 'archive';
        let kid = '';

        switch (business) {
          case 'archive':
            // 使用oid而不是bvid
            kid = `${business}_${record.oid}`;
            break;
          case 'live':
            kid = `${business}_${record.oid}`;
            break;
          case 'article':
            kid = `${business}_${record.oid}`;
            break;
          case 'pgc':
            kid = `${business}_${record.oid || record.ssid}`;
            break;
          case 'article-list':
            kid = `${business}_${record.oid || record.rlid}`;
            break;
          default:
            kid = `${business}_${record.oid || record.bvid}`;
            break;
        }

        if (kid) {
          try {
            // 调用B站历史记录删除API
            const biliResponse = await deleteBilibiliHistory(kid, true);
            if (biliResponse.data.status === 'success') {
              console.log('B站历史记录删除成功:', biliResponse.data);
            } else {
              console.error('B站历史记录删除失败:', biliResponse.data);
              // 即使B站删除失败，也继续删除本地记录
            }
          } catch (error) {
            console.error('B站历史记录删除失败:', error);
            // 即使B站删除失败，也继续删除本地记录
          }
        }
      }

      const response = await batchDeleteHistory([
        {
          bvid: record.bvid,
          view_at: record.view_at
        }
      ]);
      if (response.data.status === 'success') {
        showNotify({
          type: 'success',
          message: response.data.message + (syncDeleteToBilibili ? '，并已同步删除B站历史记录' : '')
        });
        fetchHistoryByDateRange();
      } else {
        throw new Error(response.data.message || '删除失败');
      }
    } catch (error) {
      if (error.toString().includes('cancel')) return;

      showNotify({
        type: 'danger',
        message: error.response?.data?.detail || error.message || '删除失败'
      });
    }
  };

  // 判断某一天是否被全部选中
  const isDaySelected = (timestamp) => {
    const date = new Date(timestamp * 1000);
    const dayStart = new Date(date.getFullYear(), date.getMonth(), date.getDate()).getTime() / 1000;
    const dayEnd =
      new Date(date.getFullYear(), date.getMonth(), date.getDate() + 1).getTime() / 1000 - 1;

    const dayRecords = records.filter(
      (record) => record.view_at >= dayStart && record.view_at <= dayEnd
    );

    return dayRecords.every((record) => selectedRecords.has(`${record.bvid}_${record.view_at}`));
  };

  // 切换某一天的所有记录的选中状态
  const toggleDaySelection = (timestamp) => {
    const date = new Date(timestamp * 1000);
    const dayStart = new Date(date.getFullYear(), date.getMonth(), date.getDate()).getTime() / 1000;
    const dayEnd =
      new Date(date.getFullYear(), date.getMonth(), date.getDate() + 1).getTime() / 1000 - 1;

    const dayRecords = records.filter(
      (record) => record.view_at >= dayStart && record.view_at <= dayEnd
    );

    const allSelected = isDaySelected(timestamp);

    dayRecords.forEach((record) => {
      const key = `${record.bvid}_${record.view_at}`;
      if (allSelected) {
        selectedRecords.delete(key);
      } else {
        selectedRecords.add(key);
      }
    });
  };

  // 处理备注更新
  const handleRemarkUpdate = (data) => {
    const key = `${data.bvid}_${data.view_at}`;
    remarkData[key] = {
      bvid: data.bvid,
      view_at: data.view_at,
      remark: data.remark,
      remark_time: data.remark_time
    };
  };

  // 处理网格视图下载按钮点击
  const handleDownloadGrid = (record) => {
    console.log('handleDownloadGrid - 处理网格视图下载按钮点击');
    selectedRecord = record;
    // 确保设置为单个视频下载模式，而非批量下载
    isBatchDownload = false;
    showDownloadDialog = true;
  };

  // 批量下载视频列表
  let batchVideos = $state([]);
  let isBatchDownload = $state(false);
  let currentVideoIndex = $state(0);

  // 批量下载处理函数
  const handleBatchDownload = async () => {
    if (selectedRecords.size === 0) {
      showNotify({
        type: 'warning',
        message: '请先选择要下载的记录'
      });
      return;
    }

    try {
      // 从选中的记录中提取视频信息
      const videoRecords = [...selectedRecords]
        .map((key) => {
          const [bvid, timestamp] = key.split('_');
          return records.find((r) => r.bvid === bvid && String(r.view_at) === timestamp);
        })
        .filter((record) => record && record.business === 'archive'); // 过滤掉未找到的记录和非视频记录

      if (videoRecords.length === 0) {
        showNotify({
          type: 'warning',
          message: '选中的记录中没有有效的视频'
        });
        return;
      }

      // 准备批量下载的视频列表
      batchVideos = videoRecords.map((record) => ({
        bvid: record.bvid,
        cid: record.cid,
        title: record.title,
        author: record.author_name,
        cover: record.cover
      }));

      // 设置批量下载模式
      isBatchDownload = true;
      currentVideoIndex = 0;

      // 显示下载对话框
      if (batchVideos.length > 0) {
        // 设置第一个视频作为当前下载视频
        const firstVideo = batchVideos[0];
        selectedRecord = {
          title: firstVideo.title,
          author_name: firstVideo.author,
          bvid: firstVideo.bvid,
          cover: firstVideo.cover,
          cid: firstVideo.cid
        };
        showDownloadDialog = true;
      }
    } catch (error) {
      console.error('批量下载准备失败:', error);
      showNotify({
        type: 'danger',
        message: '批量下载准备失败: ' + (error.message || '未知错误')
      });
    }
  };

  // 处理下载完成
  const handleDownloadComplete = async () => {
    // 下载完成后重新检查下载状态
    await batchCheckDownloadStatus();
  };

  // 调试函数，在控制台显示所有视频的CID和下载状态
  // 处理收藏夹选择对话框
  const handleFavoriteDone = async (result) => {
    console.log('handleFavoriteDone - 处理收藏完成', result);
    if (result && result.success) {
      if (result.isBatch) {
        // 批量收藏完成
        showNotify({
          type: 'success',
          message: `批量收藏完成，已添加${result.videoInfo.selectedCount}个视频到收藏夹`
        });

        // 更新收藏状态
        if (result.videoInfo.batchIds) {
          const videoIds = result.videoInfo.batchIds
            .split(',')
            .map((id) => parseInt(id.trim(), 10))
            .filter((id) => !isNaN(id));

          // 为每个视频ID更新收藏状态
          videoIds.forEach((videoId) => {
            favoriteStatus[videoId] = {
              is_favorited: true,
              favorite_folders: result.folders.map((folderId) => ({
                media_id: folderId,
                title: '收藏夹'
              }))
            };
          });

          // 取消批量模式并清空选择
          selectedRecords.clear();

          // 刷新收藏状态
          await batchCheckFavorites();
        }
      } else {
        // 单个视频收藏完成
        showNotify({ type: 'success', message: '收藏成功' });

        // 更新收藏状态
        let videoId =
          result.videoInfo.aid ||
          result.videoInfo.avid ||
          (result.videoInfo.business === 'archive' ? result.videoInfo.oid : null);

        if (videoId) {
          // 确保ID是整数
          videoId = parseInt(videoId, 10);

          if (!isNaN(videoId)) {
            // 设置为已收藏状态
            favoriteStatus[videoId] = {
              is_favorited: true,
              favorite_folders: result.folders.map((folderId) => ({
                media_id: folderId,
                title: '收藏夹' // 由于API返回的是ID列表，我们不知道具体名称，所以用通用名称
              }))
            };

            // 重新获取精确的收藏夹信息
            await batchCheckFavorites();
          }
        }
      }
    }
  };

  // 批量收藏选中的记录
  const handleBatchFavorite = async () => {
    if (selectedRecords.size === 0) {
      showNotify({
        type: 'warning',
        message: '请先选择要收藏的记录'
      });
      return;
    }

    // 从选中的记录中提取视频ID
    const videoRecords = [...selectedRecords]
      .map((key) => {
        const [bvid, timestamp] = key.split('_');
        return records.find((r) => r.bvid === bvid && String(r.view_at) === timestamp);
      })
      .filter((record) => record); // 过滤掉未找到的记录

    // 提取视频ID
    const oids = videoRecords
      .map((record) => {
        const id = record.aid || record.avid || (record.business === 'archive' ? record.oid : null);
        return id ? parseInt(id, 10) : null;
      })
      .filter((oid) => oid !== null && !isNaN(oid));

    if (oids.length === 0) {
      showNotify({
        type: 'warning',
        message: '选中的记录中没有有效的视频ID'
      });
      return;
    }

    // 打开收藏夹选择对话框
    showFavoriteDialog = true;
    favoriteVideoInfo = {
      isBatch: true,
      batchIds: oids.join(','),
      selectedCount: oids.length
    };
  };

  // 计算选中记录中已收藏的数量
  let hasFavoritedVideos = $derived.by(() => {
    return favoritedCount > 0;
  });

  let favoritedCount = $derived.by(() => {
    if (selectedRecords.size === 0) return 0;

    let count = 0;
    selectedRecords.forEach((key) => {
      const [bvid, timestamp] = key.split('_');
      const record = records.find((r) => r.bvid === bvid && String(r.view_at) === timestamp);
      if (record) {
        const videoId =
          record.aid || record.avid || (record.business === 'archive' ? record.oid : null);
        if (videoId && isVideoFavorited(parseInt(videoId, 10))) {
          count++;
        }
      }
    });

    return count;
  });

  // 计算选中记录中未收藏的数量
  let unfavoritedCount = $derived.by(() => {
    if (selectedRecords.size === 0) return 0;
    return selectedRecords.size - favoritedCount;
  });

  // 检查是否所有选中的记录都已收藏
  let isAllFavorited = $derived.by(() => {
    return selectedRecords.size > 0 && favoritedCount === selectedRecords.size;
  });

  // 复制选中视频的链接到剪贴板
  const handleCopyLinks = async () => {
    if (selectedRecords.size === 0) {
      showNotify({
        type: 'warning',
        message: '请先选择要复制链接的记录'
      });
      return;
    }

    try {
      // 从选中的记录中提取视频信息
      const videoRecords = [...selectedRecords]
        .map((key) => {
          const [bvid, timestamp] = key.split('_');
          return records.find((r) => r.bvid === bvid && String(r.view_at) === timestamp);
        })
        .filter((record) => record); // 过滤掉未找到的记录

      // 生成链接列表
      const links = videoRecords
        .map((record) => {
          let url;
          switch (record.business) {
            case 'archive':
              url = `https://www.bilibili.com/video/${record.bvid}`;
              break;
            case 'article':
              url = `https://www.bilibili.com/read/cv${record.oid}`;
              break;
            case 'article-list':
              url = `https://www.bilibili.com/read/readlist/rl${record.oid}`;
              break;
            case 'live':
              url = `https://live.bilibili.com/${record.oid}`;
              break;
            case 'pgc':
              url = record.uri || `https://www.bilibili.com/bangumi/play/ep${record.epid}`;
              break;
            case 'cheese':
              url = record.uri || `https://www.bilibili.com/cheese/play/ep${record.epid}`;
              break;
            default:
              console.warn('未知的业务类型:', record.business);
              return null;
          }
          return url;
        })
        .filter((url) => url); // 过滤掉无效的URL

      // 复制到剪贴板
      if (links.length > 0) {
        await copyToClipboard(links.join('\n'));
        showNotify({
          type: 'success',
          message: `已复制 ${links.length} 个链接到剪贴板`
        });
      } else {
        showNotify({
          type: 'warning',
          message: '没有找到有效的链接'
        });
      }
    } catch (error) {
      console.error('复制链接失败:', error);
      showNotify({
        type: 'danger',
        message: '复制链接失败: ' + (error.message || '未知错误')
      });
    }
  };

  // 复制到剪贴板函数
  const copyToClipboard = async (text) => {
    try {
      await navigator.clipboard.writeText(text);
      return true;
    } catch (err) {
      console.error('复制失败:', err);
      throw new Error('复制到剪贴板失败，请检查浏览器权限', { cause: err });
    }
  };

  // 批量取消收藏选中的记录
  const handleBatchUnfavorite = async () => {
    if (selectedRecords.size === 0) {
      showNotify({
        type: 'warning',
        message: '请先选择要取消收藏的记录'
      });
      return;
    }

    try {
      // 确认取消收藏
      await showDialog({
        title: '确认取消收藏',
        message: `确定要取消${favoritedCount}个视频的收藏吗？`,
        showCancelButton: true
      });

      // 从选中的记录中提取视频ID
      const videoRecords = [...selectedRecords]
        .map((key) => {
          const [bvid, timestamp] = key.split('_');
          return records.find((r) => r.bvid === bvid && String(r.view_at) === timestamp);
        })
        .filter((record) => record); // 过滤掉未找到的记录

      // 过滤出已收藏的视频
      const favoritedRecords = videoRecords.filter((record) => {
        const videoId =
          record.aid || record.avid || (record.business === 'archive' ? record.oid : null);
        return videoId && isVideoFavorited(parseInt(videoId, 10));
      });

      if (favoritedRecords.length === 0) {
        showNotify({
          type: 'warning',
          message: '选中的记录中不包含已收藏的视频'
        });
        return;
      }

      // 提取视频ID
      const videoIds = favoritedRecords
        .map((record) => {
          const id =
            record.aid || record.avid || (record.business === 'archive' ? record.oid : null);
          return id ? parseInt(id, 10) : null;
        })
        .filter((id) => id !== null && !isNaN(id));

      if (videoIds.length === 0) {
        showNotify({
          type: 'warning',
          message: '无法获取有效的视频ID'
        });
        return;
      }

      // 获取每个视频的收藏夹列表和执行取消收藏操作
      let results;

      // 获取每个视频的收藏夹列表
      const unfavoritePromises = videoIds.map(async (videoId) => {
        const folders = getVideoFavoriteFolders(videoId);
        if (folders.length > 0) {
          // 获取收藏夹ID
          const folderIds = folders.map((folder) => folder.media_id);

          // 发送取消收藏请求
          const response = await favoriteResource({
            rid: videoId,
            del_media_ids: folderIds.join(',')
          });

          // 如果远程操作成功，同步本地数据库（不提示用户）
          if (response.data.status === 'success') {
            try {
              await localBatchFavoriteResource({
                rids: videoId.toString(),
                del_media_ids: folderIds.join(','),
                operation_type: 'local' // 只在本地操作
              });
            } catch (syncError) {
              console.error('本地同步取消收藏失败，但不影响用户体验:', syncError);
            }
          }

          return { videoId, success: response.data.status === 'success' };
        }
        return { videoId, success: false, reason: '没有找到收藏夹' };
      });

      results = await Promise.all(unfavoritePromises);
      const successCount = results.filter((r) => r.success).length;

      if (successCount > 0) {
        showNotify({
          type: 'success',
          message: `成功取消${successCount}个视频的收藏`
        });

        // 更新收藏状态
        results.forEach((result) => {
          if (result.success) {
            favoriteStatus[result.videoId] = {
              is_favorited: false,
              favorite_folders: []
            };
          }
        });

        // 刷新收藏状态
        await batchCheckFavorites();

        // 取消选择
        selectedRecords.clear();
      } else {
        showNotify({
          type: 'danger',
          message: '取消收藏失败'
        });
      }
    } catch (error) {
      if (error.toString().includes('cancel')) return;

      console.error('批量取消收藏失败:', error);
      showNotify({
        type: 'danger',
        message: '批量取消收藏失败: ' + (error.message || '未知错误')
      });
    }
  };
</script>

<div class="transition-all duration-300 ease-in-out">
  {#if isLoading}
    <div class="glass-card mx-3 mt-4 flex flex-col items-center justify-center py-16">
      <div
        class="mb-4 h-12 w-12 animate-spin rounded-full border-3 border-accent border-t-transparent"
      ></div>
      <h3 class="mb-1 text-lg font-medium text-gray-600 dark:text-gray-300">加载中</h3>
      <p class="text-sm text-gray-500 dark:text-gray-400">正在获取历史记录数据...</p>
    </div>
  {:else if !isLoggedIn}
    <div class="glass-card mx-3 mt-4 flex flex-col items-center justify-center py-16">
      <div
        class="mb-4 flex h-16 w-16 items-center justify-center rounded-2xl bg-gray-100 dark:bg-gray-800"
      >
        <svg
          class="h-8 w-8 text-gray-300"
          fill="none"
          viewBox="0 0 24 24"
          stroke="currentColor"
          stroke-width="1.5"
        >
          <path
            stroke-linecap="round"
            stroke-linejoin="round"
            d="M15 7a2 2 0 012 2m4 0a6 6 0 01-7.743 5.743L11 17H9v2H7v2H4a1 1 0 01-1-1v-2.586a1 1 0 01.293-.707l5.964-5.964A6 6 0 1121 9z"
          ></path>
        </svg>
      </div>
      <h3 class="mb-1 text-lg font-medium text-gray-600 dark:text-gray-300">请先登录</h3>
      <p class="mb-5 text-sm text-gray-500 dark:text-gray-400">登录B站账号后才能查看您的历史记录</p>
      <button
        class="btn-press flex items-center gap-2 rounded-xl bg-accent px-5 py-2.5 text-sm font-medium text-white shadow-lg shadow-accent/20 transition-all duration-200 hover:bg-accent/90"
        onclick={(e, ...rest) => {
          openLoginDialog(e, ...rest);
        }}
      >
        <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
          <path
            stroke-linecap="round"
            stroke-linejoin="round"
            d="M11 16l-4-4m0 0l4-4m-4 4h14m-5 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h7a3 3 0 013 3v1"
          ></path>
        </svg><span>点击登录</span>
      </button>
    </div>
  {:else if isLoaded && isLoggedIn && records.length === 0}
    <div class="glass-card mx-3 mt-4 flex flex-col items-center justify-center py-16">
      <div
        class="mb-4 flex h-16 w-16 items-center justify-center rounded-2xl bg-gray-100 dark:bg-gray-800"
      >
        <svg
          class="h-8 w-8 text-gray-300"
          fill="none"
          viewBox="0 0 24 24"
          stroke="currentColor"
          stroke-width="1.5"
        >
          <path
            stroke-linecap="round"
            stroke-linejoin="round"
            d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z"
          ></path>
        </svg>
      </div>
      <h3 class="mb-1 text-lg font-medium text-gray-600 dark:text-gray-300">暂无历史记录</h3>
      <p class="mb-5 text-sm text-gray-500 dark:text-gray-400">点击下方按钮从B站获取您的历史记录</p>
      <button
        class="btn-press flex items-center gap-2 rounded-xl bg-accent px-5 py-2.5 text-sm font-medium text-white shadow-lg shadow-accent/20 transition-all duration-200 hover:bg-accent/90"
        onclick={(e, ...rest) => {
          refreshData(e, ...rest);
        }}
      >
        <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
          <path
            stroke-linecap="round"
            stroke-linejoin="round"
            d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15"
          ></path>
        </svg><span>获取历史记录</span>
      </button>
    </div>
  {:else}
    <div class="overflow-hidden">
      {#if activeLayout === 'grid'}
        <div
          style="grid-template-columns: repeat(auto-fill, minmax(240px, 1fr))"
          class="mx-auto grid gap-4 px-4"
        >
          {#each records as record, index (`grid-${record.id}-${record.view_at}`)}
            {#if shouldShowDivider(index)}
              <div class="relative col-span-full py-2">
                <div class="relative flex items-center justify-between px-1">
                  <div class="flex items-center gap-2">
                    {#if isBatchMode}
                      <div
                        class="flex cursor-pointer items-center justify-center"
                        onclick={(e) => {
                          e.stopPropagation();
                          toggleDaySelection(record.view_at);
                        }}
                      >
                        <div
                          class={toClass(
                            'flex h-5 w-5 items-center justify-center rounded-lg border-2 transition-all',
                            isDaySelected(record.view_at)
                              ? 'border-accent bg-accent'
                              : 'border-gray-300 bg-white dark:border-gray-600 dark:bg-gray-800'
                          )}
                        >
                          {#if isDaySelected(record.view_at)}
                            <svg
                              class="h-3 w-3 text-white"
                              fill="none"
                              viewBox="0 0 24 24"
                              stroke="currentColor"
                              stroke-width="3"
                            >
                              <path
                                stroke-linecap="round"
                                stroke-linejoin="round"
                                d="M5 13l4 4L19 7"
                              ></path>
                            </svg>
                          {/if}
                        </div>
                      </div>
                    {/if}<span class="text-xs font-medium text-gray-600 dark:text-gray-400">
                      {formatDividerDate(record.view_at)}
                    </span>
                  </div>
                  <div>
                    <span class="text-xs font-medium text-accent">
                      {getDailyStatsForDate(record.view_at)}条数据 · 总时长 {formatDailyWatchTime(
                        record.view_at
                      )}
                    </span>
                  </div>
                </div>
              </div>
            {/if}<VideoGridCard
              video={record}
              selectMode={isBatchMode}
              isSelected={selectedRecords.has(`${record.bvid}_${record.view_at}`)}
              showCategory={true}
              showOwner={record.business !== 'cheese' && record.business !== 'pgc'}
              showViews={false}
              showTime={false}
              categoryKey="'tag_name'"
              ownerKey="'author_name'"
              ownerFaceKey="'author_face'"
              coverKey="'cover'"
              progress={record.business !== 'article-list' &&
              record.business !== 'article' &&
              record.business !== 'live'
                ? record.progress
                : null}
              totalDuration={record.business !== 'article-list' &&
              record.business !== 'article' &&
              record.business !== 'live'
                ? record.duration
                : null}
              cardStyle="glass"
              onClick={(_e) => {
                handleVideoClick(record);
              }}
              onToggleSelect={(e, ...rest) => {
                toggleRecordSelection(e, ...rest);
              }}
              onOwnerClick={(e, ...rest) => {
                handleAuthorClick(e, ...rest);
              }}
            >
              {#snippet coverTopLeft({ video: r })}
                <div
                  class={toClass(
                    'absolute top-1 left-1 z-10 flex flex-col gap-1',
                    isBatchMode ? 'ml-6' : ''
                  )}
                >
                  {#if isVideoDownloaded(r.bvid) && r.business === 'archive'}
                    <div
                      class="flex items-center space-x-1 rounded bg-green-500 px-1.5 py-0.5 text-[0.625rem] font-semibold text-white shadow-md"
                    >
                      <svg
                        class="h-2.5 w-2.5"
                        fill="none"
                        viewBox="0 0 24 24"
                        stroke="currentColor"
                      >
                        <path
                          stroke-linecap="round"
                          stroke-linejoin="round"
                          stroke-width="2"
                          d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-4l-4 4m0 0l-4-4m4 4V4"
                        ></path>
                      </svg><span>已下载</span>
                    </div>
                  {/if}{#if getCategoryName(r)}
                    <div class="rounded bg-accent/80 px-1 py-0.5 text-[0.625rem] text-white">
                      {getCategoryName(r)}
                    </div>
                  {/if}
                </div>
              {/snippet}{#snippet coverTopRight({ video: r })}
                {#if isVideoFavorited(parseInt(r.aid || r.avid || (r.business === 'archive' ? r.oid : 0), 10)) && r.business !== 'live'}
                  <div class="absolute top-0 right-0 z-10">
                    <div
                      class="flex items-center space-x-1 rounded-bl-md bg-amber-500 px-1.5 py-0.5 text-[0.625rem] font-semibold text-white shadow-md"
                    >
                      <svg
                        class="h-2.5 w-2.5"
                        fill="currentColor"
                        viewBox="0 0 24 24"
                        stroke="currentColor"
                      >
                        <path
                          stroke-linecap="round"
                          stroke-linejoin="round"
                          stroke-width="2"
                          d="M5 5a2 2 0 012-2h10a2 2 0 012 2v16l-7-3.5L5 21V5z"
                        ></path>
                      </svg><span>已收藏</span>
                    </div>
                  </div>
                {/if}
              {/snippet}{#snippet actions({ video: r })}
                {#if r.business === 'archive'}
                  <div
                    class="glass-icon-btn !h-6 !w-6"
                    onclick={(e) => {
                      e.stopPropagation();
                      e.preventDefault();
                      handleDownloadGrid(r);
                    }}
                  >
                    <svg
                      class="h-3 w-3"
                      fill="none"
                      viewBox="0 0 24 24"
                      stroke="currentColor"
                      stroke-width="2"
                    >
                      <path
                        stroke-linecap="round"
                        stroke-linejoin="round"
                        d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-4l-4 4m0 0l-4-4m4 4V4"
                      ></path>
                    </svg>
                  </div>
                {/if}
                <div
                  class="glass-icon-btn !h-6 !w-6 hover:!bg-red-500/20 hover:!text-red-500"
                  onclick={(e) => {
                    e.stopPropagation();
                    handleDelete(r);
                  }}
                >
                  <svg
                    class="h-3 w-3"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                    stroke-width="2"
                  >
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16"
                    ></path>
                  </svg>
                </div>
              {/snippet}{#snippet title({ video: r })}
                <span>{@html highlightText(r.title)}</span>
              {/snippet}{#snippet metaTop({ video: r })}
                {#if r.business !== 'archive'}
                  <div class="flex items-center truncate text-xs text-gray-500 dark:text-gray-400">
                    <span
                      class="inline-flex items-center rounded-md bg-[#f1f2f3] px-2 py-0.5 text-[0.625rem] text-[#71767d] dark:bg-gray-700 dark:text-gray-300"
                    >
                      {getBusinessType(r.business)}
                    </span>
                  </div>
                {/if}
              {/snippet}{#snippet metaBottomRight({ video: r })}
                <div class="flex items-center space-x-1">
                  {#if r.dt === 1 || r.dt === 3 || r.dt === 5 || r.dt === 7}
                    <img class="h-3 w-3" src="/Mobile.svg" alt="Mobile" />
                  {:else if r.dt === 2 || r.dt === 33}
                    <img class="h-3 w-3" src="/PC.svg" alt="PC" />
                  {:else if r.dt === 4 || r.dt === 6}
                    <img class="h-3 w-3" src="/Pad.svg" alt="Pad" />
                  {/if}<span class="text-[0.625rem]">{formatTimestamp(r.view_at)}</span>
                </div>
              {/snippet}
            </VideoGridCard>
          {/each}
        </div>
      {:else}
        <div class="transform-gpu transition-all duration-300 ease-in-out">
          {#each records as record, index (`list-${record.id}-${record.view_at}`)}
            {#if shouldShowDivider(index)}
              <div class="relative mx-auto max-w-4xl py-2">
                <div class="px-3">
                  <div class="relative flex items-center justify-between">
                    <div class="flex items-center gap-2">
                      {#if isBatchMode}
                        <div
                          class="flex cursor-pointer items-center justify-center"
                          onclick={(e) => {
                            e.stopPropagation();
                            toggleDaySelection(record.view_at);
                          }}
                        >
                          <div
                            class={toClass(
                              'flex h-5 w-5 items-center justify-center rounded-lg border-2 transition-all',
                              isDaySelected(record.view_at)
                                ? 'border-accent bg-accent'
                                : 'border-gray-300 bg-white dark:border-gray-600 dark:bg-gray-800'
                            )}
                          >
                            {#if isDaySelected(record.view_at)}
                              <svg
                                class="h-3 w-3 text-white"
                                fill="none"
                                viewBox="0 0 24 24"
                                stroke="currentColor"
                                stroke-width="3"
                              >
                                <path
                                  stroke-linecap="round"
                                  stroke-linejoin="round"
                                  d="M5 13l4 4L19 7"
                                ></path>
                              </svg>
                            {/if}
                          </div>
                        </div>
                      {/if}<span class="text-xs font-medium text-gray-600 dark:text-gray-400">
                        {formatDividerDate(record.view_at)}
                      </span>
                    </div>
                    <div>
                      <span class="text-xs font-medium text-accent">
                        {getDailyStatsForDate(record.view_at)}条数据 · 总时长 {formatDailyWatchTime(
                          record.view_at
                        )}
                      </span>
                    </div>
                  </div>
                </div>
              </div>
            {/if}<VideoRecord
              {record}
              {isBatchMode}
              isSelected={selectedRecords.has(`${record.bvid}_${record.view_at}`)}
              {remarkData}
              isDownloaded={isVideoDownloaded(record.bvid)}
              isVideoFavorited={isVideoFavorited(
                parseInt(
                  record.aid || record.avid || (record.business === 'archive' ? record.oid : 0),
                  10
                )
              )}
              onToggleSelection={(e, ...rest) => {
                toggleRecordSelection(e, ...rest);
              }}
              onRefreshData={(e, ...rest) => {
                fetchHistoryByDateRange(e, ...rest);
              }}
              onRemarkUpdated={(e, ...rest) => {
                handleRemarkUpdate(e, ...rest);
              }}
            />
          {/each}
        </div>
      {/if}
    </div>
  {/if}<VantCalendar
    style={toStyle({ height: '65%' })}
    showConfirm={false}
    title="选择日期区间"
    switchMode="year-month"
    {show}
    type="range"
    onConfirm={(e, ...rest) => {
      onConfirm(e, ...rest);
    }}
    onUpdateShow={(val) => onUpdateShow?.(val)}
  />{#if isBatchMode && selectedRecords.size > 0}
    <div
      class="fixed bottom-20 left-1/2 z-50 w-[92vw] max-w-[1200px] -translate-x-1/2 transform md:bottom-4"
    >
      <div class="glass-card px-4 py-3">
        <div class="flex flex-wrap justify-center gap-2">
          <button
            class="btn-press flex items-center gap-1.5 rounded-xl bg-red-500 px-3 py-2 text-sm font-medium text-white shadow-sm transition-all hover:bg-red-600"
            onclick={(e, ...rest) => {
              handleBatchDelete(e, ...rest);
            }}
          >
            <svg
              class="h-4 w-4"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
              stroke-width="2"
            >
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16"
              ></path>
            </svg><span>删除({selectedRecords.size})</span>
          </button><button
            class="btn-press flex items-center gap-1.5 rounded-xl bg-green-500 px-3 py-2 text-sm font-medium text-white shadow-sm transition-all hover:bg-green-600"
            onclick={(e, ...rest) => {
              handleBatchDownload(e, ...rest);
            }}
          >
            <svg
              class="h-4 w-4"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
              stroke-width="2"
            >
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-4l-4 4m0 0l-4-4m4 4V4"
              ></path>
            </svg><span>下载({selectedRecords.size})</span>
          </button>{#if !isAllFavorited && unfavoritedCount > 0}
            <button
              class="btn-press flex items-center gap-1.5 rounded-xl bg-accent px-3 py-2 text-sm font-medium text-white shadow-sm transition-all hover:bg-accent/90"
              onclick={(e, ...rest) => {
                handleBatchFavorite(e, ...rest);
              }}
            >
              <svg
                class="h-4 w-4"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
                stroke-width="2"
              >
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  d="M5 5a2 2 0 012-2h10a2 2 0 012 2v16l-7-3.5L5 21V5z"
                ></path>
              </svg><span>收藏({unfavoritedCount})</span>
            </button>
          {/if}{#if hasFavoritedVideos}
            <button
              class="btn-press flex items-center gap-1.5 rounded-xl bg-orange-500 px-3 py-2 text-sm font-medium text-white shadow-sm transition-all hover:bg-orange-600"
              onclick={(e, ...rest) => {
                handleBatchUnfavorite(e, ...rest);
              }}
            >
              <svg
                class="h-4 w-4"
                fill="currentColor"
                viewBox="0 0 24 24"
                stroke="currentColor"
                stroke-width="2"
              >
                <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12"
                ></path>
              </svg><span>取消收藏({favoritedCount})</span>
            </button>
          {/if}<button
            class="btn-press flex items-center gap-1.5 rounded-xl bg-blue-500 px-3 py-2 text-sm font-medium text-white shadow-sm transition-all hover:bg-blue-600"
            onclick={(e, ...rest) => {
              handleCopyLinks(e, ...rest);
            }}
          >
            <svg
              class="h-4 w-4"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
              stroke-width="2"
            >
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                d="M8 5H6a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2v-1M8 5a2 2 0 002 2h2a2 2 0 002-2M8 5a2 2 0 012-2h2a2 2 0 012 2m0 0h2a2 2 0 012 2v3m2 4H10m0 0l3-3m-3 3l3 3"
              ></path>
            </svg><span>复制链接({selectedRecords.size})</span>
          </button>
        </div>
      </div>
    </div>
  {/if}
</div>
<DownloadDialog
  show={showDownloadDialog}
  {currentVideoIndex}
  videoInfo={{
    title: selectedRecord?.title || '',
    author: selectedRecord?.author_name || '',
    bvid: selectedRecord?.bvid || '',
    cover: selectedRecord?.cover || selectedRecord?.covers?.[0] || '',
    cid: selectedRecord?.cid || ''
  }}
  {isBatchDownload}
  {batchVideos}
  onUpdateShow={(v) => (showDownloadDialog = v)}
  onUpdateCurrentVideoIndex={(v) => (currentVideoIndex = v)}
  onDownloadComplete={(e, ...rest) => {
    handleDownloadComplete(e, ...rest);
  }}
/><FavoriteDialog
  modelValue={showFavoriteDialog}
  videoInfo={favoriteVideoInfo}
  onUpdateModelValue={(v) => (showFavoriteDialog = v)}
  onFavoriteDone={(e, ...rest) => {
    handleFavoriteDone(e, ...rest);
  }}
/><LoginDialog
  show={showLoginDialog}
  onUpdateShow={(v) => (showLoginDialog = v)}
  onLoginSuccess={(e, ...rest) => {
    handleLoginSuccess(e, ...rest);
  }}
/>

<style>
  @keyframes bounce-x {
    0%,
    100% {
      transform: translateX(0);
    }
    50% {
      transform: translateX(25%);
    }
  }

  .animate-bounce-x {
    animation: bounce-x 1s infinite;
  }
</style>
