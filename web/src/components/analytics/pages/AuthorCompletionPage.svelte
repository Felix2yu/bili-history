<script>
  import { toStyle } from '~/utils/dom';
  import { escapeHtml } from '~/utils/escapeHtml';

  let { viewingData } = $props();

  // 最喜欢的UP主数据
  let topFavoriteAuthors = $derived.by(() => {
    if (!viewingData?.completion_rates?.most_valuable_authors) return [];
    return Object.entries(viewingData.completion_rates.most_valuable_authors)
      .sort((a, b) => b[1].comprehensive_score - a[1].comprehensive_score)
      .slice(0, 8)
      .map(([name, stats]) => ({
        name,
        mid: stats.author_mid,
        score: stats.comprehensive_score,
        completion: stats.average_completion_rate?.toFixed(1) || '0',
        videos: stats.video_count,
        loyalty: stats.loyalty_score
      }));
  });

  let topScore = $derived.by(() => {
    if (!topFavoriteAuthors.length) return 1;
    return topFavoriteAuthors[0].score;
  });

  // 观看最多的UP主数据
  let topWatchedAuthors = $derived.by(() => {
    if (!viewingData?.completion_rates?.most_watched_authors) return [];
    return Object.entries(viewingData.completion_rates.most_watched_authors)
      .sort((a, b) => b[1].video_count - a[1].video_count)
      .slice(0, 8)
      .map(([name, stats]) => ({
        name,
        mid: stats.author_mid,
        videos: stats.video_count,
        completion: stats.average_completion_rate?.toFixed(1) || '0',
        fullyWatched: stats.fully_watched
      }));
  });

  let topVideoCount = $derived.by(() => {
    if (!topWatchedAuthors.length) return 1;
    return topWatchedAuthors[0].videos;
  });

  const handleAuthorClick = (mid) => {
    if (mid) window.open(`https://space.bilibili.com/${mid}`, '_blank');
  };

  const formatInsightText = (text) => {
    if (!text) return '';
    return escapeHtml(text).replace(/(\d+(\.\d+)?)/g, '<span class="text-accent">$1</span>');
  };
</script>

{#if viewingData}
  <div class="space-y-4">
    <div class="mx-auto w-full max-w-7xl px-2 py-4">
      <div class="space-y-4">
        <h3 class="text-center text-3xl font-bold text-accent">UP主完成率分析</h3>
        <div class="mb-2 space-y-1 px-4 text-center text-sm text-gray-800 dark:text-gray-200">
          {#if viewingData?.insights?.most_valuable_author}
            <div>{@html formatInsightText(viewingData.insights.most_valuable_author)}</div>
          {/if}{#if viewingData?.insights?.highest_completion_author}
            <div>{@html formatInsightText(viewingData.insights.highest_completion_author)}</div>
          {/if}{#if viewingData?.insights?.potential_discovery}
            <div>{@html formatInsightText(viewingData.insights.potential_discovery)}</div>
          {/if}{#if viewingData?.insights?.viewing_behavior_summary}
            <div>{@html formatInsightText(viewingData.insights.viewing_behavior_summary)}</div>
          {/if}
        </div>
        <div class="grid grid-cols-1 gap-3 lg:grid-cols-2">
          <div
            class="rounded-xl border border-gray-300/50 bg-white/50 p-4 backdrop-blur-sm dark:border-gray-500/50 dark:bg-white/5"
          >
            <h4 class="mb-3 text-center text-base font-bold text-accent">最喜欢的UP主</h4>
            <div class="space-y-2">
              {#each topFavoriteAuthors as item, index (item.name)}
                <div class="flex items-center gap-2">
                  <span class="w-4 flex-shrink-0 text-right text-xs text-gray-400">
                    {index + 1}
                  </span>
                  <div class="min-w-0 flex-1">
                    <div class="mb-0.5 flex items-center justify-between">
                      <span
                        class="cursor-pointer truncate text-sm text-gray-700 hover:text-accent dark:text-gray-300"
                        onclick={(_e) => {
                          handleAuthorClick(item.mid);
                        }}
                      >
                        {item.name}
                      </span><span
                        class="ml-2 flex-shrink-0 text-xs text-gray-500 dark:text-gray-400"
                      >
                        {item.score.toFixed(1)}分
                      </span>
                    </div>
                    <div class="h-1.5 overflow-hidden rounded-full bg-gray-100 dark:bg-gray-700">
                      <div
                        style={toStyle({ width: `${(item.score / topScore) * 100}%` })}
                        class="h-full rounded-full bg-accent"
                      ></div>
                    </div>
                    <div class="mt-0.5 flex gap-3 text-[0.625rem] text-gray-400 dark:text-gray-500">
                      <span>完播 {item.completion}%</span><span>视频 {item.videos}个</span><span>
                        喜爱 {item.loyalty.toFixed(0)}
                      </span>
                    </div>
                  </div>
                </div>
              {/each}{#if !topFavoriteAuthors.length}
                <div class="py-4 text-center text-sm text-gray-400 dark:text-gray-500">
                  暂无数据
                </div>
              {/if}
            </div>
          </div>
          <div
            class="rounded-xl border border-gray-300/50 bg-white/50 p-4 backdrop-blur-sm dark:border-gray-500/50 dark:bg-white/5"
          >
            <h4 class="mb-3 text-center text-base font-bold text-accent">观看最多的UP主</h4>
            <div class="space-y-2">
              {#each topWatchedAuthors as item, index (item.name)}
                <div class="flex items-center gap-2">
                  <span class="w-4 flex-shrink-0 text-right text-xs text-gray-400">
                    {index + 1}
                  </span>
                  <div class="min-w-0 flex-1">
                    <div class="mb-0.5 flex items-center justify-between">
                      <span
                        class="cursor-pointer truncate text-sm text-gray-700 hover:text-accent dark:text-gray-300"
                        onclick={(_e) => {
                          handleAuthorClick(item.mid);
                        }}
                      >
                        {item.name}
                      </span><span
                        class="ml-2 flex-shrink-0 text-xs text-gray-500 dark:text-gray-400"
                      >
                        {item.videos}个视频
                      </span>
                    </div>
                    <div class="h-1.5 overflow-hidden rounded-full bg-gray-100 dark:bg-gray-700">
                      <div
                        style={toStyle({ width: `${(item.videos / topVideoCount) * 100}%` })}
                        class="h-full rounded-full bg-blue-500"
                      ></div>
                    </div>
                    <div class="mt-0.5 flex gap-3 text-[0.625rem] text-gray-400 dark:text-gray-500">
                      <span>完播 {item.completion}%</span><span>
                        完整观看 {item.fullyWatched}个
                      </span>
                    </div>
                  </div>
                </div>
              {/each}{#if !topWatchedAuthors.length}
                <div class="py-4 text-center text-sm text-gray-400 dark:text-gray-500">
                  暂无数据
                </div>
              {/if}
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
{/if}
