<!-- eslint-disable svelte/no-at-html-tags -- 既有 v-html 迁移：内容为受控 SVG 图标/内部转义字段 -->
<script>
  import { trackDeep } from '~/utils/reactivity';
  import { onDestroy, onMount, untrack } from 'svelte';
  import { showDialog, showNotify } from '~/lib/vant-shim.svelte';
  import {
    batchDeleteHistory,
    updateVideoRemark,
    deleteBilibiliHistory,
    toggleLike
  } from '~/utils/api';
  import DownloadDialog from './DownloadDialog.svelte';
  import { openInBrowser } from '~/utils/openUrl.js';
  import { normalizeImageUrl } from '~/utils/imageUrl.js';
  import { saveHistoryRecord } from '~/utils/historyRecordStore.js';
  import { formatDuration, formatTimestamp } from '~/utils/format';
  import { escapeHtml, highlightText } from '~/utils/escapeHtml';
  import { toClass, toStyle } from '~/utils/dom';
  import { goto } from '$app/navigation';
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

  let {
    record,
    searchKeyword = '',
    searchType = 'title',
    isBatchMode = false,
    isSelected = false,
    remarkData = {},
    isDownloaded = false,
    isVideoFavorited = false,
    onToggleSelection = undefined,
    onRefreshData = undefined,
    onRemarkUpdated = undefined
  } = $props();

  let cardRef = $state.raw(null);
  let imgLoaded = $state(false);
  let observer = null;

  let remarkContent = $state('');
  let originalRemark = $state('');
  let remarkTime = $state(null);

  let highlightedTitle = $derived.by(() => {
    if (searchType === 'all' || searchType === 'title') {
      return highlightText(record.title, searchKeyword, 'text-accent font-medium');
    }
    return escapeHtml(record.title);
  });

  let highlightedAuthorName = $derived.by(() => {
    if (searchType === 'all' || searchType === 'author') {
      return highlightText(record.author_name, searchKeyword, 'text-accent font-medium');
    }
    return escapeHtml(record.author_name);
  });

  let isLiked = $state(false);

  const handleLike = async () => {
    try {
      const newLikeState = !isLiked;
      const response = await toggleLike(record.bvid, newLikeState);
      if (response.data.status === 'success') {
        isLiked = newLikeState;
        showNotify({ type: 'success', message: newLikeState ? '已点赞' : '已取消点赞' });
      } else {
        throw new Error(response.data.message || '操作失败');
      }
    } catch (error) {
      showNotify({
        type: 'danger',
        message: error.response?.data?.detail || error.message || '点赞操作失败'
      });
    }
  };

  const handleClick = () => {
    if (isBatchMode) {
      onToggleSelection?.(record);
    } else if (isSmallScreen) {
      navigateToActionPage();
    } else {
      handleContentClick();
    }
  };

  const navigateToActionPage = () => {
    saveHistoryRecord(record);
    void goto(`/record/${record.bvid}/${String(record.view_at)}`);
  };

  const handleContentClick = async () => {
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
        return;
    }
    if (url) await openInBrowser(url);
  };

  const handleAuthorClick = async () => {
    await openInBrowser(`https://space.bilibili.com/${record.author_mid}`);
  };

  const getProgressWidth = (progress, duration) => {
    if (progress === -1) return '100%';
    if (duration === 0) return '0%';
    return `${(progress / duration) * 100}%`;
  };

  const handleDelete = async () => {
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
        try {
          let kid = '';
          const business = record.business || 'archive';
          switch (business) {
            case 'archive':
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
            const biliResponse = await deleteBilibiliHistory(kid, true);
            if (biliResponse.data.status !== 'success')
              throw new Error(biliResponse.data.message || '删除B站历史记录失败');
          }
        } catch (error) {
          console.error('B站历史记录删除失败:', error);
        }
      }
      const response = await batchDeleteHistory([{ bvid: record.bvid, view_at: record.view_at }]);
      if (response.data.status === 'success') {
        showNotify({
          type: 'success',
          message: response.data.message + (syncDeleteToBilibili ? '，并已同步删除B站历史记录' : '')
        });
        onRefreshData?.();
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

  const formatRemarkTime = (timestamp) => {
    if (!timestamp) return '';
    return new Date(timestamp * 1000).toLocaleString('zh-CN', {
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit'
    });
  };

  const initRemark = () => {
    const key = `${record.bvid}_${record.view_at}`;
    const data = remarkData[key];
    if (data) {
      remarkContent = data.remark || '';
      remarkTime = data.remark_time || null;
      originalRemark = remarkContent;
    } else {
      remarkContent = '';
      remarkTime = null;
      originalRemark = '';
    }
  };

  const handleRemarkBlur = async () => {
    if (remarkContent === originalRemark) return;
    try {
      const response = await updateVideoRemark(record.bvid, record.view_at, remarkContent);
      if (response.data.status === 'success') {
        if (remarkContent) showNotify({ type: 'success', message: '备注已保存' });
        originalRemark = remarkContent;
        remarkTime = response.data.data.remark_time;
        onRemarkUpdated?.({
          bvid: record.bvid,
          view_at: record.view_at,
          remark: remarkContent,
          remark_time: response.data.data.remark_time
        });
      }
    } catch (error) {
      showNotify({ type: 'danger', message: `保存备注失败：${error.message}` });
      remarkContent = originalRemark;
    }
  };

  onMount(() => {
    initRemark();
    observer = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          if (entry.isIntersecting) {
            imgLoaded = true;
            observer.disconnect();
            break;
          }
        }
      },
      { rootMargin: '200px' }
    );
    if (cardRef) {
      observer.observe(cardRef);
    }
  });

  onDestroy(() => {
    if (observer) observer.disconnect();
  });
  const watch0Source = () => remarkData;
  let watch0Ready = false;
  $effect(() => {
    const watch0Next = watch0Source();
    trackDeep(watch0Next);
    if (!watch0Ready) {
      watch0Ready = true;
      return;
    }
    untrack(() =>
      (() => {
        initRemark();
      })()
    );
  });

  let showDownloadDialog = $state(false);
  const handleDownload = () => {
    showDownloadDialog = true;
  };
</script>

<div
  class={toClass(
    'group relative mx-auto max-w-2xl cursor-pointer transition-all duration-200 ease-in-out lg:max-w-4xl',
    {
      'glass-card-hover p-3': !isBatchMode || !isSelected,
      'bg-accent/5 ring-2 ring-accent': isBatchMode && isSelected,
      'opacity-50': record.status === 1
    }
  )}
  bind:this={cardRef}
  onclick={(e, ...rest) => {
    handleClick(e, ...rest);
  }}
>
  {#if record.status === 1}
    <div
      class="absolute top-2 left-2 z-20 rounded bg-red-500/80 px-1.5 py-0.5 text-[0.625rem] text-white"
    >
      已删除
    </div>
  {/if}{#if record.business === 'article-list' || record.business === 'article'}
    <div>
      <div class="mb-2">
        <div class="line-clamp-2 text-sm font-medium text-gray-900 dark:text-gray-100">
          {@html highlightedTitle}
        </div>
      </div>
      <div class="relative h-28 w-full overflow-hidden rounded-xl">
        {#if !isBatchMode}
          <div class="absolute top-2 right-2 z-20 hidden items-center gap-1.5 sm:group-hover:flex">
            {#if record.business === 'archive'}
              <div
                class="glass-icon-btn !h-7 !w-7"
                title="下载视频"
                onclick={(e, ...rest) => {
                  e.stopPropagation();
                  e.preventDefault();
                  handleDownload(e, ...rest);
                }}
              >
                <svg
                  class="h-3.5 w-3.5"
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
            {/if}{#if record.business === 'archive'}
              <div
                class={toClass(
                  'glass-icon-btn !h-7 !w-7 hover:!bg-pink-500/20 hover:!text-pink-500',
                  { '!bg-pink-500/20 !text-pink-500': isLiked }
                )}
                title="点赞"
                onclick={(e, ...rest) => {
                  e.stopPropagation();
                  handleLike(e, ...rest);
                }}
              >
                <svg
                  class="h-3.5 w-3.5"
                  fill={isLiked ? 'currentColor' : 'none'}
                  viewBox="0 0 24 24"
                  stroke="currentColor"
                  stroke-width="2"
                >
                  <path
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    d="M14 10h4.764a2 2 0 011.789 2.894l-3.5 7A2 2 0 0115.263 21h-4.017c-.163 0-.326-.02-.485-.06L7 20m7-10V5a2 2 0 00-2-2h-.095c-.5 0-.905.405-.905.905 0 .714-.211 1.412-.608 2.006L7 11v9m7-10h-2M7 20H5a2 2 0 01-2-2v-6a2 2 0 012-2h2.5"
                  ></path>
                </svg>
              </div>
            {/if}
            <div
              class="glass-icon-btn !h-7 !w-7 hover:!bg-red-500/20 hover:!text-red-500"
              title="删除"
              onclick={(e, ...rest) => {
                e.stopPropagation();
                handleDelete(e, ...rest);
              }}
            >
              <svg
                class="h-3.5 w-3.5"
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
          </div>
        {/if}{#if isBatchMode}
          <div
            class="absolute top-2 left-2 z-10"
            onclick={(e) => {
              e.stopPropagation();
              onToggleSelection?.(record);
            }}
          >
            <div
              class={toClass(
                'flex h-5 w-5 items-center justify-center rounded-lg border-2 transition-all',
                isSelected ? 'border-accent bg-accent' : 'border-white/80 bg-black/20'
              )}
            >
              {#if isSelected}
                <svg
                  class="h-3 w-3 text-white"
                  fill="none"
                  viewBox="0 0 24 24"
                  stroke="currentColor"
                  stroke-width="3"
                >
                  <path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7"></path>
                </svg>
              {/if}
            </div>
          </div>
        {/if}{#if isDownloaded && record.business === 'archive'}
          <div class="absolute top-0 left-0 z-10">
            <div
              class="glass-badge rounded-tl-none rounded-br-lg !border-0 !bg-green-500/90 text-[0.625rem] !text-white"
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
              </svg><span>已下载</span>
            </div>
          </div>
        {/if}{#if isVideoFavorited && record.business !== 'live'}
          <div class="absolute top-0 right-0 z-10">
            <div
              class="glass-badge rounded-tl-lg rounded-br-none !border-0 !bg-amber-500/90 text-[0.625rem] !text-white"
            >
              <svg class="h-3 w-3" fill="currentColor" viewBox="0 0 24 24">
                <path d="M5 5a2 2 0 012-2h10a2 2 0 012 2v16l-7-3.5L5 21V5z"></path>
              </svg><span>已收藏</span>
            </div>
          </div>
        {/if}{#if record.tag_name || record.tname}
          <div
            class={toClass(
              'absolute top-1 left-1 rounded bg-accent/80 px-1 py-0.5 text-[0.625rem] text-white',
              isBatchMode ? 'ml-6' : ''
            )}
          >
            {record.tag_name || record.tname}
          </div>
        {/if}{#if imgLoaded}
          <img
            class="h-full w-full object-cover"
            src={normalizeImageUrl(record.cover || record.covers[0])}
            alt=""
          />
        {/if}
      </div>
      <div class="mt-2 flex items-center justify-between text-xs text-gray-500 dark:text-gray-400">
        {#if record.business !== 'cheese' && record.business !== 'pgc'}
          <div
            class="flex items-center gap-2"
            onclick={(e) => {
              e.stopPropagation();
            }}
          >
            <img
              class="h-4 w-4 rounded-full"
              src={normalizeImageUrl(record.author_face)}
              loading="lazy"
              onclick={(e, ...rest) => {
                handleAuthorClick(e, ...rest);
              }}
            /><span
              class="cursor-pointer transition-colors hover:text-accent"
              onclick={(e, ...rest) => {
                handleAuthorClick(e, ...rest);
              }}
            >
              {@html highlightedAuthorName}
            </span>
          </div>
        {/if}
        <div class="flex items-center gap-2">
          {#if record.dt === 1 || record.dt === 3 || record.dt === 5 || record.dt === 7}
            <span class="text-[0.625rem]">📱</span>
          {:else if record.dt === 2 || record.dt === 33}
            <span class="text-[0.625rem]">🖥</span>
          {:else if record.dt === 4 || record.dt === 6}
            <span class="text-[0.625rem]">📟</span>
          {/if}<span>{formatTimestamp(record.view_at)}</span>
        </div>
      </div>
    </div>
  {:else}
    <div class="flex gap-3">
      <div class="relative h-20 w-32 flex-shrink-0 overflow-hidden rounded-xl sm:h-28 sm:w-40">
        {#if isBatchMode}
          <div
            class="absolute top-2 left-2 z-10"
            onclick={(e) => {
              e.stopPropagation();
              onToggleSelection?.(record);
            }}
          >
            <div
              class={toClass(
                'flex h-5 w-5 items-center justify-center rounded-lg border-2 transition-all',
                isSelected ? 'border-accent bg-accent' : 'border-white/80 bg-black/20'
              )}
            >
              {#if isSelected}
                <svg
                  class="h-3 w-3 text-white"
                  fill="none"
                  viewBox="0 0 24 24"
                  stroke="currentColor"
                  stroke-width="3"
                >
                  <path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7"></path>
                </svg>
              {/if}
            </div>
          </div>
        {/if}{#if isDownloaded && record.business === 'archive'}
          <div class="absolute top-0 left-0 z-10">
            <div
              class="glass-badge rounded-tl-none rounded-br-lg !border-0 !bg-green-500/90 text-[0.625rem] !text-white"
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
              </svg><span>已下载</span>
            </div>
          </div>
        {/if}{#if isVideoFavorited && record.business !== 'live'}
          <div class="absolute top-0 right-0 z-10">
            <div
              class="glass-badge rounded-tl-lg rounded-br-none !border-0 !bg-amber-500/90 text-[0.625rem] !text-white"
            >
              <svg class="h-3 w-3" fill="currentColor" viewBox="0 0 24 24">
                <path d="M5 5a2 2 0 012-2h10a2 2 0 012 2v16l-7-3.5L5 21V5z"></path>
              </svg><span>已收藏</span>
            </div>
          </div>
        {/if}{#if record.cover}
          <img
            class="h-full w-full object-cover"
            src={normalizeImageUrl(record.cover)}
            alt=""
            loading="lazy"
          />
        {:else}
          {#each record.covers as cover, index (index)}
            <div class="mb-1">
              <img
                class="h-full w-full object-cover"
                src={normalizeImageUrl(cover)}
                alt=""
                loading="lazy"
              />
            </div>
          {/each}
        {/if}{#if record.tag_name || record.tname}
          <div
            class={toClass(
              'absolute top-1 left-1 rounded bg-accent/80 px-1 py-0.5 text-[0.625rem] text-white',
              isBatchMode ? 'ml-6' : ''
            )}
          >
            {record.tag_name || record.tname}
          </div>
        {/if}{#if record.business !== 'article-list' && record.business !== 'article' && record.business !== 'live'}
          <div>
            <div
              class="absolute right-1 bottom-1 rounded-lg bg-black/60 px-1.5 py-0.5 text-[0.625rem] font-medium text-white backdrop-blur-sm"
            >
              <span>{formatDuration(record.progress)}</span><span class="mx-0.5 opacity-50">
                /
              </span><span>{formatDuration(record.duration)}</span>
            </div>
            <div class="absolute bottom-0 left-0 h-0.5 w-full bg-black/20">
              <div
                style={toStyle({ width: getProgressWidth(record.progress, record.duration) })}
                class="h-full rounded-full bg-accent"
              ></div>
            </div>
          </div>
        {/if}
      </div>
      <div class="relative flex min-w-0 flex-1 flex-col justify-between">
        {#if !isBatchMode}
          <div class="absolute top-0 right-0 z-20 hidden items-center gap-1.5 sm:group-hover:flex">
            {#if record.business === 'archive'}
              <div
                class="glass-icon-btn !h-7 !w-7"
                title="下载"
                onclick={(e, ...rest) => {
                  e.stopPropagation();
                  e.preventDefault();
                  handleDownload(e, ...rest);
                }}
              >
                <svg
                  class="h-3.5 w-3.5"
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
            {/if}{#if record.business === 'archive'}
              <div
                class={toClass(
                  'glass-icon-btn !h-7 !w-7 hover:!bg-pink-500/20 hover:!text-pink-500',
                  { '!bg-pink-500/20 !text-pink-500': isLiked }
                )}
                title="点赞"
                onclick={(e, ...rest) => {
                  e.stopPropagation();
                  handleLike(e, ...rest);
                }}
              >
                <svg
                  class="h-3.5 w-3.5"
                  fill={isLiked ? 'currentColor' : 'none'}
                  viewBox="0 0 24 24"
                  stroke="currentColor"
                  stroke-width="2"
                >
                  <path
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    d="M14 10h4.764a2 2 0 011.789 2.894l-3.5 7A2 2 0 0115.263 21h-4.017c-.163 0-.326-.02-.485-.06L7 20m7-10V5a2 2 0 00-2-2h-.095c-.5 0-.905.405-.905.905 0 .714-.211 1.412-.608 2.006L7 11v9m7-10h-2M7 20H5a2 2 0 01-2-2v-6a2 2 0 012-2h2.5"
                  ></path>
                </svg>
              </div>
            {/if}
            <div
              class="glass-icon-btn !h-7 !w-7 hover:!bg-red-500/20 hover:!text-red-500"
              title="删除"
              onclick={(e, ...rest) => {
                e.stopPropagation();
                handleDelete(e, ...rest);
              }}
            >
              <svg
                class="h-3.5 w-3.5"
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
          </div>
        {/if}
        <div>
          <div class="line-clamp-2 text-sm font-medium text-gray-900 dark:text-gray-100">
            {@html highlightedTitle}
          </div>
        </div>
        <div class="mt-1 flex items-center gap-2">
          <div
            class="relative flex-1"
            onclick={(e) => {
              e.stopPropagation();
            }}
          >
            <div class="flex items-center gap-1">
              <span class="text-[0.625rem] text-accent">备注:</span><input
                class="min-w-0 flex-1 border-b border-transparent bg-transparent px-1.5 py-0.5 text-[0.625rem] text-accent placeholder-accent/40 transition-colors hover:border-gray-200 focus:border-accent focus:ring-0 dark:hover:border-gray-600"
                bind:value={remarkContent}
                type="text"
                placeholder="添加备注..."
                onblur={(e, ...rest) => {
                  handleRemarkBlur(e, ...rest);
                }}
              />{#if remarkTime}
                <span class="text-[0.625rem] text-gray-400">{formatRemarkTime(remarkTime)}</span>
              {/if}
            </div>
          </div>
        </div>
        <div
          class="mt-1 flex items-center justify-between text-xs text-gray-500 dark:text-gray-400"
        >
          {#if record.business === 'pgc'}
            <div class="truncate text-gray-500 dark:text-gray-400">{record.long_title}</div>
          {:else}
            <div
              class="flex min-w-0 items-center gap-2"
              onclick={(e) => {
                e.stopPropagation();
              }}
            >
              <img
                class="h-4 w-4 flex-shrink-0 rounded-full"
                src={normalizeImageUrl(record.author_face)}
                loading="lazy"
                onclick={(e, ...rest) => {
                  handleAuthorClick(e, ...rest);
                }}
              /><span
                class="cursor-pointer truncate transition-colors hover:text-accent"
                onclick={(e, ...rest) => {
                  handleAuthorClick(e, ...rest);
                }}
              >
                {@html highlightedAuthorName}
              </span>
            </div>
          {/if}
          <div class="flex flex-shrink-0 items-center gap-2">
            {#if record.dt === 1 || record.dt === 3 || record.dt === 5 || record.dt === 7}
              <span class="text-[0.625rem]">📱</span>
            {:else if record.dt === 2 || record.dt === 33}
              <span class="text-[0.625rem]">🖥</span>
            {:else if record.dt === 4 || record.dt === 6}
              <span class="text-[0.625rem]">📟</span>
            {/if}<span>{formatTimestamp(record.view_at)}</span>
          </div>
        </div>
      </div>
    </div>
  {/if}<DownloadDialog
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
</div>
