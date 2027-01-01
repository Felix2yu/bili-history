<script>
  import { onMount } from 'svelte';
  import Pagination from '../Pagination.svelte';
  import VideoPlayerDialog from '../VideoPlayerDialog.svelte';
  import { getDownloadedVideos, deleteDownloadedVideo } from '~/utils/api';
  import { showNotify } from '~/lib/vant-shim.svelte';
  import SimpleSearchBar from '../SimpleSearchBar.svelte';
  import { openInBrowser } from '~/utils/openUrl.js';
  import { normalizeImageUrl } from '~/utils/imageUrl.js';
  // 定义组件选项

  // 状态变量
  let isLoading = $state(true);
  let downloads = $state({
    videos: [],
    total: 0,
    page: 1,
    limit: 20,
    pages: 1
  });
  let searchTerm = $state('');
  let currentPage = $state(1);

  // 视频播放相关
  let showVideoPlayer = $state(false);
  let currentVideoPath = $state('');

  // 删除相关
  let showDeleteConfirm = $state(false);
  let currentVideo = $state(null);
  let deleteDirectory = $state(true);
  let isDeleting = $state(false);

  // 加载已下载的视频
  const loadDownloadedVideos = async () => {
    try {
      isLoading = true;
      const response = await getDownloadedVideos(searchTerm, currentPage, 20);

      if (response.data && response.data.status === 'success' && response.data.data) {
        downloads = {
          videos: response.data.data.videos || [],
          total: response.data.data.total || 0,
          page: response.data.data.page || 1,
          limit: response.data.data.limit || 20,
          pages: response.data.data.pages || 1
        };
      } else {
        console.error('获取下载视频失败:', response.data?.message || '未知错误');
      }
    } catch (error) {
      console.error('请求获取下载视频列表出错:', error);
    } finally {
      isLoading = false;
    }
  };

  // 处理页码变化
  const handlePageChange = (page) => {
    currentPage = page;
    loadDownloadedVideos();
  };

  // 播放视频
  const playVideo = (filePath) => {
    // 先关闭播放器并重置路径
    showVideoPlayer = false;
    currentVideoPath = '';

    // 在短暂延迟后重新设置路径并打开播放器
    setTimeout(() => {
      currentVideoPath = filePath;
      showVideoPlayer = true;
    }, 50);
  };

  // 处理删除视频
  const handleDeleteVideo = (video) => {
    currentVideo = video;
    showDeleteConfirm = true;
    deleteDirectory = true;
  };

  // 获取视频目录
  const getVideoDirectory = (video) => {
    // 如果视频对象已经有目录属性，直接使用
    if (video.directory) return video.directory;

    // 否则，尝试从第一个文件路径中提取目录
    if (video.files && video.files.length > 0) {
      const filePath = video.files[0].file_path;
      if (filePath) {
        // 提取目录路径 (去掉文件名)
        const lastSlashIndex = Math.max(filePath.lastIndexOf('/'), filePath.lastIndexOf('\\'));
        if (lastSlashIndex !== -1) {
          return filePath.substring(0, lastSlashIndex);
        }
      }
    }
    return null;
  };

  // 确认删除视频
  const confirmDeleteVideo = async () => {
    try {
      isDeleting = true;

      // 确定目录路径
      const directory = getVideoDirectory(currentVideo);

      // 产物按 BV 归类，删除也用 BV 匹配（同一 BV 的成品与弹幕/字幕/封面一起删除）
      const bvid = currentVideo?.bvid || null;

      // 既没有 BV 也没有目录路径时无法定位文件
      if (!bvid && !directory) {
        showNotify({
          type: 'warning',
          message: '无法获取视频信息，删除失败'
        });
        isDeleting = false;
        return;
      }

      const response = await deleteDownloadedVideo(bvid, deleteDirectory, directory);

      if (response.data && response.data.status === 'success') {
        showNotify({
          type: 'success',
          message: response.data.message
        });

        // 关闭对话框
        showDeleteConfirm = false;

        // 重新加载列表
        await loadDownloadedVideos();
      } else {
        throw new Error(response.data?.message || '删除视频失败');
      }
    } catch (error) {
      showNotify({
        type: 'danger',
        message: error.response?.data?.message || error.message || '删除视频失败'
      });
    } finally {
      isDeleting = false;
    }
  };

  // 点击视频跳转到B站
  const handleVideoClick = async (video) => {
    // 构建视频链接，使用bvid而不是cid
    const url = `https://www.bilibili.com/video/${video.bvid}`;
    // 在系统默认浏览器中打开
    await openInBrowser(url);
  };

  // 点击作者头像或名称跳转到作者页面
  const handleAuthorClick = async (video) => {
    if (video.author_mid) {
      const url = `https://space.bilibili.com/${video.author_mid}`;
      await openInBrowser(url);
    }
  };

  // 检查是否为浏览器不支持的格式（MKV / MOV 容器）
  const isUnsupportedFormat = (video) => {
    if (!video.files || !video.files.length) return false;
    const fileName = video.files[0].file_path || '';
    const lower = fileName.toLowerCase();
    // MKV 与 HEVC 的 MOV 在多数浏览器里无法直接播放（MOV 仅 Safari 可用）
    return lower.endsWith('.mkv') || lower.endsWith('.mov');
  };

  // 初始数据初始化组件状态
  const initialData = await (async () => {
    try {
      const response = await getDownloadedVideos('', 1, 20);
      if (response.data?.status === 'success' && response.data?.data) {
        return { downloads: response.data.data };
      }
      return { downloads: { videos: [], total: 0, page: 1, limit: 20, pages: 1 } };
    } catch (error) {
      console.error('获取下载列表失败:', error);
      return { downloads: { videos: [], total: 0, page: 1, limit: 20, pages: 1 } };
    }
  })();

  // 初始数据初始化组件状态
  if (initialData?.downloads) {
    downloads = initialData.downloads;
    isLoading = false;
  }

  // 组件挂载时加载数据
  onMount(() => {
    if (!downloads?.videos || downloads.videos.length === 0) {
      loadDownloadedVideos();
    }
  });
</script>

<div class="overflow-y-auto">
  <div class="mb-6">
    <SimpleSearchBar
      class="w-full"
      modelValue={searchTerm}
      placeholder="搜索已下载的视频或目录路径..."
      onUpdateModelValue={(v) => (searchTerm = v)}
      onSearch={(e, ...rest) => {
        loadDownloadedVideos(e, ...rest);
      }}
    />
  </div>
  <div>
    {#if isLoading}
      <div class="flex flex-col items-center justify-center py-12">
        <svg class="mb-4 h-8 w-8 animate-spin text-accent" fill="none" viewBox="0 0 24 24">
          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"
          ></circle><path
            class="opacity-75"
            fill="currentColor"
            d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
          ></path>
        </svg>
        <p class="text-gray-500 dark:text-gray-400">加载中，请稍候...</p>
      </div>
    {:else if !downloads.videos || downloads.videos.length === 0}
      <div class="flex flex-col items-center justify-center py-12">
        <svg
          class="mb-4 h-16 w-16 text-gray-400"
          fill="none"
          viewBox="0 0 24 24"
          stroke="currentColor"
        >
          <path
            stroke-linecap="round"
            stroke-linejoin="round"
            stroke-width="1.5"
            d="M7 16a4 4 0 01-.88-7.903A5 5 0 1115.9 6L16 6a5 5 0 011 9.9M9 19l3 3m0 0l3-3m-3 3V10"
          ></path>
        </svg>
        <p class="mb-2 text-xl font-medium text-gray-600 dark:text-gray-300">暂无下载记录</p>
        <p class="mb-4 text-center text-gray-500 dark:text-gray-400">
          你还没有下载任何视频，在浏览历史记录时可以点击"下载"按钮下载视频。
        </p>
      </div>
    {:else}
      <div>
        <p class="mb-4 text-sm text-gray-500 dark:text-gray-400">
          共找到 {downloads.total} 个下载记录，当前第 {downloads.page} 页，共 {downloads.pages} 页
        </p>
        <div class="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5">
          {#each downloads.videos as video, index (index)}
            <div
              class="group relative overflow-hidden rounded-md border border-gray-200/50 bg-white/50 backdrop-blur-sm transition-all duration-200 hover:border-accent hover:shadow-sm dark:border-gray-700/50 dark:bg-gray-800/50"
            >
              <div
                class="group relative cursor-pointer overflow-hidden pb-[56.25%]"
                onclick={(_e) => {
                  handleVideoClick(video);
                }}
              >
                <img
                  class="absolute inset-0 h-full w-full object-cover transition-transform duration-300 group-hover:scale-105"
                  src={normalizeImageUrl(video.cover) ||
                    '/api/images/proxy?url=https%3A%2F%2Fi0.hdslb.com%2Fbfs%2Farchive%2Fc9e72655b7c9c9c68a30d3275313c501e68427d1.jpg'}
                  alt={video.title}
                  loading="lazy"
                  onerror={(e) => {
                    e.currentTarget.src =
                      '/api/images/proxy?url=https%3A%2F%2Fi0.hdslb.com%2Fbfs%2Farchive%2Fc9e72655b7c9c9c68a30d3275313c501e68427d1.jpg';
                  }}
                />
                <div
                  class="absolute inset-0 flex items-center justify-center opacity-0 transition-opacity group-hover:opacity-100"
                >
                  {#if video.files && video.files.length > 0 && !video.files[0].is_audio_only}
                    <button
                      class="flex h-8 w-8 items-center justify-center rounded-full bg-accent/80 text-white backdrop-blur-sm"
                      onclick={(e) => {
                        e.stopPropagation();
                        playVideo(video.files[0].file_path);
                      }}
                    >
                      <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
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
                      </svg>
                    </button>
                  {/if}
                </div>
                <div
                  class="absolute right-1 bottom-1 flex items-center gap-1 rounded bg-black/60 px-1 py-0.5 text-[0.625rem] text-white backdrop-blur-sm"
                >
                  {#if isUnsupportedFormat(video)}
                    <span class="rounded bg-amber-500/80 px-1 text-[0.5625rem]">不支持播放</span>
                  {/if}{#if video.files && video.files.length > 0}
                    <div>{video.files[0].size_mb.toFixed(1)} MB</div>
                  {/if}
                </div>
                <div
                  class="absolute top-1.5 right-1.5 z-20 hidden h-6 w-6 cursor-pointer items-center justify-center rounded-md bg-[#7d7c75]/60 backdrop-blur-sm transition-all duration-200 group-hover:flex hover:bg-[#7d7c75]/80"
                  onclick={(e) => {
                    e.stopPropagation();
                    handleDeleteVideo(video);
                  }}
                >
                  <svg
                    class="h-3.5 w-3.5 text-white"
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
                  </svg>
                </div>
                {#if video.files && video.files.length > 1}
                  <div
                    class="absolute top-1 left-1 rounded bg-accent px-1 py-0.5 text-[0.625rem] text-white"
                  >
                    {video.files.length}
                  </div>
                {/if}
              </div>
              <div class="flex flex-col space-y-1 p-2">
                <div
                  class="line-clamp-1 cursor-pointer text-xs font-medium text-gray-900 dark:text-gray-100"
                  onclick={(_e) => {
                    handleVideoClick(video);
                  }}
                >
                  {video.title}
                </div>
                <div class="flex items-center space-x-1">
                  {#if normalizeImageUrl(video.author_face)}
                    <img
                      class="h-3.5 w-3.5 cursor-pointer rounded-full object-cover"
                      src={normalizeImageUrl(video.author_face)}
                      alt={video.author_name}
                      loading="lazy"
                      onerror={(e) => {
                        e.currentTarget.style.display = 'none';
                      }}
                      onclick={(e) => {
                        e.stopPropagation();
                        handleAuthorClick(video);
                      }}
                    />
                  {/if}<span
                    class="cursor-pointer truncate text-[0.625rem] text-gray-600 hover:text-accent dark:text-gray-400"
                    onclick={(e) => {
                      e.stopPropagation();
                      handleAuthorClick(video);
                    }}
                  >
                    {video.author_name || '未知UP主'}
                  </span>
                </div>
                <div
                  class="flex items-center justify-between text-[0.625rem] text-gray-500 dark:text-gray-400"
                >
                  <div class="flex items-center space-x-1">
                    <svg class="h-2.5 w-2.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                      <path
                        stroke-linecap="round"
                        stroke-linejoin="round"
                        stroke-width="2"
                        d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z"
                      ></path>
                    </svg><span>{video.download_date}</span>
                  </div>
                </div>
              </div>
            </div>
          {/each}
        </div>
        <div class="mt-8 flex justify-center">
          <Pagination
            {currentPage}
            totalPages={downloads.pages}
            onPageChange={(e, ...rest) => {
              handlePageChange(e, ...rest);
            }}
          />
        </div>
      </div>
    {/if}
  </div>
  <VideoPlayerDialog
    show={showVideoPlayer}
    videoPath={currentVideoPath}
    onUpdateShow={(v) => (showVideoPlayer = v)}
  />{#if showDeleteConfirm}
    <div class="fixed inset-0 z-50 flex items-center justify-center">
      <div
        class="fixed inset-0 bg-black/50"
        onclick={(_e) => {
          showDeleteConfirm = false;
        }}
      ></div>
      <div
        class="relative z-10 w-[500px] rounded-lg border border-gray-200 bg-white p-6 dark:border-gray-700 dark:bg-gray-800"
      >
        <h3 class="mb-4 text-lg font-medium text-gray-900 dark:text-gray-100">确认删除视频</h3>
        <p class="mb-4 text-gray-600 dark:text-gray-400">确定要删除以下视频吗？此操作不可恢复。</p>
        <p class="mb-2 font-medium text-gray-800 dark:text-gray-100">
          {currentVideo?.title || '未知视频'}
        </p>
        <div class="mb-3 text-sm text-gray-500">
          {#if currentVideo?.bvid}
            <p>BV: {currentVideo?.bvid}</p>
          {/if}
          <div class="mt-2">
            <p class="mb-1 text-gray-600 dark:text-gray-400">目录路径:</p>
            <div
              class="rounded-md border border-gray-200 bg-gray-50 px-3 py-2 text-sm break-all text-gray-700 dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300"
            >
              {getVideoDirectory(currentVideo) || '无法获取目录路径'}
            </div>
          </div>
        </div>
        <div class="mb-4">
          <label class="flex cursor-pointer items-center space-x-2 select-none">
            <input
              class="h-4 w-4 rounded border-gray-300 text-accent focus:ring-accent dark:border-gray-600"
              bind:checked={deleteDirectory}
              type="checkbox"
            /><span>同时删除整个目录（包含所有相关文件）</span>
          </label>
        </div>
        {#if !currentVideo?.bvid && getVideoDirectory(currentVideo)}
          <div
            class="mb-4 rounded-md border border-amber-200 bg-amber-50 p-2 dark:border-amber-800 dark:bg-amber-900/20"
          >
            <p class="text-sm text-amber-700">
              <span class="font-medium">提示：</span> 该视频可能来自收藏夹批量下载，将使用目录路径进行删除。
            </p>
          </div>
        {/if}
        <div class="mt-6 flex justify-end space-x-3">
          <button
            class="rounded-md border border-gray-300 bg-white px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50 dark:border-gray-600 dark:bg-gray-800 dark:text-gray-200 dark:hover:bg-gray-700"
            onclick={(_e) => {
              showDeleteConfirm = false;
            }}
          >
            取消
          </button><button
            class="rounded-md bg-red-600 px-4 py-2 text-sm font-medium text-white hover:bg-red-700"
            disabled={isDeleting || (!currentVideo?.bvid && !getVideoDirectory(currentVideo))}
            onclick={(e, ...rest) => {
              confirmDeleteVideo(e, ...rest);
            }}
          >
            {isDeleting ? '删除中...' : '确认删除'}
          </button>
        </div>
      </div>
    </div>
  {/if}
</div>

<style>
  .line-clamp-2 {
    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    overflow: hidden;
  }

  .group:hover .group-hover\:block {
    display: block;
  }
</style>
