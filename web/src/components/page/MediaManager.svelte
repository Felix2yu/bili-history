<script>
  import { onMount, untrack } from 'svelte';
  import Images from './Images.svelte';
  import Downloads from './Downloads.svelte';
  import VideoDetailsManager from './VideoDetailsManager.svelte';
  import DynamicDownloader from './DynamicDownloader.svelte';
  import { toClass } from '~/utils/dom';
  import { page } from '$app/state';
  // 当前激活的标签
  let activeTab = $state('videos');

  // 监听路由变化以更新激活的标签
  const watch0Source = () => page.url.searchParams.get('tab');
  let watch0Prev;
  let watch0Ready = false;
  $effect(() => {
    const watch0Next = watch0Source();
    if (!watch0Ready) {
      watch0Ready = true;
      watch0Prev = watch0Next;
      untrack(() =>
        ((tab) => {
          if (tab && ['images', 'videos', 'details', 'dynamic'].includes(tab)) {
            activeTab = tab;
          }
        })(watch0Next)
      );
      return;
    }
    if (Object.is(watch0Next, watch0Prev)) return;
    watch0Prev = watch0Next;
    untrack(() =>
      ((tab) => {
        if (tab && ['images', 'videos', 'details', 'dynamic'].includes(tab)) {
          activeTab = tab;
        }
      })(watch0Next)
    );
  });

  // 组件挂载时根据URL初始化标签
  onMount(() => {
    const tab = page.url.searchParams.get('tab');
    if (tab && ['images', 'videos', 'remarks', 'comments', 'details', 'dynamic'].includes(tab)) {
      activeTab = tab;
    }
  });
</script>

<div class="min-h-screen bg-gray-50/30 dark:bg-gray-900">
  <div class="py-6">
    <div class="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
      <div class="glass-card overflow-hidden">
        <div class="px-3 py-2">
          <nav class="flex gap-1 overflow-x-auto" aria-label="媒体管理选项卡">
            <button
              class={toClass(
                'flex items-center gap-2 rounded-xl px-3 py-2 text-sm font-medium whitespace-nowrap transition-all duration-200',
                activeTab === 'videos'
                  ? 'bg-accent/10 text-accent'
                  : 'text-gray-500 hover:bg-white/10 hover:text-gray-700 dark:text-gray-400 dark:hover:bg-white/5 dark:hover:text-gray-300'
              )}
              onclick={(_e) => {
                activeTab = 'videos';
              }}
            >
              <svg
                class="h-4 w-4"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
                stroke-width="1.8"
              >
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  d="M15 10l4.553-2.276A1 1 0 0121 8.618v6.764a1 1 0 01-1.447.894L15 14M5 18h8a2 2 0 002-2V8a2 2 0 00-2-2H5a2 2 0 00-2 2v8a2 2 0 002 2z"
                ></path>
              </svg><span>视频管理</span>
            </button><button
              class={toClass(
                'flex items-center gap-2 rounded-xl px-3 py-2 text-sm font-medium whitespace-nowrap transition-all duration-200',
                activeTab === 'dynamic'
                  ? 'bg-accent/10 text-accent'
                  : 'text-gray-500 hover:bg-white/10 hover:text-gray-700 dark:text-gray-400 dark:hover:bg-white/5 dark:hover:text-gray-300'
              )}
              onclick={(_e) => {
                activeTab = 'dynamic';
              }}
            >
              <svg
                class="h-4 w-4"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
                stroke-width="1.8"
              >
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-4l-4 4m0 0l-4-4m4 4V4"
                ></path>
              </svg><span>动态下载</span>
            </button><button
              class={toClass(
                'flex items-center gap-2 rounded-xl px-3 py-2 text-sm font-medium whitespace-nowrap transition-all duration-200',
                activeTab === 'images'
                  ? 'bg-accent/10 text-accent'
                  : 'text-gray-500 hover:bg-white/10 hover:text-gray-700 dark:text-gray-400 dark:hover:bg-white/5 dark:hover:text-gray-300'
              )}
              onclick={(_e) => {
                activeTab = 'images';
              }}
            >
              <svg
                class="h-4 w-4"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
                stroke-width="1.8"
              >
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  d="M4 16l4.586-4.586a2 2 0 012.828 0L16 16m-2-2l1.586-1.586a2 2 0 012.828 0L20 14m-6-6h.01M6 20h12a2 2 0 002-2V6a2 2 0 00-2-2H6a2 2 0 00-2 2v12a2 2 0 002 2z"
                ></path>
              </svg><span>图片管理</span>
            </button><button
              class={toClass(
                'flex items-center gap-2 rounded-xl px-3 py-2 text-sm font-medium whitespace-nowrap transition-all duration-200',
                activeTab === 'details'
                  ? 'bg-accent/10 text-accent'
                  : 'text-gray-500 hover:bg-white/10 hover:text-gray-700 dark:text-gray-400 dark:hover:bg-white/5 dark:hover:text-gray-300'
              )}
              onclick={(_e) => {
                activeTab = 'details';
              }}
            >
              <svg
                class="h-4 w-4"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
                stroke-width="1.8"
              >
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
                ></path>
              </svg><span>视频详情</span>
            </button>
          </nav>
        </div>
        <div class="p-5 transition-all duration-300">
          {#if activeTab === 'dynamic'}
            <div class="animate-fadeIn"><DynamicDownloader /></div>
          {/if}{#if activeTab === 'images'}
            <div class="animate-fadeIn"><Images /></div>
          {/if}{#if activeTab === 'videos'}
            <div class="animate-fadeIn">
              <div
                class="mb-4 flex h-9 items-center justify-center rounded-md border border-accent/20 bg-accent/5 px-3 py-0 dark:border-accent/30 dark:bg-pink-900/20"
              >
                <a
                  class="mr-1.5 flex items-center transition-opacity hover:opacity-80"
                  href="https://github.com/zhw2590582/ArtPlayer"
                  target="_blank"
                  rel="noopener noreferrer"
                >
                  <img
                    class="mr-1.5 h-3.5"
                    src="https://artplayer.org/document/logo.png"
                    alt="ArtPlayer Logo"
                  />
                </a><span class="text-xs text-gray-700 dark:text-gray-300">
                  视频播放通过 <a
                    class="font-medium text-accent hover:underline"
                    href="https://github.com/zhw2590582/ArtPlayer"
                    target="_blank"
                    rel="noopener noreferrer"
                  >
                    ArtPlayer
                  </a> 项目实现，感谢ArtPlayer团队的开源贡献
                </span>
              </div>
              <Downloads />
            </div>
          {/if}{#if activeTab === 'details'}
            <div class="animate-fadeIn"><VideoDetailsManager /></div>
          {/if}
        </div>
      </div>
    </div>
  </div>
</div>

<style>
  .animate-fadeIn {
    animation: fadeIn 0.3s ease-in-out;
  }

  @keyframes fadeIn {
    from {
      opacity: 0;
    }
    to {
      opacity: 1;
    }
  }
</style>
