<script>
  import { onDestroy, onMount, tick, untrack } from 'svelte';
  import { showNotify } from '~/lib/vant-shim.svelte';
  import {
    getWatchLaterList,
    getWatchLaterLocal,
    removeFromWatchLater,
    batchRemoveFromWatchLater,
    batchCheckFavoriteStatus,
    getWatchLaterBacklogStats
  } from '~/utils/api';
  import VideoGridCard from '../VideoGridCard.svelte';
  import VideoFilterBar from '../VideoFilterBar.svelte';
  import DownloadDialog from '../DownloadDialog.svelte';
  import FavoriteDialog from '../FavoriteDialog.svelte';
  import WatchLaterBacklog from './WatchLaterBacklog.svelte';
  import { toClass } from '~/utils/dom';
  import { page } from '$app/state';
  let imageObserver = null;

  function initImageObserver() {
    if (imageObserver) return;
    imageObserver = new IntersectionObserver(
      (entries) => {
        entries.forEach((entry) => {
          if (entry.isIntersecting) {
            const img = entry.target;
            const src = img.dataset.src;
            if (src) {
              img.src = src;
              img.removeAttribute('data-src');
            }
            imageObserver.unobserve(img);
          }
        });
      },
      { rootMargin: '200px' }
    );
  }

  function observeImages() {
    void tick().then(() => {
      if (!imageObserver) initImageObserver();
      document.querySelectorAll('img[data-src]').forEach((img) => {
        imageObserver.observe(img);
      });
    });
  }

  let loading = $state(false);
  let syncing = $state(false);
  let deleting = $state(false);
  let error = $state('');
  let videos = $state([]);
  let viewMode = $state(page.url.searchParams.get('view') === 'backlog' ? 'backlog' : 'hot');
  let backlogStats = $state({ hot_count: 0, capacity: 1000, counts: {}, total: 0 });
  const tabs = [
    { value: 'hot', label: '官方列表' },
    { value: 'backlog', label: '待看台账' }
  ];

  let sortKey = $state('add_at');
  let sortOrder = $state('desc');
  let selectedOwner = $state('');
  let selectedCategory = $state('');

  let selectMode = $state(false);
  let selectedBvids = $state(new Set());
  let confirmDialog = $state({ show: false, title: '', message: '', action: null });
  let toast = $state({ show: false, message: '', type: 'success', timer: null });

  let showDownloadDialog = $state(false);
  let showFavoriteDialog = $state(false);
  let currentVideo = $state({});
  let _favoriteStatus = $state({});

  const sortOptions = [
    { key: 'add_at', label: '加入时间' },
    { key: 'duration', label: '时长' },
    { key: 'owner_name', label: '发布者' }
  ];

  let allOwners = $derived.by(() => {
    const map = {};
    for (const v of videos) {
      const name = v.owner_name || '未知';
      map[name] = (map[name] || 0) + 1;
    }
    return Object.entries(map)
      .map(([name, count]) => ({ name, count }))
      .sort((a, b) => b.count - a.count);
  });

  let allCategories = $derived.by(() => {
    const map = {};
    for (const v of videos) {
      const name = v.tname || '未知分区';
      map[name] = (map[name] || 0) + 1;
    }
    return Object.entries(map)
      .map(([tname, count]) => ({ tname, count }))
      .sort((a, b) => b.count - a.count);
  });

  let filteredVideos = $derived.by(() => {
    let list = [...videos];
    if (selectedOwner) {
      list = list.filter((v) => v.owner_name === selectedOwner);
    }
    if (selectedCategory) {
      list = list.filter((v) => (v.tname || '未知分区') === selectedCategory);
    }
    list.sort((a, b) => {
      let va = a[sortKey];
      let vb = b[sortKey];
      if (sortKey === 'owner_name') {
        va = (va || '').toLowerCase();
        vb = (vb || '').toLowerCase();
        return sortOrder === 'asc' ? va.localeCompare(vb) : vb.localeCompare(va);
      }
      va = va || 0;
      vb = vb || 0;
      return sortOrder === 'asc' ? va - vb : vb - va;
    });
    return list;
  });

  let filteredBvids = $derived(filteredVideos.map((v) => v.bvid));
  let allFilteredSelected = $derived(
    filteredBvids.length > 0 && filteredBvids.every((b) => selectedBvids.has(b))
  );
  let someFilteredSelected = $derived(
    !allFilteredSelected && filteredBvids.some((b) => selectedBvids.has(b))
  );

  function isSelected(bvid) {
    return selectedBvids.has(bvid);
  }

  function toggleSelect(bvid) {
    const next = new Set(selectedBvids);
    if (next.has(bvid)) {
      next.delete(bvid);
    } else {
      next.add(bvid);
    }
    selectedBvids = next;
  }

  function toggleSelectAllFiltered() {
    const next = new Set(selectedBvids);
    if (allFilteredSelected) {
      filteredBvids.forEach((b) => next.delete(b));
    } else {
      filteredBvids.forEach((b) => next.add(b));
    }
    selectedBvids = next;
  }

  function enterSelectMode() {
    selectMode = true;
    selectedBvids = new Set();
  }

  function exitSelectMode() {
    selectMode = false;
    selectedBvids = new Set();
  }

  function showToast(message, type = 'success') {
    if (toast.timer) clearTimeout(toast.timer);
    toast = {
      show: true,
      message,
      type,
      timer: setTimeout(() => {
        toast.show = false;
      }, 3000)
    };
  }

  function confirmDeleteOne(video) {
    confirmDialog = {
      show: true,
      title: '从稍后再看移除',
      message: `确定要从稍后再看移除「${video.title}」吗？该操作会同时从 B 站稍后再看列表删除。`,
      action: async () => {
        deleting = true;
        try {
          const response = await removeFromWatchLater(video.bvid);
          if (response.data.status === 'success') {
            videos = videos.filter((v) => v.bvid !== video.bvid);
            showToast('已移除');
          } else {
            showToast(response.data.message || '删除失败', 'error');
          }
        } catch (e) {
          showToast('请求失败: ' + (e.message || '未知错误'), 'error');
        } finally {
          deleting = false;
        }
      }
    };
  }

  function batchDeleteSelected() {
    const count = selectedBvids.size;
    if (count === 0) return;
    confirmDialog = {
      show: true,
      title: `批量删除 ${count} 个视频`,
      message: `确定要从稍后再看移除选中的 ${count} 个视频吗？该操作会同时从 B 站稍后再看列表删除，且不可撤销。`,
      action: async () => {
        deleting = true;
        try {
          const bvids = Array.from(selectedBvids);
          const response = await batchRemoveFromWatchLater(bvids);
          if (response.data.status === 'success') {
            const data = response.data.data || {};
            const failedBvids = new Set(
              (data.results || []).filter((r) => !r.success).map((r) => r.bvid)
            );
            videos = videos.filter((v) => !selectedBvids.has(v.bvid) || failedBvids.has(v.bvid));
            selectedBvids = failedBvids;
            const success = data.success || 0;
            const failed = data.failed || 0;
            if (failed === 0) {
              showToast(`成功删除 ${success} 个视频`);
              exitSelectMode();
            } else {
              showToast(`成功 ${success} 个，失败 ${failed} 个`, 'error');
            }
          } else {
            showToast(response.data.message || '批量删除失败', 'error');
          }
        } catch (e) {
          showToast('请求失败: ' + (e.message || '未知错误'), 'error');
        } finally {
          deleting = false;
        }
      }
    };
  }

  function cancelConfirm() {
    if (deleting) return;
    confirmDialog = { show: false, title: '', message: '', action: null };
  }

  async function executeConfirmedDelete() {
    const action = confirmDialog.action;
    if (!action) return;
    try {
      await action();
    } finally {
      if (!deleting) {
        confirmDialog = { show: false, title: '', message: '', action: null };
      }
    }
  }

  const initialData = await (async () => {
    try {
      const response = await getWatchLaterList();
      if (response.data.status === 'success') {
        return { videos: response.data.data.list || [] };
      }
      return { videos: [] };
    } catch (error) {
      console.error('获取稍后再看失败:', error);
      return { videos: [] };
    }
  })();

  if (initialData?.videos?.length > 0) {
    videos = initialData.videos;
  }

  onMount(async () => {
    initImageObserver();
    fetchBacklogStats();
    if (videos.length === 0) {
      await fetchLocal();
    }
    observeImages();
    syncFromBilibili();
  });

  const watch0Source = () => videos;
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
      (() => {
        observeImages();
      })()
    );
  });

  onDestroy(() => {
    if (imageObserver) {
      imageObserver.disconnect();
      imageObserver = null;
    }
  });

  async function fetchWatchLater() {
    loading = true;
    error = '';
    videos = [];
    try {
      const response = await getWatchLaterList();
      if (response.data.status === 'success') {
        videos = response.data.data.list || [];
      } else {
        error = response.data.message || '获取稍后再看列表失败';
      }
    } catch (e) {
      error = '请求失败: ' + (e.message || '未知错误');
    } finally {
      loading = false;
    }
  }

  async function fetchLocal() {
    loading = true;
    try {
      const response = await getWatchLaterLocal({ size: 500 });
      if (response.data.status === 'success') {
        const list = response.data.data.list || [];
        if (list.length > 0) {
          videos = list;
        }
      }
    } catch (e) {
      console.warn('读取本地数据库失败:', e);
    } finally {
      loading = false;
    }
    checkFavoriteStatus();
  }

  async function syncFromBilibili() {
    syncing = true;
    try {
      const response = await getWatchLaterList();
      if (response.data.status === 'success') {
        videos = response.data.data.list || [];
      }
    } catch (e) {
      console.warn('后台同步失败:', e);
    } finally {
      syncing = false;
    }
    checkFavoriteStatus();
  }

  async function fetchBacklogStats() {
    try {
      const response = await getWatchLaterBacklogStats();
      if (response.data.status === 'success') {
        backlogStats = response.data.data;
      }
    } catch (e) {
      console.warn('读取待看台账统计失败:', e);
    }
  }

  async function onBacklogChanged() {
    await fetchBacklogStats();
    await syncFromBilibili();
  }

  function switchView(mode) {
    viewMode = mode;
    if (mode === 'hot') {
      syncFromBilibili();
    }
    fetchBacklogStats();
  }

  async function checkFavoriteStatus() {
    try {
      const aids = videos.filter((v) => v.aid).map((v) => parseInt(v.aid, 10));
      if (aids.length === 0) return;
      const response = await batchCheckFavoriteStatus({ aids });
      if (response.data.status === 'success') {
        const list = response.data.data || [];
        const statusMap = {};
        for (const item of list) {
          statusMap[String(item.aid)] = item;
        }
        _favoriteStatus = statusMap;
      }
    } catch (e) {
      console.warn('检查收藏状态失败:', e);
    }
  }

  function handleFavoriteDone() {
    checkFavoriteStatus();
  }

  function handleDownload(video) {
    currentVideo = {
      title: video.title,
      author: video.owner_name,
      bvid: video.bvid,
      cover: video.pic,
      cid: video.cid || 0
    };
    showDownloadDialog = true;
  }

  function handleDownloadComplete() {
    showNotify({ type: 'success', message: '下载完成' });
  }

  function openVideo(video) {
    if (video.link) {
      window.open(video.link, '_blank');
    }
  }

  function setIndeterminate(node, value) {
    node.indeterminate = Boolean(value);
    return {
      update(next) {
        node.indeterminate = Boolean(next);
      }
    };
  }
</script>

<div class="relative min-h-screen overflow-hidden pb-20 md:pb-0">
  <div class="pointer-events-none absolute inset-0">
    <div class="absolute -top-32 -right-20 h-96 w-96 rounded-full bg-accent/5 blur-3xl"></div>
    <div class="absolute top-1/4 -left-32 h-80 w-80 rounded-full bg-accent/3 blur-3xl"></div>
  </div>
  <div class="relative py-6">
    <div class="mx-auto max-w-[1800px] sm:px-2 lg:px-8">
      <div class="mb-6">
        <div class="glass-card overflow-hidden">
          <div class="px-5 py-4 md:px-6 md:py-5">
            <div class="flex flex-wrap items-center justify-between gap-4">
              <div class="flex items-center gap-3 md:gap-4">
                <div
                  class="flex h-11 w-11 items-center justify-center rounded-xl bg-accent shadow-md shadow-accent/20 md:h-12 md:w-12"
                >
                  <svg
                    class="h-5 w-5 text-white md:h-6 md:w-6"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                    stroke-width="2"
                  >
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z"
                    ></path>
                  </svg>
                </div>
                <div>
                  <h1 class="text-xl font-bold text-gray-900 md:text-2xl dark:text-white">
                    稍后再看
                  </h1>
                  <p class="mt-0.5 text-xs text-gray-500 md:text-sm dark:text-gray-400">
                    保存你想稍后观看的视频 <span class="text-gray-400 dark:text-gray-500">
                      · 热区 {backlogStats.hot_count}/{backlogStats.capacity}
                    </span>
                  </p>
                </div>
              </div>
              <div class="flex items-center gap-3 md:gap-4">
                <div class="flex items-center gap-2.5">
                  <div class="flex flex-col">
                    <span
                      class="text-[0.625rem] tracking-wider text-gray-500 uppercase dark:text-gray-400"
                    >
                      视频总数
                    </span><span
                      class="text-base leading-tight font-bold text-gray-900 md:text-lg dark:text-gray-100"
                    >
                      {videos.length}
                    </span>
                  </div>
                  <div class="h-8 w-px bg-gray-200 dark:bg-gray-700"></div>
                  <div class="flex flex-col">
                    <span
                      class="text-[0.625rem] tracking-wider text-gray-500 uppercase dark:text-gray-400"
                    >
                      当前显示
                    </span><span class="text-base leading-tight font-bold text-accent md:text-lg">
                      {filteredVideos.length}
                    </span>
                  </div>
                </div>
                {#if syncing}
                  <div
                    class="flex items-center gap-1.5 rounded-full bg-accent/10 px-2.5 py-1 text-accent"
                  >
                    <svg class="h-3.5 w-3.5 animate-spin" fill="none" viewBox="0 0 24 24">
                      <circle
                        class="opacity-25"
                        cx="12"
                        cy="12"
                        r="10"
                        stroke="currentColor"
                        stroke-width="4"
                      ></circle><path
                        class="opacity-75"
                        fill="currentColor"
                        d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
                      ></path>
                    </svg><span class="text-[0.6875rem] font-medium">同步中</span>
                  </div>
                {/if}
              </div>
            </div>
            <div
              class="mt-4 inline-flex items-center gap-1 rounded-xl bg-gray-100/80 p-1 dark:bg-white/5"
            >
              {#each tabs as tab (tab.value)}
                <button
                  class={toClass(
                    'flex items-center gap-1.5 rounded-lg px-4 py-1.5 text-xs font-medium transition-colors',
                    viewMode === tab.value
                      ? 'bg-white text-accent shadow-sm dark:bg-gray-700 dark:text-white'
                      : 'text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200'
                  )}
                  onclick={(_e) => {
                    switchView(tab.value);
                  }}
                >
                  {tab.label}
                  {#if tab.value === 'backlog'}
                    <span
                      class="rounded bg-gray-200 px-1 text-[0.625rem] text-gray-600 dark:bg-gray-600 dark:text-gray-200"
                    >
                      {backlogStats.counts.cold || 0}
                    </span>
                  {/if}
                </button>
              {/each}
            </div>
          </div>
        </div>
      </div>
      {#if viewMode === 'hot'}
        <div class="glass-card overflow-hidden">
          <div
            class="flex items-center justify-between border-b border-glass-border bg-white/30 px-5 py-3.5 dark:bg-white/5"
          >
            <div class="flex items-center gap-2">
              <svg
                class="h-5 w-5 text-accent"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
                stroke-width="1.8"
              >
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  d="M19 11H5m14 0a2 2 0 012 2v6a2 2 0 01-2 2H5a2 2 0 01-2-2v-6a2 2 0 012-2m14 0V9a2 2 0 00-2-2M5 11V9a2 2 0 012-2m0 0V5a2 2 0 012-2h6a2 2 0 012 2v2M7 7h10"
                ></path>
              </svg>
              <h2 class="text-base font-semibold text-gray-900 dark:text-gray-100">视频列表</h2>
            </div>
            <div class="flex items-center space-x-3">
              {#if !selectMode && videos.length > 0}
                <button
                  class="flex items-center gap-1.5 rounded-xl bg-accent/10 px-4 py-1.5 text-xs font-medium text-accent transition-all duration-200 hover:bg-accent/20"
                  onclick={(e, ...rest) => {
                    enterSelectMode(e, ...rest);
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
                      d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2m-6 9l2 2 4-4"
                    ></path>
                  </svg> 批量管理
                </button>
              {/if}
            </div>
          </div>
          {#if selectMode}
            <div
              class="flex flex-wrap items-center justify-between gap-2 border-b border-glass-border bg-accent/8 px-5 py-3 dark:bg-accent/12"
            >
              <div class="flex items-center space-x-4">
                <label class="group flex cursor-pointer items-center space-x-2">
                  <input
                    class="h-4 w-4 rounded-lg border-gray-300 text-accent transition-colors focus:ring-accent focus:ring-offset-0 dark:border-gray-600"
                    type="checkbox"
                    checked={allFilteredSelected}
                    use:setIndeterminate={someFilteredSelected}
                    onchange={(e, ...rest) => {
                      toggleSelectAllFiltered(e, ...rest);
                    }}
                  /><span
                    class="text-sm font-medium text-gray-700 transition-colors group-hover:text-accent dark:text-gray-300"
                  >
                    全选当前 ({filteredVideos.length})
                  </span>
                </label><span
                  class="inline-flex items-center gap-1.5 rounded-lg bg-accent/15 px-2.5 py-1 text-xs font-semibold text-accent"
                >
                  <svg
                    class="h-3 w-3"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                    stroke-width="2"
                  >
                    <path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7"></path>
                  </svg>
                  已选 {selectedBvids.size} 个
                </span>
              </div>
              <div class="flex items-center space-x-2">
                <button
                  class="flex items-center gap-1.5 rounded-xl bg-red-500 px-4 py-1.5 text-xs font-semibold text-white shadow-md shadow-red-500/20 transition-all duration-200 hover:bg-red-600 disabled:cursor-not-allowed disabled:opacity-50"
                  disabled={selectedBvids.size === 0 || deleting}
                  onclick={(e, ...rest) => {
                    batchDeleteSelected(e, ...rest);
                  }}
                >
                  {#if deleting}
                    <svg class="h-3.5 w-3.5 animate-spin" fill="none" viewBox="0 0 24 24">
                      <circle
                        class="opacity-25"
                        cx="12"
                        cy="12"
                        r="10"
                        stroke="currentColor"
                        stroke-width="4"
                      ></circle><path
                        class="opacity-75"
                        fill="currentColor"
                        d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"
                      ></path>
                    </svg>
                  {:else}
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
                  {/if}<span>{deleting ? '删除中...' : '删除选中'}</span>
                </button><button
                  class="rounded-xl px-4 py-1.5 text-xs font-semibold text-gray-600 transition-all duration-200 hover:bg-gray-100 disabled:opacity-50 dark:text-gray-400 dark:hover:bg-gray-700"
                  disabled={deleting}
                  onclick={(e, ...rest) => {
                    exitSelectMode(e, ...rest);
                  }}
                >
                  取消
                </button>
              </div>
            </div>
          {/if}{#if !loading && videos.length > 0}
            <VideoFilterBar
              {sortKey}
              {sortOrder}
              {selectedCategory}
              {selectedOwner}
              {sortOptions}
              {allCategories}
              {allOwners}
              onUpdateSortKey={(v) => (sortKey = v)}
              onUpdateSortOrder={(v) => (sortOrder = v)}
              onUpdateSelectedCategory={(v) => (selectedCategory = v)}
              onUpdateSelectedOwner={(v) => (selectedOwner = v)}
            />
          {/if}
          <div class="p-6">
            {#if loading}
              <div class="flex justify-center py-20">
                <div class="glass-card flex items-center gap-3 px-6 py-4">
                  <svg class="h-5 w-5 animate-spin text-accent" fill="none" viewBox="0 0 24 24">
                    <circle
                      class="opacity-25"
                      cx="12"
                      cy="12"
                      r="10"
                      stroke="currentColor"
                      stroke-width="4"
                    ></circle><path
                      class="opacity-75"
                      fill="currentColor"
                      d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
                    ></path>
                  </svg><span class="text-sm font-medium text-gray-700 dark:text-gray-300">
                    加载中...
                  </span>
                </div>
              </div>
            {:else if error}
              <div class="py-20 text-center">
                <div
                  class="mx-auto mb-4 flex h-20 w-20 items-center justify-center rounded-full bg-red-50 dark:bg-red-900/20"
                >
                  <svg
                    class="h-10 w-10 text-red-400"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                  >
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      stroke-width="2"
                      d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z"
                    ></path>
                  </svg>
                </div>
                <p class="font-medium text-red-500 dark:text-red-400">{error}</p>
                <button
                  class="mt-5 rounded-xl bg-accent px-5 py-2.5 font-medium text-white shadow-lg shadow-accent/20 transition-all duration-200 hover:bg-accent/90"
                  onclick={(e, ...rest) => {
                    fetchWatchLater(e, ...rest);
                  }}
                >
                  重试
                </button>
              </div>
            {:else if videos.length === 0}
              <div class="py-20 text-center">
                <div
                  class="mx-auto mb-4 flex h-20 w-20 items-center justify-center rounded-full bg-gray-100 dark:bg-gray-800"
                >
                  <svg
                    class="h-10 w-10 text-gray-400"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                  >
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      stroke-width="2"
                      d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z"
                    ></path>
                  </svg>
                </div>
                <h3 class="text-lg font-medium text-gray-700 dark:text-gray-300">
                  稍后再看列表为空
                </h3>
                <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
                  在 B 站添加视频到稍后再看吧
                </p>
              </div>
            {:else if filteredVideos.length === 0}
              <div class="py-20 text-center">
                <div
                  class="mx-auto mb-4 flex h-20 w-20 items-center justify-center rounded-full bg-gray-100 dark:bg-gray-800"
                >
                  <svg
                    class="h-10 w-10 text-gray-400"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                  >
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      stroke-width="2"
                      d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z"
                    ></path>
                  </svg>
                </div>
                <h3 class="text-lg font-medium text-gray-700 dark:text-gray-300">没有匹配的视频</h3>
                <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">尝试调整筛选条件</p>
              </div>
            {:else}
              <div
                style="grid-template-columns: repeat(auto-fill, minmax(220px, 1fr))"
                class="stagger-children grid gap-3"
              >
                {#each filteredVideos as video (video.bvid)}
                  <VideoGridCard
                    {video}
                    {selectMode}
                    isSelected={isSelected(video.bvid)}
                    timeField="'add_at'"
                    onClick={(_e) => {
                      openVideo(video);
                    }}
                    onToggleSelect={(_e) => {
                      toggleSelect(video.bvid);
                    }}
                  >
                    {#snippet actions({ video: v })}
                      <div
                        class="glass-icon-btn !h-6 !w-6"
                        title="下载"
                        onclick={(e) => {
                          e.stopPropagation();
                          e.preventDefault();
                          handleDownload(v);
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
                      <div
                        class="glass-icon-btn !h-6 !w-6 hover:!bg-red-500/20 hover:!text-red-500"
                        title="从稍后再看移除"
                        onclick={(e) => {
                          e.stopPropagation();
                          confirmDeleteOne(v);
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
                    {/snippet}
                  </VideoGridCard>
                {/each}
              </div>
            {/if}
          </div>
        </div>
      {:else}
        <WatchLaterBacklog
          onChanged={(e, ...rest) => {
            onBacklogChanged(e, ...rest);
          }}
        />
      {/if}
    </div>
  </div>
  {#if confirmDialog.show}
    <div
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/50"
      onclick={(e, ...rest) => {
        if (e.target !== e.currentTarget) return;
        cancelConfirm(e, ...rest);
      }}
    >
      <div class="mx-4 w-full max-w-sm rounded-lg bg-white p-4 shadow-xl dark:bg-gray-800">
        <div class="flex items-start space-x-3">
          <div
            class="flex h-9 w-9 flex-shrink-0 items-center justify-center rounded-full bg-red-100 dark:bg-red-900/30"
          >
            <svg
              class="h-5 w-5 text-red-600 dark:text-red-400"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
            >
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="2"
                d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z"
              ></path>
            </svg>
          </div>
          <div class="flex-1">
            <h3 class="text-sm font-medium text-gray-900 dark:text-gray-100">
              {confirmDialog.title}
            </h3>
            <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{confirmDialog.message}</p>
          </div>
        </div>
        <div class="mt-4 flex justify-end space-x-2">
          <button
            class="rounded-md bg-gray-100 px-3 py-1.5 text-xs text-gray-700 transition-colors hover:bg-gray-200 disabled:opacity-50 dark:bg-gray-700 dark:text-gray-300 dark:hover:bg-gray-600"
            disabled={deleting}
            onclick={(e, ...rest) => {
              cancelConfirm(e, ...rest);
            }}
          >
            取消
          </button><button
            class="flex items-center space-x-1 rounded-md bg-red-500 px-3 py-1.5 text-xs text-white transition-colors hover:bg-red-600 disabled:opacity-50"
            disabled={deleting}
            onclick={(e, ...rest) => {
              executeConfirmedDelete(e, ...rest);
            }}
          >
            {#if deleting}
              <svg class="h-3 w-3 animate-spin" fill="none" viewBox="0 0 24 24">
                <circle
                  class="opacity-25"
                  cx="12"
                  cy="12"
                  r="10"
                  stroke="currentColor"
                  stroke-width="4"
                ></circle><path
                  class="opacity-75"
                  fill="currentColor"
                  d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"
                ></path>
              </svg>
            {/if}<span>{deleting ? '删除中...' : '确认删除'}</span>
          </button>
        </div>
      </div>
    </div>
  {/if}{#if toast.show}
    <div
      class={toClass(
        'fixed bottom-6 left-1/2 z-50 -translate-x-1/2 rounded-md px-4 py-2 text-sm text-white shadow-lg',
        toast.type === 'error' ? 'bg-red-500' : 'bg-green-500'
      )}
    >
      {toast.message}
    </div>
  {/if}<DownloadDialog
    show={showDownloadDialog}
    videoInfo={currentVideo}
    onUpdateShow={(v) => (showDownloadDialog = v)}
    onDownloadComplete={(e, ...rest) => {
      handleDownloadComplete(e, ...rest);
    }}
  /><FavoriteDialog
    modelValue={showFavoriteDialog}
    videoInfo={currentVideo}
    onUpdateModelValue={(v) => (showFavoriteDialog = v)}
    onFavoriteDone={(e, ...rest) => {
      handleFavoriteDone(e, ...rest);
    }}
  />
</div>
