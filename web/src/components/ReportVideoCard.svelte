<script>
  import { onDestroy, onMount } from 'svelte';
  import { formatDuration, formatTimestamp, getBusinessType } from '~/utils/format';
  import { normalizeImageUrl } from '~/utils/imageUrl';
  import { toClass, toStyle } from '~/utils/dom';
  let { video } = $props();

  let cardRef = $state.raw(null);
  let imgLoaded = $state(false);
  let faceLoaded = $state(false);
  let observer = null;

  let completionRate = $derived.by(() => {
    if (video.duration <= 0) return 0;
    if (video.progress === -1) return 100;
    return Math.round((video.progress / video.duration) * 100);
  });

  let completionRateText = $derived.by(() => {
    if (video.progress === -1) return '看完';
    if (completionRate >= 90) return '看完';
    return `${completionRate}%`;
  });

  let coverUrl = $derived(normalizeImageUrl(video.cover));
  let authorFaceUrl = $derived(normalizeImageUrl(video.author_face));

  function getDeviceName(dt) {
    switch (dt) {
      case 1:
      case 3:
      case 5:
      case 7:
      case 33:
        return '手机';
      case 2:
        return '电脑';
      case 4:
      case 6:
        return '平板';
      default:
        return '其他';
    }
  }

  onMount(() => {
    observer = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          if (entry.isIntersecting) {
            imgLoaded = true;
            faceLoaded = true;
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
</script>

<div
  class="glass-card flex gap-3 p-3 transition-shadow duration-200 hover:shadow-md"
  bind:this={cardRef}
>
  <div
    class="relative aspect-video w-32 flex-shrink-0 overflow-hidden rounded-lg bg-gray-100 sm:w-40 dark:bg-gray-800"
  >
    {#if video.cover && imgLoaded}
      <img class="h-full w-full object-cover" src={coverUrl} alt={video.title} />
    {:else if !video.cover}
      <div class="flex h-full w-full items-center justify-center text-gray-400">
        <svg
          class="h-8 w-8"
          fill="none"
          viewBox="0 0 24 24"
          stroke="currentColor"
          stroke-width="1.5"
        >
          <path
            stroke-linecap="round"
            stroke-linejoin="round"
            d="M15.75 10.5l4.72-4.72a.75.75 0 011.28.53v11.38a.75.75 0 01-1.28.53l-4.72-4.72M4.5 18.75h9a2.25 2.25 0 002.25-2.25v-9a2.25 2.25 0 00-2.25-2.25h-9A2.25 2.25 0 002.25 7.5v9a2.25 2.25 0 002.25 2.25z"
          ></path>
        </svg>
      </div>
    {/if}
    <div
      class="absolute right-1 bottom-1 rounded bg-black/70 px-1.5 py-0.5 text-[0.625rem] text-white"
    >
      {formatDuration(video.duration)}
    </div>
  </div>
  <div class="flex min-w-0 flex-1 flex-col justify-between">
    <div>
      <h4 class="line-clamp-2 text-sm leading-snug font-medium text-gray-800 dark:text-gray-200">
        {video.title}
      </h4>
      <div class="mt-1.5 flex items-center gap-1.5">
        {#if video.author_face && faceLoaded}
          <img class="h-4 w-4 rounded-full object-cover" src={authorFaceUrl} />
        {/if}<span class="truncate text-xs text-gray-500 dark:text-gray-400">
          {video.author_name}
        </span>
      </div>
      <div class="mt-1.5 flex flex-wrap items-center gap-1.5">
        {#if video.main_category || video.tag_name}
          <span
            class="inline-flex items-center rounded bg-accent/10 px-1.5 py-0.5 text-[0.625rem] font-medium text-accent"
          >
            {video.main_category || video.tag_name}
          </span>
        {/if}<span class="text-[0.625rem] text-gray-400 dark:text-gray-500">
          {getDeviceName(video.dt)}
        </span><span class="text-[0.625rem] text-gray-400 dark:text-gray-500">
          {getBusinessType(video.business)}
        </span>
      </div>
    </div>
    <div class="mt-2 flex items-center justify-between">
      <div class="flex items-center gap-3 text-[0.6875rem] text-gray-400 dark:text-gray-500">
        <span>{formatTimestamp(video.view_at)}</span>
      </div>
      <div class="flex items-center gap-1.5">
        <div class="h-1.5 w-16 overflow-hidden rounded-full bg-gray-100 dark:bg-gray-700">
          <div
            style={toStyle({ width: `${Math.min(completionRate, 100)}%` })}
            class={toClass(
              'h-full rounded-full transition-all duration-300',
              completionRate >= 90
                ? 'bg-green-500'
                : completionRate >= 50
                  ? 'bg-accent'
                  : 'bg-gray-400'
            )}
          ></div>
        </div>
        <span class="text-[0.625rem] text-gray-400 dark:text-gray-500">{completionRateText}</span>
      </div>
    </div>
  </div>
</div>

<style>
  .glass-card {
    border-radius: 0.75rem;
    border: 1px solid rgb(229 231 235 / 0.5);
    background-color: rgb(255 255 255 / 0.8);
    box-shadow: 0 1px 2px 0 rgb(0 0 0 / 0.05);
    backdrop-filter: blur(4px);
  }

  :global(.dark) .glass-card {
    border-color: rgb(55 65 81 / 0.5);
    background-color: rgb(31 41 55 / 0.8);
  }

  .line-clamp-2 {
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }
</style>
