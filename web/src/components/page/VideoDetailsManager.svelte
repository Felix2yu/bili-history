<script>
  import { onDestroy, onMount } from 'svelte';
  import {
    getVideoDetailsStats,
    fetchVideoDetails,
    createVideoDetailsProgressSSE,
    stopVideoDetailsFetch
  } from '~/utils/api';
  import { showNotify } from '~/lib/vant-shim.svelte';
  import { toClass, toStyle } from '~/utils/dom';
  // 状态变量
  let isLoading = $state(true);
  let isFetching = $state(false);
  let useSessdata = $state(true); // 默认使用SESSDATA
  let stats = $state({
    totalHistoryVideos: 0,
    existingVideosCount: 0,
    invalidVideosCount: 0,
    pendingVideosCount: 0,
    completionPercentage: 0,
    errorTypeStats: {},
    pendingVideos: []
  });

  // 进度相关
  let progressSource = $state(null);
  let progress = $state({
    isProcessing: false,
    totalVideos: 0,
    processedVideos: 0,
    successCount: 0,
    failedCount: 0,
    errorVideos: [],
    skippedInvalidCount: 0,
    progressPercentage: 0,
    elapsedTime: '',
    isComplete: false
  });

  // 获取统计数据
  const fetchStats = async () => {
    isLoading = true;
    try {
      // 调用API获取视频详情统计数据
      const response = await getVideoDetailsStats();
      if (response.data.status === 'success') {
        // 确保数据结构完整
        const data = response.data.data || {};
        stats = {
          totalHistoryVideos: data.total_videos || 0,
          existingVideosCount: data.videos_with_details || 0,
          invalidVideosCount: data.invalid_videos_count ?? 0,
          pendingVideosCount: data.pending_videos_count ?? data.videos_without_details ?? 0,
          completionPercentage: data.completion_percentage ?? 0,
          errorTypeStats: data.invalid_error_type_stats || {},
          pendingVideos: data.pending_videos || []
        };
      } else {
        throw new Error(response.data.message || '获取统计数据失败');
      }
    } catch (error) {
      console.error('获取视频详情统计失败:', error);
      showNotify({
        type: 'danger',
        message: error.message || '获取统计数据失败'
      });
    } finally {
      isLoading = false;
    }
  };

  // 开始获取视频详情
  const startFetchingDetails = async () => {
    try {
      // 调用API启动获取流程，设置maxVideos=0表示获取全部
      const response = await fetchVideoDetails({
        max_videos: 0, // 获取全部视频
        specific_videos: '',
        use_sessdata: useSessdata // 传递是否使用SESSDATA的选项
      });

      if (response.data.status === 'success') {
        isFetching = true;

        // 初始化进度对象
        const data = response.data.data || {};
        progress = {
          isProcessing: data.is_processing || true,
          totalVideos: data.total_videos || 0,
          processedVideos: data.processed_videos || 0,
          successCount: data.success_count || 0,
          failedCount: data.failed_count || 0,
          errorVideos: data.error_videos || [],
          skippedInvalidCount: data.skipped_invalid_count || 0,
          progressPercentage: data.progress_percentage || 0,
          elapsedTime:
            typeof data.elapsed_time === 'number' ? `${data.elapsed_time.toFixed(2)}秒` : '0.00秒',
          isComplete: false
        };

        // 启动进度监听
        startProgressStream();

        showNotify({
          type: 'success',
          message: '已开始获取视频详情'
        });
      } else {
        throw new Error(response.data.message || '启动获取失败');
      }
    } catch (error) {
      console.error('启动视频详情获取失败:', error);
      showNotify({
        type: 'danger',
        message: error.message || '启动获取失败'
      });
    }
  };

  // 停止获取
  const stopFetching = async () => {
    try {
      const response = await stopVideoDetailsFetch();
      if (response.data.status === 'success') {
        // 立即重置前端状态
        closeProgressStream();
        isFetching = false;

        // 重置进度状态到初始状态
        progress = {
          isProcessing: false,
          totalVideos: 0,
          processedVideos: 0,
          successCount: 0,
          failedCount: 0,
          errorVideos: [],
          skippedInvalidCount: 0,
          progressPercentage: 0,
          elapsedTime: '',
          isComplete: false
        };

        showNotify({
          type: 'success',
          message: '任务已停止'
        });

        // 刷新统计数据
        fetchStats();
      } else {
        throw new Error(response.data.message || '停止失败');
      }
    } catch (error) {
      console.error('停止视频详情获取失败:', error);
      showNotify({
        type: 'danger',
        message: error.message || '停止失败'
      });
    }
  };

  // 完成获取
  const completeFetching = () => {
    closeProgressStream();
    isFetching = false;

    showNotify({
      type: 'success',
      message: `视频详情获取完成! 成功: ${progress.successCount}, 失败: ${progress.failedCount}`
    });

    // 刷新统计数据
    fetchStats();
  };

  // 开始流式获取进度
  const startProgressStream = () => {
    // 关闭可能存在的连接
    closeProgressStream();

    try {
      console.log('开始获取视频详情进度流');
      // 使用接口文档中的更新间隔参数
      progressSource = createVideoDetailsProgressSSE({ update_interval: 0.2 });

      // 连接建立
      progressSource.onopen = () => {
        console.log('视频详情进度流连接已建立');
      };

      // 接收消息
      progressSource.onmessage = (event) => {
        try {
          const data = JSON.parse(event.data);
          console.log('收到进度更新:', data);

          // 更新进度，映射API文档中的字段
          progress = {
            isProcessing: data.is_processing,
            isComplete: data.is_complete,
            isStopped: data.is_stopped,
            totalVideos: data.total_videos,
            processedVideos: data.processed_videos,
            successCount: data.success_count,
            failedCount: data.failed_count,
            errorVideos: data.error_videos || [],
            skippedInvalidCount: data.skipped_invalid_count || 0,
            progressPercentage: data.progress_percentage,
            elapsedTime:
              typeof data.elapsed_time === 'number' ? `${data.elapsed_time.toFixed(2)}秒` : '0.00秒'
          };

          // 处理完成
          if (data.is_complete) {
            console.log('视频详情获取完成');
            showNotify({
              type: 'success',
              message: '视频详情获取任务已完成'
            });
          }
        } catch (error) {
          console.error('解析进度数据失败:', error);
        }
      };

      // 错误处理
      progressSource.onerror = (event) => {
        closeProgressStream();

        // 如果任务已完成或已停止，不显示错误
        if (progress.isComplete || progress.isStopped) {
          return;
        }

        console.error('视频详情进度流错误:', event);

        // 如果正在获取中，显示错误消息
        if (isFetching) {
          showNotify({
            type: 'warning',
            message: '进度更新连接已断开'
          });
        }
      };
    } catch (error) {
      console.error('创建进度流失败:', error);
      showNotify({
        type: 'danger',
        message: '无法获取实时进度'
      });
    }
  };

  // 关闭SSE连接
  const closeProgressStream = () => {
    if (progressSource) {
      console.log('关闭视频详情进度流');
      progressSource.close();
      progressSource = null;
    }
  };

  // 组件挂载时获取统计数据
  onMount(() => {
    fetchStats();
  });

  // 组件卸载时清理资源
  onDestroy(() => {
    closeProgressStream();
  });
</script>

<div class="rounded-lg border border-gray-200 bg-white p-6 dark:border-gray-700 dark:bg-gray-800">
  <div class="mb-6 flex flex-col space-y-4 sm:flex-row sm:space-y-0 sm:space-x-4">
    <div class="flex space-x-4">
      <button
        class="rounded-md border border-accent/20 bg-accent px-4 py-2 text-white transition-all duration-200 hover:bg-accent/90 disabled:cursor-not-allowed disabled:opacity-50"
        disabled={stats.pendingVideosCount === 0 || isFetching}
        onclick={(e, ...rest) => {
          startFetchingDetails(e, ...rest);
        }}
      >
        <div class="flex items-center space-x-2">
          {#if isFetching}
            <svg
              class="h-5 w-5 animate-spin"
              xmlns="http://www.w3.org/2000/svg"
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
            </svg>
          {:else}
            <svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="2"
                d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-4l-4 4m0 0l-4-4m4 4V4"
              ></path>
            </svg>
          {/if}<span>
            {isFetching
              ? '获取中...'
              : stats.pendingVideosCount === 0
                ? '无需获取'
                : '获取视频详情'}
          </span>
        </div>
      </button>{#if isFetching && progress.isProcessing && !progress.isComplete}
        <button
          class="rounded-md border border-red-600/20 bg-red-600 px-4 py-2 text-white transition-all duration-200 hover:bg-red-700"
          onclick={(e, ...rest) => {
            stopFetching(e, ...rest);
          }}
        >
          <div class="flex items-center space-x-2">
            <svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="2"
                d="M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
              ></path><path
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="2"
                d="M9 10h6v4H9z"
              ></path>
            </svg><span>停止获取</span>
          </div>
        </button>
      {/if}
    </div>
    <div
      class="flex items-center space-x-2 rounded-md border border-gray-200 bg-white/50 px-4 py-2 backdrop-blur-sm dark:border-gray-700 dark:bg-gray-800/50"
    >
      <input
        class="h-4 w-4 rounded border-gray-300 bg-gray-100 text-accent focus:ring-accent dark:border-gray-600 dark:bg-gray-700"
        id="useSessdata"
        bind:checked={useSessdata}
        type="checkbox"
        disabled={stats.pendingVideosCount === 0 || isFetching}
      /><label class="text-sm text-gray-700 dark:text-gray-300" for="useSessdata">
        使用SESSDATA获取详情（对于公开视频可以不使用SESSDATA）
      </label>
    </div>
  </div>
  {#if isLoading}
    <div class="flex items-center justify-center py-12">
      <div class="h-16 w-16 animate-spin rounded-full border-b-2 border-accent"></div>
    </div>
  {/if}{#if !isLoading}
    <div class="mb-6 grid grid-cols-1 gap-4 md:grid-cols-4">
      <div
        class="flex flex-col rounded-lg border border-gray-200 bg-white p-4 dark:border-gray-700 dark:bg-gray-800"
      >
        <span class="text-sm text-gray-500 dark:text-gray-400">历史记录视频总数</span><span
          class="text-2xl font-bold text-gray-800 dark:text-gray-100"
        >
          {stats.totalHistoryVideos}
        </span>
      </div>
      <div
        class="flex flex-col rounded-lg border border-gray-200 bg-white p-4 dark:border-gray-700 dark:bg-gray-800"
      >
        <span class="text-sm text-gray-500">已获取详情</span><span
          class="text-2xl font-bold text-green-600"
        >
          {stats.existingVideosCount}
        </span>
      </div>
      <div
        class="flex flex-col rounded-lg border border-gray-200 bg-white p-4 dark:border-gray-700 dark:bg-gray-800"
      >
        <span class="text-sm text-gray-500">已知失效视频</span><span
          class="text-2xl font-bold text-orange-500"
        >
          {stats.invalidVideosCount}
        </span>
      </div>
      <div
        class="flex flex-col rounded-lg border border-gray-200 bg-white p-4 dark:border-gray-700 dark:bg-gray-800"
      >
        <span class="text-sm text-gray-500">待获取视频</span><span
          class={toClass(
            'text-2xl font-bold',
            stats.pendingVideosCount > 0 ? 'text-blue-600' : 'text-gray-400'
          )}
        >
          {stats.pendingVideosCount}
        </span>
      </div>
    </div>
  {/if}{#if isFetching && !isLoading}
    <div class="space-y-6">
      <div
        class="rounded-lg border border-gray-200 bg-white p-4 dark:border-gray-700 dark:bg-gray-800"
      >
        <div class="mb-4">
          <div class="mb-1 flex items-center justify-between text-sm">
            <span class="font-medium">
              处理进度: {progress.processedVideos || 0}/{progress.totalVideos || 0}
            </span><span>
              {progress.progressPercentage ? `${progress.progressPercentage.toFixed(1)}%` : '0%'}
            </span>
          </div>
          <div class="h-3 w-full overflow-hidden rounded-full bg-gray-200 dark:bg-gray-700">
            <div
              style={toStyle({ width: `${progress.progressPercentage || 0}%` })}
              class="h-full bg-accent transition-all duration-300"
            ></div>
          </div>
        </div>
      </div>
      <div class="grid grid-cols-2 gap-4 md:grid-cols-4">
        <div
          class="rounded-lg border border-gray-200 bg-white p-4 dark:border-gray-700 dark:bg-gray-800"
        >
          <div>
            <p class="text-sm font-medium text-gray-500 dark:text-gray-400">成功获取</p>
            <p class="text-2xl font-bold text-green-600">{progress.successCount || 0}</p>
          </div>
        </div>
        <div
          class="rounded-lg border border-gray-200 bg-white p-4 dark:border-gray-700 dark:bg-gray-800"
        >
          <div>
            <p class="text-sm font-medium text-gray-500 dark:text-gray-400">获取失败</p>
            <p class="text-2xl font-bold text-red-600">{progress.failedCount || 0}</p>
          </div>
        </div>
        <div
          class="rounded-lg border border-gray-200 bg-white p-4 dark:border-gray-700 dark:bg-gray-800"
        >
          <div>
            <p class="text-sm font-medium text-gray-500 dark:text-gray-400">跳过失效</p>
            <p class="text-2xl font-bold text-yellow-600">{progress.skippedInvalidCount || 0}</p>
          </div>
        </div>
        <div
          class="rounded-lg border border-gray-200 bg-white p-4 dark:border-gray-700 dark:bg-gray-800"
        >
          <div>
            <p class="text-sm font-medium text-gray-500 dark:text-gray-400">已用时间</p>
            <p class="text-2xl font-bold text-blue-600">{progress.elapsedTime || '0秒'}</p>
          </div>
        </div>
      </div>
      {#if progress.errorVideos && progress.errorVideos.length > 0}
        <div
          class="rounded-lg border border-gray-200 bg-white p-4 dark:border-gray-700 dark:bg-gray-800"
        >
          <div class="mb-2 flex items-center text-sm font-medium text-red-600">
            <svg
              class="mr-1 h-5 w-5"
              xmlns="http://www.w3.org/2000/svg"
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
            </svg> 获取失败的视频:
          </div>
          <div
            class="max-h-[120px] overflow-y-auto rounded border border-gray-200 bg-gray-50 p-2 text-xs text-gray-700 dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300"
          >
            {#each progress.errorVideos as bvid, index (index)}
              <div class="mb-1">{bvid}</div>
            {/each}
          </div>
        </div>
      {/if}{#if progress.isComplete}
        <div class="flex justify-end">
          <button
            class="inline-flex items-center rounded-md bg-green-600 px-4 py-2 font-medium text-white hover:bg-green-700"
            onclick={(e, ...rest) => {
              completeFetching(e, ...rest);
            }}
          >
            <svg
              class="mr-2 h-5 w-5"
              xmlns="http://www.w3.org/2000/svg"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
            >
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="2"
                d="M5 13l4 4L19 7"
              ></path>
            </svg> 完成
          </button>
        </div>
      {/if}
    </div>
  {/if}
</div>

<style>
  .animate-pulse {
    animation: pulse 2s cubic-bezier(0.4, 0, 0.6, 1) infinite;
  }

  @keyframes pulse {
    0%,
    100% {
      opacity: 1;
    }
    50% {
      opacity: 0.7;
    }
  }
</style>
