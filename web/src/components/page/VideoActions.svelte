<script>
  import { onMount } from 'svelte';
  import { showDialog, showNotify } from '~/lib/vant-shim.svelte';
  import DownloadDialog from '../DownloadDialog.svelte';
  import FavoriteDialog from '../FavoriteDialog.svelte';
  import {
    batchCheckFavoriteStatus,
    batchDeleteHistory,
    batchGetRemarks,
    checkVideoDownload,
    deleteBilibiliHistory,
    updateVideoRemark
  } from '~/utils/api';
  import { normalizeImageUrl } from '~/utils/imageUrl.js';
  import { openInBrowser } from '~/utils/openUrl.js';
  import { getHistoryRecord } from '~/utils/historyRecordStore';
  import { formatDuration, formatTimestamp, getBusinessType } from '~/utils/format';
  import { page } from '$app/state';
  import { goto } from '$app/navigation';
  let record = $state(null);
  let remarkContent = $state('');
  let originalRemark = $state('');
  let remarkTime = $state(null);
  let isDownloaded = $state(false);
  let favoriteStatus = $state({});
  let showDownloadDialog = $state(false);
  let showFavoriteDialog = $state(false);

  const goBack = () => {
    if (window.history.length > 1) {
      history.back();
    } else {
      void goto('/');
    }
  };

  const getVideoId = (videoRecord) => {
    const id =
      videoRecord?.aid ||
      videoRecord?.avid ||
      (videoRecord?.business === 'archive' ? videoRecord?.oid : null);
    return id ? parseInt(id, 10) : null;
  };

  const loadRecord = () => {
    const { bvid, viewAt } = page.params;
    record = getHistoryRecord(bvid, viewAt);
  };

  const formatRemarkTime = (timestamp) => {
    if (!timestamp) return '';
    return new Date(timestamp * 1000).toLocaleString('zh-CN', {
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit'
    });
  };

  const initRemark = async () => {
    if (!record) return;

    try {
      const response = await batchGetRemarks([{ bvid: record.bvid, view_at: record.view_at }]);
      const data = response.data?.data?.[`${record.bvid}_${record.view_at}`];
      remarkContent = data?.remark || '';
      remarkTime = data?.remark_time || null;
      originalRemark = remarkContent;
    } catch (error) {
      console.error('获取备注失败:', error);
    }
  };

  const handleRemarkBlur = async () => {
    if (!record || remarkContent === originalRemark) return;

    try {
      const response = await updateVideoRemark(record.bvid, record.view_at, remarkContent);
      if (response.data.status === 'success') {
        originalRemark = remarkContent;
        remarkTime = response.data.data.remark_time;
        showNotify({ type: 'success', message: '备注已保存' });
      }
    } catch (error) {
      remarkContent = originalRemark;
      showNotify({ type: 'danger', message: `保存备注失败：${error.message}` });
    }
  };

  const refreshDownloadedState = async () => {
    if (!record?.bvid || record.business !== 'archive') return;

    try {
      const response = await checkVideoDownload(record.bvid);
      isDownloaded = !!response.data?.data?.[record.bvid];
    } catch (error) {
      console.error('检查下载状态失败:', error);
    }
  };

  const refreshFavoriteState = async () => {
    if (!record) return;

    const videoId = getVideoId(record);
    if (!videoId) return;

    try {
      const response = await batchCheckFavoriteStatus({ oids: [videoId] });
      const result = response.data?.data?.results?.[0];
      if (result) {
        favoriteStatus[String(videoId)] = {
          is_favorited: result.is_favorited,
          favorite_folders: result.favorite_folders || []
        };
      }
    } catch (error) {
      console.error('检查收藏状态失败:', error);
    }
  };

  const handleOpenContent = async () => {
    if (!record) return;

    let url = '';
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
        break;
    }

    if (url) {
      await openInBrowser(url);
    }
  };

  const handleAuthorClick = async () => {
    if (!record?.author_mid) return;
    await openInBrowser(`https://space.bilibili.com/${record.author_mid}`);
  };

  const handleFavoriteDone = async () => {
    await refreshFavoriteState();
  };

  const handleDelete = async () => {
    if (!record) return;

    try {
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

      if (syncDeleteToBilibili) {
        let kid = '';
        switch (record.business || 'archive') {
          case 'archive':
          case 'live':
          case 'article':
            kid = `${record.business}_${record.oid}`;
            break;
          case 'pgc':
            kid = `${record.business}_${record.oid || record.ssid}`;
            break;
          case 'article-list':
            kid = `${record.business}_${record.oid || record.rlid}`;
            break;
          default:
            kid = `${record.business}_${record.oid || record.bvid}`;
            break;
        }

        if (kid) {
          try {
            await deleteBilibiliHistory(kid, true);
          } catch (error) {
            console.error('删除B站记录失败:', error);
          }
        }
      }

      const response = await batchDeleteHistory([{ bvid: record.bvid, view_at: record.view_at }]);
      if (response.data.status === 'success') {
        showNotify({ type: 'success', message: '删除成功' });
        goBack();
      }
    } catch (error) {
      if (String(error).includes('cancel')) return;
      showNotify({
        type: 'danger',
        message: error.response?.data?.detail || error.message || '删除失败'
      });
    }
  };

  onMount(async () => {
    loadRecord();
    await initRemark();
    await refreshDownloadedState();
    await refreshFavoriteState();
  });
</script>

<div class="pb-safe mx-auto max-w-4xl md:px-4 md:py-4">
  <div
    class="sticky top-0 z-20 flex items-center justify-between bg-white/90 px-3 py-2.5 backdrop-blur-md md:static md:mb-4 md:bg-transparent md:px-0 md:py-0 md:backdrop-blur-none dark:bg-gray-900/90"
  >
    <div class="flex items-center gap-3">
      <button
        class="flex h-8 w-8 items-center justify-center rounded-full bg-gray-100/80 text-gray-700 transition-colors active:bg-gray-200 md:h-10 md:w-10 dark:bg-gray-800/80 dark:text-gray-200 dark:active:bg-gray-700"
        onclick={(e, ...rest) => {
          goBack(e, ...rest);
        }}
      >
        <svg class="h-4 w-4 md:h-5 md:w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path
            stroke-linecap="round"
            stroke-linejoin="round"
            stroke-width="2.5"
            d="M15 19l-7-7 7-7"
          ></path>
        </svg>
      </button>
      <div class="text-sm font-bold text-gray-900 md:text-xl dark:text-gray-100">视频操作</div>
    </div>
    <div class="hidden text-xs text-gray-500 md:block dark:text-gray-400">移动端详情与操作页</div>
  </div>
  {#if record}
    <div class="flex flex-col md:space-y-4">
      <div
        class="bg-white md:overflow-hidden md:rounded-2xl md:border md:border-gray-200 md:shadow-sm dark:bg-gray-900 md:dark:border-gray-700"
      >
        <div class="relative w-full overflow-hidden bg-black md:aspect-video">
          <div class="h-0 pb-[56.25%] md:h-full md:pb-0">
            <img
              class="absolute top-0 left-0 h-full w-full object-cover"
              src={normalizeImageUrl(record.cover || record.covers?.[0])}
              alt=""
              loading="lazy"
            />
          </div>
          {#if record.business !== 'article-list' && record.business !== 'article' && record.business !== 'live'}
            <div
              class="absolute right-2 bottom-2 rounded bg-black/70 px-1.5 py-0.5 text-[0.625rem] font-medium tracking-wide text-white md:px-2 md:py-1 md:text-xs"
            >
              {formatDuration(record.progress)} / {formatDuration(record.duration)}
            </div>
          {/if}
        </div>
        <div class="p-3 pb-2 md:p-5">
          <div
            class="line-clamp-2 text-[0.9375rem] leading-snug font-bold text-gray-900 md:text-lg md:leading-6 dark:text-gray-100"
          >
            {record.title}
          </div>
          <div
            class="mt-2.5 flex items-center justify-between text-[0.6875rem] text-gray-500 md:text-sm dark:text-gray-400"
          >
            <div class="flex min-w-0 items-center gap-1.5 md:gap-2">
              {#if record.business !== 'cheese' && record.business !== 'pgc'}
                <img
                  class="h-4 w-4 rounded-full md:h-6 md:w-6"
                  src={normalizeImageUrl(record.author_face)}
                  alt=""
                />
              {/if}<span
                class="truncate font-medium text-gray-700 md:font-normal dark:text-gray-300"
              >
                {record.author_name}
              </span><span class="opacity-80">·</span><span class="opacity-80">
                {formatTimestamp(record.view_at)}
              </span>
            </div>
            <div class="flex flex-shrink-0 items-center justify-end gap-1.5">
              <span
                class="rounded bg-pink-50/80 px-1.5 py-0.5 text-[0.5625rem] font-medium text-pink-600 md:rounded-full md:px-2 md:py-1 md:text-xs dark:bg-pink-900/40 dark:text-pink-400"
              >
                {record.business === 'archive' ? record.tag_name : getBusinessType(record.business)}
              </span>{#if isDownloaded && record.business === 'archive'}
                <span
                  class="rounded bg-green-50/80 px-1.5 py-0.5 text-[0.5625rem] font-medium text-green-600 md:rounded-full md:px-2 md:py-1 md:text-xs dark:bg-green-900/40 dark:text-green-400"
                >
                  已下载
                </span>
              {/if}
            </div>
          </div>
        </div>
      </div>
      <div class="bg-white px-3 py-4 md:bg-transparent md:px-0 md:py-0 dark:bg-gray-900">
        <div class="hidden md:grid md:grid-cols-2 md:gap-3">
          <button
            class="action-btn"
            onclick={(e, ...rest) => {
              handleOpenContent(e, ...rest);
            }}
          >
            打开内容
          </button>{#if record.business !== 'cheese' && record.business !== 'pgc'}
            <button
              class="action-btn"
              onclick={(e, ...rest) => {
                handleAuthorClick(e, ...rest);
              }}
            >
              UP主页
            </button>
          {/if}{#if record.business === 'archive'}
            <button
              class="action-btn"
              onclick={(_e) => {
                showDownloadDialog = true;
              }}
            >
              下载视频
            </button>
          {/if}<button
            class="action-btn danger-btn"
            onclick={(e, ...rest) => {
              handleDelete(e, ...rest);
            }}
          >
            删除记录
          </button>
        </div>
        <div
          class="flex items-center justify-between border-t border-gray-100 bg-transparent px-1 py-1 md:hidden dark:border-gray-800"
        >
          <button
            class="flex flex-1 flex-col items-center justify-center gap-1 rounded-lg py-2 transition-colors active:bg-gray-100 dark:active:bg-gray-800"
            onclick={(e, ...rest) => {
              handleOpenContent(e, ...rest);
            }}
          >
            <svg
              class="h-5 w-5 text-gray-600 dark:text-gray-400"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
            >
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="2"
                d="M14.752 11.168l-3.197-2.132A1 1 0 0010 9.87v4.263a1 1 0 001.555.832l3.197-2.132a1 1 0 000-1.664z"
              ></path><path
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="2"
                d="M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
              ></path>
            </svg><span class="text-[0.625rem] font-medium text-gray-500 dark:text-gray-400">
              播放
            </span>
          </button>{#if record.business !== 'cheese' && record.business !== 'pgc'}
            <button
              class="flex flex-1 flex-col items-center justify-center gap-1 rounded-lg py-2 transition-colors active:bg-gray-100 dark:active:bg-gray-800"
              onclick={(e, ...rest) => {
                handleAuthorClick(e, ...rest);
              }}
            >
              <svg
                class="h-5 w-5 text-gray-600 dark:text-gray-400"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
              >
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  stroke-width="2"
                  d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z"
                ></path>
              </svg><span class="text-[0.625rem] font-medium text-gray-500 dark:text-gray-400">
                UP主页
              </span>
            </button>
          {/if}{#if record.business === 'archive'}
            <button
              class="flex flex-1 flex-col items-center justify-center gap-1 rounded-lg py-2 transition-colors active:bg-gray-100 dark:active:bg-gray-800"
              onclick={(_e) => {
                showDownloadDialog = true;
              }}
            >
              <svg
                class="h-5 w-5 text-gray-600 dark:text-gray-400"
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
              </svg><span class="text-[0.625rem] font-medium text-gray-500 dark:text-gray-400">
                下载
              </span>
            </button>
          {/if}<button
            class="flex flex-1 flex-col items-center justify-center gap-1 rounded-lg py-2 transition-colors active:bg-gray-100 dark:active:bg-gray-800"
            onclick={(e, ...rest) => {
              handleDelete(e, ...rest);
            }}
          >
            <svg
              class="h-5 w-5 text-gray-600 dark:text-gray-400"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
            >
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="2"
                d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16"
              ></path>
            </svg><span class="text-[0.625rem] font-medium text-gray-500 dark:text-gray-400">
              删除
            </span>
          </button>
        </div>
      </div>
      <div
        class="bg-gray-50 px-3 py-4 md:rounded-2xl md:border md:border-gray-200 md:bg-white md:p-4 md:shadow-sm dark:bg-gray-900 md:dark:border-gray-700 md:dark:bg-gray-900"
      >
        <div class="mb-3 flex items-center gap-2">
          <svg class="h-4 w-4 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path
              stroke-linecap="round"
              stroke-linejoin="round"
              stroke-width="2"
              d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z"
            ></path>
          </svg><span class="text-xs font-bold text-gray-700 md:text-sm dark:text-gray-200">
            我的备注日志
          </span>
        </div>
        <div
          class="relative rounded-xl bg-white p-3 shadow-sm ring-1 ring-gray-200 ring-inset md:bg-gray-50 dark:bg-gray-800 dark:ring-gray-700"
        >
          <textarea
            class="w-full resize-none border-none bg-transparent p-0 text-[0.8125rem] leading-relaxed text-gray-800 outline-none focus:ring-0 md:text-sm dark:text-gray-100"
            bind:value={remarkContent}
            rows="4"
            placeholder="写点属于你自己的学习记录或吐槽吧..."
            onblur={(e, ...rest) => {
              handleRemarkBlur(e, ...rest);
            }}></textarea>
        </div>
        {#if remarkTime}
          <div class="mt-2 text-right text-[0.625rem] text-gray-400 md:text-xs">
            最后修改于 {formatRemarkTime(remarkTime)}
          </div>
        {/if}
      </div>
    </div>
  {:else}
    <div
      class="rounded-2xl border border-dashed border-gray-300 px-4 py-10 text-center text-sm text-gray-500 dark:border-gray-700 dark:text-gray-400"
    >
      未找到这条记录，请从列表重新进入。
    </div>
  {/if}{#if record}
    <DownloadDialog
      show={showDownloadDialog}
      videoInfo={{
        title: record.title,
        author: record.author_name,
        bvid: record.bvid,
        cover: record.cover || record.covers?.[0],
        cid: record.cid
      }}
      isBatchDownload={false}
      onUpdateShow={(v) => (showDownloadDialog = v)}
    />
  {/if}{#if record}
    <FavoriteDialog
      modelValue={showFavoriteDialog}
      videoInfo={record}
      onUpdateModelValue={(v) => (showFavoriteDialog = v)}
      onFavoriteDone={(e, ...rest) => {
        handleFavoriteDone(e, ...rest);
      }}
    />
  {/if}
</div>

<style>
  .action-btn {
    border: 1px solid rgb(229 231 235);
    border-radius: 1rem;
    background: rgb(255 255 255);
    color: rgb(55 65 81);
    padding: 0.75rem 1rem;
    font-size: 0.875rem;
    font-weight: 500;
    box-shadow: 0 1px 2px 0 rgb(0 0 0 / 0.05);
    transition:
      background-color 0.2s ease,
      color 0.2s ease,
      border-color 0.2s ease;
  }

  .action-btn:active {
    background: rgb(249 250 251);
    border: 1px solid rgb(229 231 235);
  }

  .dark .action-btn {
    border-color: rgb(55 65 81);
    background: rgb(17 24 39);
    color: rgb(229 231 235);
  }

  .dark .action-btn:active {
    background: rgb(31 41 55);
  }

  .danger-btn {
    color: rgb(220 38 38);
    background: rgb(254 242 242);
    border-color: rgb(254 202 202);
  }

  .dark .danger-btn {
    color: rgb(252 165 165);
    background: rgba(127, 29, 29, 0.25);
    border-color: rgba(127, 29, 29, 0.45);
  }
</style>
