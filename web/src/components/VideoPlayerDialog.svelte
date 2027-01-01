<script>
  import { onDestroy, onMount, tick, untrack } from 'svelte';
  import { getVideoStream } from '~/utils/api';
  import ArtPlayerWithDanmaku from './ArtPlayerWithDanmaku.svelte';
  let { show = false, videoPath = '', onUpdateShow = undefined } = $props();

  // 播放器引用
  let artPlayerRef = $state.raw(null);
  let _isLoading = $state(false);
  let activeVideo = $state(false);
  let videoSrc = $state('');
  // 实际加载到的弹幕条数，由播放器组件回报
  let danmakuCount = $state(0);

  // 错误状态
  let error = $state(false);
  let errorMessage = $state('');

  // 获取文件名
  const getFileName = (path) => {
    if (!path) return '未知文件';
    return path.split('\\').pop().split('/').pop() || '未知文件';
  };

  // 销毁播放器
  const destroyPlayer = () => {
    if (artPlayerRef && artPlayerRef.player) {
      artPlayerRef.player.destroy();
    }

    // 重置变量
    videoSrc = '';
    danmakuCount = 0;
    activeVideo = false;
  };

  // 关闭对话框
  const handleClose = () => {
    // 销毁播放器
    destroyPlayer();

    // 重置错误状态
    error = false;
    errorMessage = '';
    _isLoading = false;

    // 通知父组件关闭对话框
    onUpdateShow?.(false);
  };

  // 加载视频
  const loadVideo = () => {
    if (!videoPath) return;

    // 确保之前的播放器已被销毁
    destroyPlayer();

    // 弹幕 sidecar 由后端按视频路径解析，这里只传视频路径
    videoSrc = getVideoStream(videoPath);

    // 激活视频元素
    void tick().then(() => {
      activeVideo = true;
    });
  };

  // 监听show变化
  const watch0Source = () => show;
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
        if (newVal) {
          // 对话框打开时加载视频
          loadVideo();
        } else {
          // 对话框关闭时销毁播放器
          destroyPlayer();
        }
      })(watch0Next)
    );
  });

  // 监听videoPath变化
  const watch1Source = () => videoPath;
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
      ((newVal) => {
        if (show && newVal) {
          // 如果对话框已打开并且视频路径变化，重新加载视频
          loadVideo();
        }
      })(watch1Next)
    );
  });

  // 组件挂载时初始化
  onMount(() => {
    if (show && videoPath) {
      loadVideo();
    }
  });

  // 组件卸载时清理资源
  onDestroy(() => {
    destroyPlayer();
  });
</script>

{#if show}
  <div class="fixed inset-0 z-[9999] flex items-center justify-center">
    <div
      class="fixed inset-0 bg-black/80 backdrop-blur-sm"
      onclick={(e, ...rest) => {
        handleClose(e, ...rest);
      }}
    ></div>
    <div
      class="relative z-10 max-h-[90vh] w-[90%] max-w-4xl overflow-hidden rounded-lg bg-black shadow-xl"
    >
      <button
        class="absolute top-4 right-4 z-20 rounded-full bg-black/40 p-2 text-white/70 hover:text-white"
        onclick={(e, ...rest) => {
          handleClose(e, ...rest);
        }}
      >
        <svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path
            stroke-linecap="round"
            stroke-linejoin="round"
            stroke-width="2"
            d="M6 18L18 6M6 6l12 12"
          ></path>
        </svg>
      </button>
      <div
        class="absolute top-0 right-0 left-0 z-10 bg-gradient-to-b from-black/80 to-transparent p-4"
      >
        <h3 class="truncate text-lg font-medium text-white">{getFileName(videoPath)}</h3>
        {#if danmakuCount > 0}
          <div class="mt-1 flex items-center text-xs text-green-400">
            <svg class="mr-1 h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="2"
                d="M5 13l4 4L19 7"
              ></path>
            </svg><span>已加载弹幕</span>
          </div>
        {/if}
      </div>
      <div class="relative aspect-video h-full max-h-[80vh] w-full">
        <div style:display={activeVideo ? undefined : 'none'} class="h-full w-full">
          {#if activeVideo}
            <ArtPlayerWithDanmaku
              bind:this={artPlayerRef}
              {videoSrc}
              danmakuFilePath={videoPath}
              title={getFileName(videoPath)}
              autoplay={true}
              width="'100%'"
              height="'100%'"
              onDanmakuLoaded={(e) => {
                danmakuCount = e;
              }}
            />
          {/if}
        </div>
      </div>
      {#if error}
        <div class="absolute inset-0 flex items-center justify-center bg-black/90">
          <div class="p-6 text-center">
            <svg
              class="mx-auto mb-4 h-16 w-16 text-red-500"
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
            <h3 class="mb-2 text-xl font-medium text-white">视频播放失败</h3>
            <p class="mb-4 text-white/70">{errorMessage}</p>
            <button
              class="rounded-md bg-accent px-4 py-2 text-white transition-colors hover:bg-accent/90"
              onclick={(e, ...rest) => {
                handleClose(e, ...rest);
              }}
            >
              关闭
            </button>
          </div>
        </div>
      {/if}
    </div>
  </div>
{/if}

<style>
  /* 当对话框显示时禁用页面滚动 */
  :global(body) {
    overflow: hidden;
  }

  .animate-spin {
    animation: spin 1s linear infinite;
  }

  @keyframes spin {
    from {
      transform: rotate(0deg);
    }
    to {
      transform: rotate(360deg);
    }
  }
</style>
