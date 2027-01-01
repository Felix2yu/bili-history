<script>
  import { toStyle } from '~/utils/dom';

  let { viewingData = null } = $props();

  let maxCategoryCount = $derived.by(() => {
    if (!viewingData?.category_dist?.length) return 1;
    return Math.max(...viewingData.category_dist.map((c) => c.count));
  });

  let maxDurationCount = $derived.by(() => {
    if (!viewingData?.duration_dist?.length) return 1;
    return Math.max(...viewingData.duration_dist.map((d) => d.count));
  });
</script>

<div class="space-y-6">
  <h3 class="text-center text-3xl font-bold text-accent">稍后再看分析</h3>
  {#if viewingData}
    <div class="text-center text-base text-gray-600 dark:text-gray-300">
      稍后再看列表中有 <span class="font-bold text-accent">{viewingData.total_count || 0}</span> 个视频
    </div>
  {/if}{#if viewingData}
    <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
      <div
        class="rounded-xl border border-gray-300/50 bg-white/50 p-4 backdrop-blur-sm dark:border-gray-500/50 dark:bg-white/5"
      >
        <h4 class="mb-3 text-lg font-bold text-accent">分类分布</h4>
        <div class="space-y-2">
          {#each viewingData.category_dist as cat, index (index)}
            <div
              class="flex items-center justify-between border-b border-gray-200/50 py-1.5 last:border-0 dark:border-gray-700/50"
            >
              <span class="text-sm text-gray-700 dark:text-gray-300">{cat.name}</span>
              <div class="flex items-center">
                <div
                  class="mr-2 h-2 w-24 overflow-hidden rounded-full bg-gray-200 dark:bg-gray-700"
                >
                  <div
                    style={toStyle({ width: `${(cat.count / maxCategoryCount) * 100}%` })}
                    class="h-full rounded-full bg-accent"
                  ></div>
                </div>
                <span class="text-sm font-medium text-accent">{cat.count}</span>
              </div>
            </div>
          {/each}{#if !viewingData.category_dist?.length}
            <div class="py-4 text-center text-sm text-gray-500 dark:text-gray-400">暂无数据</div>
          {/if}
        </div>
      </div>
      <div
        class="rounded-xl border border-gray-300/50 bg-white/50 p-4 backdrop-blur-sm dark:border-gray-500/50 dark:bg-white/5"
      >
        <h4 class="mb-3 text-lg font-bold text-accent">时长分布</h4>
        <div class="space-y-2">
          {#each viewingData.duration_dist as dur, index (index)}
            <div
              class="flex items-center justify-between border-b border-gray-200/50 py-1.5 last:border-0 dark:border-gray-700/50"
            >
              <span class="text-sm text-gray-700 dark:text-gray-300">{dur.range}</span>
              <div class="flex items-center">
                <div
                  class="mr-2 h-2 w-24 overflow-hidden rounded-full bg-gray-200 dark:bg-gray-700"
                >
                  <div
                    style={toStyle({ width: `${(dur.count / maxDurationCount) * 100}%` })}
                    class="h-full rounded-full bg-accent"
                  ></div>
                </div>
                <span class="text-sm font-medium text-accent">{dur.count}</span>
              </div>
            </div>
          {/each}{#if !viewingData.duration_dist?.length}
            <div class="py-4 text-center text-sm text-gray-500 dark:text-gray-400">暂无数据</div>
          {/if}
        </div>
      </div>
      <div
        class="rounded-xl border border-gray-300/50 bg-white/50 p-4 backdrop-blur-sm lg:col-span-2 dark:border-gray-500/50 dark:bg-white/5"
      >
        <h4 class="mb-3 text-lg font-bold text-accent">积灰最久的视频</h4>
        <div class="space-y-2">
          {#each viewingData.oldest_items as item, index (index)}
            <div
              class="flex items-center justify-between border-b border-gray-200/50 py-2 last:border-0 dark:border-gray-700/50"
            >
              <div class="flex min-w-0 flex-1 items-center">
                <span
                  class="mr-2 flex h-6 w-6 flex-shrink-0 items-center justify-center rounded-full bg-accent text-xs font-bold text-white"
                >
                  {index + 1}
                </span>
                <div class="min-w-0">
                  <div class="truncate text-sm text-gray-700 dark:text-gray-300">{item.title}</div>
                  <div class="text-xs text-gray-500 dark:text-gray-400">{item.owner_name}</div>
                </div>
              </div>
              <span class="ml-2 text-sm font-medium whitespace-nowrap text-accent">
                {item.days_ago}天前
              </span>
            </div>
          {/each}{#if !viewingData.oldest_items?.length}
            <div class="py-4 text-center text-sm text-gray-500 dark:text-gray-400">暂无数据</div>
          {/if}
        </div>
      </div>
    </div>
  {:else}
    <div class="py-8 text-center text-gray-500 dark:text-gray-400">加载中...</div>
  {/if}
</div>
