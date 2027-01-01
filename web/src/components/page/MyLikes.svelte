<script>
  import { onMount } from 'svelte';
  import { showNotify } from '~/lib/vant-shim.svelte';
  import { getLikeLocal, syncLikes, getTaskStatus, batchCheckFavoriteStatus } from '~/utils/api';
  import VideoGridCard from '../VideoGridCard.svelte';
  import VideoFilterBar from '../VideoFilterBar.svelte';
  import Pagination from '../Pagination.svelte';
  import DownloadDialog from '../DownloadDialog.svelte';
  import FavoriteDialog from '../FavoriteDialog.svelte';
  import { toClass } from '~/utils/dom';
  let loading = $state(false);
  let syncing = $state(false);
  let error = $state('');
  let videos = $state([]);
  let totalCount = $state(0);
  let currentPage = $state(1);
  let pageSize = $state(50);

  let sortKey = $state('fetch_time');
  let sortOrder = $state('desc');
  let selectedOwner = $state('');
  let selectedCategory = $state('');

  let allOwners = $state([]);
  let allCategories = $state([]);

  let showDownloadDialog = $state(false);
  let showFavoriteDialog = $state(false);
  let currentVideo = $state({});
  let _favoriteStatus = $state({});

  const sortOptions = [
    { key: 'pubdate', label: '发布时间' },
    { key: 'fetch_time', label: '同步时间' },
    { key: 'duration', label: '时长' },
    { key: 'view', label: '播放量' }
  ];

  let totalPages = $derived(Math.ceil(totalCount / pageSize));

  function handleSortChange() {
    currentPage = 1;
    fetchLocal();
  }

  function handleFilterChange() {
    currentPage = 1;
    fetchLocal();
  }

  function goToPage(page) {
    currentPage = page;
    fetchLocal();
    window.scrollTo({ top: 0, behavior: 'smooth' });
  }

  const initialData = await (async () => {
    try {
      const response = await getLikeLocal({
        page: 1,
        size: 50,
        sort: 'fetch_time',
        order: 'desc'
      });
      if (response.data.status === 'success') {
        return {
          videos: response.data.data.list || [],
          totalCount: response.data.data.total || 0
        };
      }
      return { videos: [], totalCount: 0 };
    } catch (error) {
      console.error('获取点赞列表失败:', error);
      return { videos: [], totalCount: 0 };
    }
  })();

  if (initialData) {
    videos = initialData.videos;
    totalCount = initialData.totalCount;
  }

  onMount(async () => {
    if (videos.length === 0) {
      await fetchLocal();
    }
    loadFilterOptions();
  });

  async function fetchLocal() {
    loading = true;
    error = '';
    try {
      const response = await getLikeLocal({
        page: currentPage,
        size: pageSize,
        sort: sortKey,
        order: sortOrder,
        category: selectedCategory || undefined,
        owner: selectedOwner || undefined
      });
      if (response.data.status === 'success') {
        videos = response.data.data.list || [];
        totalCount = response.data.data.total || 0;
      } else {
        error = response.data.message || '获取点赞数据失败';
      }
    } catch (e) {
      error = '请求失败: ' + (e.message || '未知错误');
    } finally {
      loading = false;
    }
    checkFavoriteStatus();
  }

  async function loadFilterOptions() {
    try {
      const response = await getLikeLocal({ page: 1, size: 500, sort: 'pubdate', order: 'desc' });
      if (response.data.status === 'success') {
        const list = response.data.data.list || [];
        const ownerMap = {};
        const catMap = {};
        for (const v of list) {
          const owner = v.owner_name || '未知';
          ownerMap[owner] = (ownerMap[owner] || 0) + 1;
          const cat = v.tname || '未知分区';
          catMap[cat] = (catMap[cat] || 0) + 1;
        }
        allOwners = Object.entries(ownerMap)
          .map(([name, count]) => ({ name, count }))
          .sort((a, b) => b.count - a.count);
        allCategories = Object.entries(catMap)
          .map(([tname, count]) => ({ tname, count }))
          .sort((a, b) => b.count - a.count);
      }
    } catch (e) {
      console.warn('加载筛选选项失败:', e);
    }
  }

  async function syncFromBilibili() {
    syncing = true;
    try {
      const response = await syncLikes();
      if (response.data.status === 'success') {
        const data = response.data.data || {};
        if (data.task_id) {
          const result = await pollTaskStatus(data.task_id);
          if (result.status === 'success' || result.status === 'completed') {
            const extra = parseResultJson(result.result);
            const total = extra?.total || 0;
            showNotify({ type: 'success', message: `同步完成：共 ${total} 条点赞记录` });
          } else {
            showNotify({ type: 'warning', message: result.error || result.message || '同步失败' });
          }
        } else {
          const total = data.total || 0;
          showNotify({ type: 'success', message: `同步完成：共 ${total} 条点赞记录` });
        }
        await fetchLocal();
        loadFilterOptions();
      } else {
        showNotify({ type: 'warning', message: response.data.message || '同步失败' });
      }
    } catch (e) {
      showNotify({ type: 'danger', message: '同步失败: ' + (e.message || '未知错误') });
    } finally {
      syncing = false;
    }
  }

  function parseResultJson(result) {
    if (!result) return null;
    if (typeof result === 'object') return result;
    try {
      return JSON.parse(result);
    } catch {
      return null;
    }
  }

  async function pollTaskStatus(taskId, maxAttempts = 60, interval = 2000) {
    for (let i = 0; i < maxAttempts; i++) {
      try {
        const response = await getTaskStatus(taskId);
        const result = response.data.data || response.data;
        if (
          result.status === 'success' ||
          result.status === 'failed' ||
          result.status === 'completed'
        ) {
          return result;
        }
      } catch (e) {
        console.warn('查询任务状态失败:', e);
      }
      await new Promise((resolve) => setTimeout(resolve, interval));
    }
    return { status: 'timeout', message: '任务执行超时，请稍后查看结果' };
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
                    fill="currentColor"
                    viewBox="0 0 24 24"
                  >
                    <path
                      d="M12 21.35l-1.45-1.32C5.4 15.36 2 12.28 2 8.5 2 5.42 4.42 3 7.5 3c1.74 0 3.41.81 4.5 2.09C13.09 3.81 14.76 3 16.5 3 19.58 3 22 5.42 22 8.5c0 3.78-3.4 6.86-8.55 11.54L12 21.35z"
                    ></path>
                  </svg>
                </div>
                <div>
                  <h1 class="text-xl font-bold text-gray-900 md:text-2xl dark:text-white">
                    我的点赞
                  </h1>
                  <p class="mt-0.5 text-xs text-gray-500 md:text-sm dark:text-gray-400">
                    记录你在 B 站点赞过的所有精彩视频
                  </p>
                </div>
              </div>
              <div class="flex flex-wrap items-center gap-3 md:gap-4">
                <div class="flex items-center gap-2.5">
                  <div class="flex h-8 w-8 items-center justify-center rounded-lg bg-accent/10">
                    <svg
                      class="h-4 w-4 text-accent"
                      fill="none"
                      viewBox="0 0 24 24"
                      stroke="currentColor"
                      stroke-width="2"
                    >
                      <path
                        stroke-linecap="round"
                        stroke-linejoin="round"
                        d="M15 12a3 3 0 11-6 0 3 3 0 016 0z"
                      ></path><path
                        stroke-linecap="round"
                        stroke-linejoin="round"
                        d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z"
                      ></path>
                    </svg>
                  </div>
                  <div class="flex flex-col">
                    <span class="text-[0.625rem] leading-none text-gray-500 dark:text-gray-400">
                      视频总数
                    </span><span
                      class="mt-0.5 text-base leading-tight font-bold text-gray-900 md:text-lg dark:text-gray-100"
                    >
                      {totalCount}
                    </span>
                  </div>
                </div>
                <div class="hidden h-8 w-px bg-gray-200 md:block dark:bg-gray-700"></div>
                <div class="flex hidden items-center gap-2.5 md:flex">
                  <div
                    class={toClass(
                      'flex h-8 w-8 items-center justify-center rounded-lg',
                      syncing ? 'bg-accent/10' : 'bg-emerald-500/10 dark:bg-emerald-500/20'
                    )}
                  >
                    {#if syncing}
                      <svg class="h-4 w-4 animate-spin text-accent" fill="none" viewBox="0 0 24 24">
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
                      </svg>
                    {:else}
                      <svg
                        class="h-4 w-4 text-emerald-500"
                        fill="none"
                        viewBox="0 0 24 24"
                        stroke="currentColor"
                        stroke-width="2"
                      >
                        <path
                          stroke-linecap="round"
                          stroke-linejoin="round"
                          d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z"
                        ></path>
                      </svg>
                    {/if}
                  </div>
                  <div class="flex flex-col">
                    <span class="text-[0.625rem] leading-none text-gray-500 dark:text-gray-400">
                      同步状态
                    </span><span
                      class={toClass(
                        'mt-0.5 text-sm leading-tight font-semibold',
                        syncing ? 'text-accent' : 'text-emerald-500'
                      )}
                    >
                      {syncing ? '同步中...' : '已同步'}
                    </span>
                  </div>
                </div>
                <button
                  class="flex items-center gap-1.5 rounded-xl bg-accent px-4 py-2 text-xs font-medium text-white shadow-md shadow-accent/20 transition-all hover:bg-accent/90 disabled:cursor-not-allowed disabled:opacity-50 md:gap-2 md:px-5 md:py-2.5 md:text-sm"
                  disabled={syncing}
                  onclick={(e, ...rest) => {
                    syncFromBilibili(e, ...rest);
                  }}
                >
                  <svg
                    class={toClass('h-3.5 w-3.5 md:h-4 md:w-4', { 'animate-spin': syncing })}
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                    stroke-width="2"
                  >
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15"
                    ></path>
                  </svg><span>{syncing ? '同步中...' : '立即同步'}</span>
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>
      <div class="glass-card overflow-hidden">
        <div
          class="flex items-center justify-between border-b border-glass-border bg-white/30 px-5 py-3.5 dark:bg-white/5"
        >
          <div class="flex items-center gap-2.5">
            <div class="h-5 w-1.5 rounded-full bg-accent"></div>
            <h2 class="text-base font-semibold text-gray-900 dark:text-gray-100">点赞视频列表</h2>
          </div>
          <div class="flex items-center gap-2">
            {#if syncing}
              <span
                class="flex items-center gap-1.5 rounded-full bg-accent/10 px-2.5 py-1 text-xs text-accent"
              >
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
                    d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
                  ></path>
                </svg> 正在同步数据
              </span>
            {/if}<span
              class="rounded-full bg-gray-100 px-2.5 py-1 text-xs text-gray-500 dark:bg-gray-800 dark:text-gray-400"
            >
              当前显示 {videos.length} / {totalCount} 个视频
            </span>
          </div>
        </div>
        {#if videos.length > 0}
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
            onSortChange={(e, ...rest) => {
              handleSortChange(e, ...rest);
            }}
            onCategoryChange={(e, ...rest) => {
              handleFilterChange(e, ...rest);
            }}
            onOwnerChange={(e, ...rest) => {
              handleFilterChange(e, ...rest);
            }}
          />
        {/if}
        <div class="p-5">
          {#if loading}
            <div class="flex justify-center py-20">
              <div
                class="inline-flex items-center rounded-md bg-white px-4 py-2 text-gray-900 shadow dark:bg-gray-800 dark:text-gray-100"
              >
                <svg
                  class="mr-3 -ml-1 h-5 w-5 animate-spin text-accent"
                  fill="none"
                  viewBox="0 0 24 24"
                >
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
                </svg><span>加载中...</span>
              </div>
            </div>
          {:else if error}
            <div class="py-20 text-center">
              <svg
                class="mx-auto h-16 w-16 text-red-300"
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
              <p class="mt-4 text-red-500">{error}</p>
              <button
                class="mt-4 rounded-md bg-accent px-4 py-2 text-white transition-colors hover:bg-accent/90"
                onclick={(e, ...rest) => {
                  fetchLocal(e, ...rest);
                }}
              >
                重试
              </button>
            </div>
          {:else if videos.length === 0}
            <div class="py-20 text-center">
              <svg
                class="mx-auto h-16 w-16 text-gray-300"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
              >
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  stroke-width="2"
                  d="M14 10h4.764a2 2 0 011.789 2.894l-3.5 7A2 2 0 0115.263 21h-4.017c-.163 0-.326-.02-.485-.06L7 20m7-10V5a2 2 0 00-2-2h-.095c-.5 0-.905.405-.905.905 0 .714-.211 1.412-.608 2.006L7 11v9m7-10h-2M7 20H5a2 2 0 01-2-2v-6a2 2 0 012-2h2.5"
                ></path>
              </svg>
              <p class="mt-4 text-gray-500 dark:text-gray-400">暂无点赞视频</p>
            </div>
          {:else}
            <div
              style="grid-template-columns: repeat(auto-fill, minmax(220px, 1fr))"
              class="grid gap-3 px-4"
            >
              {#each videos as video (video.bvid)}
                <VideoGridCard
                  {video}
                  timeField="'pubdate'"
                  onClick={(_e) => {
                    openVideo(video);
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
                  {/snippet}
                </VideoGridCard>
              {/each}
            </div>
          {/if}{#if totalPages > 1}
            <div class="mt-6 flex justify-center">
              <Pagination
                {currentPage}
                {totalPages}
                {pageSize}
                onPageChange={(e, ...rest) => {
                  goToPage(e, ...rest);
                }}
              />
            </div>
          {/if}
        </div>
      </div>
    </div>
  </div>
</div>
<DownloadDialog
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
