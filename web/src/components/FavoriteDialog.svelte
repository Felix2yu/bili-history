<script>
  import { onMount, untrack } from 'svelte';
  import VantDialog from '~/lib/VantDialog.svelte';
  import {
    getCreatedFavoriteFolders,
    getLocalFavoriteFolders,
    favoriteResource,
    batchFavoriteResource,
    localBatchFavoriteResource
  } from '~/utils/api';
  import { showNotify } from '~/lib/vant-shim.svelte';
  import LoginDialog from './LoginDialog.svelte';
  let {
    modelValue = false,
    videoInfo = {},
    onUpdateModelValue = undefined,
    onFavoriteDone = undefined
  } = $props();

  // 对话框状态
  const __get_visible = () => modelValue;
  const __set_visible = (val) => onUpdateModelValue?.(val);
  let visible = $derived.by(__get_visible);

  // 组件数据
  let loading = $state(false);
  let favorites = $state([]);
  let selectedFolders = $state([]);
  let showLoginDialog = $state(false);
  let _isLoggedIn = $state(false);

  // 对话框文本
  let title = $derived('选择收藏夹');
  let confirmText = $derived('确认收藏');
  let cancelText = $derived('取消');

  // 加载收藏夹列表
  const loadFavorites = async () => {
    loading = true;
    try {
      // 优先读本地
      let response = await getLocalFavoriteFolders({ page: 1, size: 100 });
      // 本地没有数据时，从B站在线获取
      if (
        !response ||
        response.data.status !== 'success' ||
        !response.data.data.list ||
        response.data.data.list.length === 0
      ) {
        response = await getCreatedFavoriteFolders();
      }
      if (response.data.status === 'success') {
        favorites = response.data.data.list || [];
        _isLoggedIn = true;
      } else {
        _isLoggedIn = false;
        favorites = [];
      }
    } catch (error) {
      console.error('获取收藏夹列表失败:', error);
      showNotify({ type: 'danger', message: '获取收藏夹列表失败' });
    } finally {
      loading = false;
    }
  };

  // 处理确认按钮
  const handleConfirm = async () => {
    if (selectedFolders.length === 0) {
      showNotify({ type: 'warning', message: '请至少选择一个收藏夹' });
      return;
    }

    loading = true;
    try {
      let response;

      // 判断是批量收藏还是单个收藏
      if (videoInfo.isBatch && videoInfo.batchIds) {
        // 批量收藏
        const requestParams = {
          rids: videoInfo.batchIds,
          add_media_ids: selectedFolders.join(',')
        };

        // 先远程操作，然后本地同步
        response = await batchFavoriteResource(requestParams);

        // 成功后进行本地同步（不展示给用户）
        if (response.data.status === 'success') {
          try {
            await localBatchFavoriteResource({
              rids: videoInfo.batchIds,
              add_media_ids: selectedFolders.join(','),
              operation_type: 'local' // 只在本地操作，不需要再同步远程
            });
          } catch (syncError) {
            console.error('本地同步失败，但不影响用户体验:', syncError);
          }

          showNotify({ type: 'success', message: `成功收藏${videoInfo.selectedCount}个视频` });

          onFavoriteDone?.({
            success: true,
            videoInfo: videoInfo,
            folders: selectedFolders,
            isBatch: true
          });

          __set_visible(false);
        } else {
          throw new Error(response.data.message || '批量收藏失败');
        }
      } else {
        // 单个视频收藏
        // 获取视频ID，适配不同的属性名（aid/avid/oid/id）
        const videoId = videoInfo?.aid || videoInfo?.avid || videoInfo?.oid || videoInfo?.id;

        if (!videoInfo || videoId == null || videoId === 0) {
          showNotify({ type: 'warning', message: '视频信息不完整，无法收藏' });
          return;
        }

        // 先远程操作
        response = await favoriteResource({
          rid: videoId,
          add_media_ids: selectedFolders.join(',')
        });

        if (response.data.status === 'success') {
          // 成功后进行本地同步（不展示给用户）
          try {
            await localBatchFavoriteResource({
              rids: videoId.toString(),
              add_media_ids: selectedFolders.join(','),
              operation_type: 'local' // 只在本地操作，不需要再同步远程
            });
          } catch (syncError) {
            console.error('本地同步失败，但不影响用户体验:', syncError);
          }

          showNotify({ type: 'success', message: '收藏成功' });

          onFavoriteDone?.({
            success: true,
            videoInfo: videoInfo,
            folders: selectedFolders
          });

          __set_visible(false);
        } else {
          throw new Error(response.data.message || '收藏失败');
        }
      }
    } catch (error) {
      console.error('收藏视频失败:', error);
      showNotify({ type: 'danger', message: '收藏失败: ' + (error.message || '未知错误') });
    } finally {
      loading = false;
    }
  };

  // 处理取消按钮
  const handleCancel = () => {
    __set_visible(false);
  };

  // 打开登录对话框
  const openLoginDialog = () => {
    showLoginDialog = true;
  };

  // 登录成功回调
  const handleLoginSuccess = () => {
    showNotify({ type: 'success', message: '登录成功' });
    loadFavorites();
  };

  // 监听对话框显示状态变化
  const watch0Source = () => visible;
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
          selectedFolders = [];
          loadFavorites();
        }
      })(watch0Next)
    );
  });

  onMount(() => {
    if (visible) {
      loadFavorites();
    }
  });
</script>

<VantDialog
  class="favorite-dialog"
  show={visible}
  {title}
  width={350}
  showCancelButton={true}
  confirmButtonText={confirmText}
  cancelButtonText={cancelText}
  onUpdateShow={(v) => __set_visible(v)}
  onConfirm={(e, ...rest) => {
    handleConfirm(e, ...rest);
  }}
  onCancel={(e, ...rest) => {
    handleCancel(e, ...rest);
  }}
>
  <div class="bg-transparent p-5">
    {#if loading}
      <div class="flex justify-center py-4">
        <div class="inline-flex items-center">
          <svg class="mr-3 -ml-1 h-5 w-5 animate-spin text-accent" fill="none" viewBox="0 0 24 24">
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"
            ></circle><path
              class="opacity-75"
              fill="currentColor"
              d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
            ></path>
          </svg><span>加载中...</span>
        </div>
      </div>
    {:else if favorites.length === 0}
      <div class="py-4 text-center">
        <p class="text-gray-500 dark:text-gray-400">暂无收藏夹</p>
        <div class="mt-3">
          <button
            class="rounded-md bg-accent px-3 py-1.5 text-sm text-white transition-colors hover:bg-accent/90"
            onclick={(e, ...rest) => {
              openLoginDialog(e, ...rest);
            }}
          >
            登录账号
          </button>
        </div>
      </div>
    {:else}
      <div>
        {#if videoInfo}
          <div class="mb-3">
            <p class="truncate text-sm text-gray-700">
              {#if videoInfo.isBatch}
                <span>批量收藏：{videoInfo.selectedCount}个视频</span>
              {:else}
                <span>收藏视频：{videoInfo.title}</span>
              {/if}
            </p>
          </div>
        {/if}
        <div class="max-h-60 space-y-2 overflow-y-auto pr-2">
          {#each favorites as folder (folder.id)}
            <div
              class="flex items-center rounded-md p-2 transition-colors hover:bg-gray-100 dark:hover:bg-gray-700"
            >
              <input
                class="h-4 w-4 rounded border-gray-300 text-accent focus:ring-accent dark:border-gray-600"
                id={`folder-${folder.id}`}
                bind:group={selectedFolders}
                type="checkbox"
                value={folder.id}
              /><label class="ml-2 flex-1 cursor-pointer" for={`folder-${folder.id}`}>
                <div class="flex items-center">
                  <span class="text-sm font-medium text-gray-700 dark:text-gray-200">
                    {folder.title}
                  </span><span class="ml-1 text-xs text-gray-500 dark:text-gray-400">
                    ({folder.media_count})
                  </span>
                </div>
              </label>
            </div>
          {/each}
        </div>
      </div>
    {/if}
  </div>
</VantDialog><LoginDialog
  show={showLoginDialog}
  onUpdateShow={(v) => (showLoginDialog = v)}
  onLoginSuccess={(e, ...rest) => {
    handleLoginSuccess(e, ...rest);
  }}
/>

<style>
  .favorite-dialog {
    border-radius: 8px;
    overflow: hidden;
  }

  /* 对话框标题背景与分隔线（明暗主题） */
  .favorite-dialog :global(.van-dialog__header) {
    /* 与正文一致的标题背景（浅色） */
    background-color: #ffffff; /* white */
    border-bottom: 1px solid #e5e7eb; /* gray-200 */
    color: #111827; /* gray-900 */
  }
  .dark .favorite-dialog :global(.van-dialog__header) {
    /* 与正文一致的标题背景（深色） */
    background-color: #1f2937; /* gray-800 */
    border-bottom-color: #374151; /* gray-700 */
    color: #e5e7eb; /* gray-200 */
  }

  /* 对话框内容区域背景与正文一致（非标题部分） */
  .favorite-dialog :global(.van-dialog__content) {
    background-color: #ffffff; /* white */
  }
  .dark .favorite-dialog :global(.van-dialog__content) {
    background-color: #1f2937; /* gray-800 */
  }
</style>
