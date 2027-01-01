<script>
  import { onDestroy, onMount } from 'svelte';
  import { normalizeImageUrl } from '~/utils/imageUrl.js';
  import { formatDuration } from '~/utils/format';
  import { toClass, toStyle } from '~/utils/dom';
  let {
    video,
    selectMode = false,
    isSelected = false,
    showCategory = true,
    showOwner = true,
    showViews = true,
    showTime = true,
    showActions = true,
    durationKey = 'duration',
    categoryKey = 'tname',
    progress = null,
    totalDuration = null,
    timeField = 'add_at',
    timeFormat = 'date',
    cardStyle = 'default',
    titleKey: _titleKey = 'title',
    ownerKey = 'owner_name',
    ownerFaceKey = 'owner_face',
    coverKey = 'pic',
    viewsKey = 'view',
    coverTopLeft,
    coverTopRight,
    coverBottomLeft,
    coverBottomRight,
    actions,
    badges,
    title,
    metaTop,
    metaBottomLeft,
    metaBottomRight,
    onClick = undefined,
    onToggleSelect = undefined,
    onOwnerClick = undefined
  } = $props();

  let cardRef = $state.raw(null);
  let imgLoaded = $state(false);
  let observer = null;

  let imageUrl = $derived.by(() => {
    const cover = video[coverKey] || video.cover || video.pic || (video.covers && video.covers[0]);
    return normalizeImageUrl(cover);
  });
  const errorImageUrl =
    '/api/images/proxy?url=https%3A%2F%2Fi0.hdslb.com%2Fbfs%2Farchive%2Fc9e72655b7c9c9c68a30d3275313c501e68427d1.jpg';
  let ownerFaceUrl = $derived.by(() => {
    const face = video[ownerFaceKey] || video.author_face;
    return normalizeImageUrl(face);
  });
  const ownerErrorUrl = 'https://static.hdslb.com/images/member/noface.gif';

  let categoryName = $derived.by(() => {
    return video[categoryKey] || video.tag_name || video.tname || '';
  });

  let ownerName = $derived.by(() => {
    return video[ownerKey] || video.author_name || '';
  });

  let durationText = $derived.by(() => {
    const dur = video[durationKey];
    if (dur === undefined || dur === null) return '';
    if (progress !== undefined && progress !== null && totalDuration) {
      return `${formatDuration(progress)}/${formatDuration(totalDuration)}`;
    }
    return formatDuration(dur);
  });

  let progressWidth = $derived.by(() => {
    if (progress === undefined || progress === null || !totalDuration) return '0%';
    if (progress === -1) return '100%';
    if (totalDuration === 0) return '0%';
    return `${(progress / totalDuration) * 100}%`;
  });

  let viewsText = $derived.by(() => {
    const count = video[viewsKey];
    if (!count) return '0';
    if (count >= 10000) return (count / 10000).toFixed(1) + '万';
    return count.toString();
  });

  let timeText = $derived.by(() => {
    const timestamp = video[timeField];
    if (!timestamp) return '';
    if (timeFormat === 'date') {
      const date = new Date(timestamp * 1000);
      const pad = (n) => String(n).padStart(2, '0');
      return `${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
    }
    return '';
  });

  let cardClasses = $derived.by(() => {
    const base = cardStyle === 'glass' ? 'glass-card-hover' : 'bg-white/50 dark:bg-gray-800/50';

    if (selectMode) {
      return isSelected
        ? `${base} border-accent ring-1 ring-accent/40`
        : `${base} border-gray-200/50 dark:border-gray-700/50`;
    }
    return `${base} border-gray-200/50 dark:border-gray-700/50 hover:border-accent hover:shadow-sm`;
  });

  const handleClick = () => {
    if (selectMode) {
      onToggleSelect?.(video);
    } else {
      onClick?.(video);
    }
  };

  const handleOwnerClick = () => {
    onOwnerClick?.(video);
  };

  onMount(() => {
    observer = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          if (entry.isIntersecting) {
            imgLoaded = true;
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
  class={toClass(
    'group relative overflow-hidden rounded-md border transition-all duration-200',
    cardClasses
  )}
  bind:this={cardRef}
>
  {#if selectMode}
    <div class="absolute top-1.5 left-1.5 z-10">
      <input
        class="h-4 w-4 rounded border-gray-300 bg-white/90 text-accent focus:ring-accent"
        type="checkbox"
        checked={isSelected}
        onclick={(e) => {
          e.stopPropagation();
          onToggleSelect?.(video);
        }}
      />
    </div>
  {/if}
  <div
    class="group relative cursor-pointer overflow-hidden pb-[56.25%]"
    onclick={(e, ...rest) => {
      handleClick(e, ...rest);
    }}
  >
    {#if imgLoaded}
      <img
        class="absolute inset-0 h-full w-full bg-gray-200 object-cover transition-transform duration-300 group-hover:scale-105 dark:bg-gray-700"
        src={imageUrl}
        alt={video.title}
        onerror={(e) => {
          e.currentTarget.src = errorImageUrl;
        }}
      />
    {/if}{#if coverTopLeft}
      {@render coverTopLeft({ video: video })}
    {:else}
      {#if showCategory && categoryName}
        <div
          class={toClass(
            'absolute top-1 left-1 rounded bg-accent/80 px-1 py-0.5 text-[0.625rem] text-white',
            selectMode ? 'ml-6' : ''
          )}
        >
          {categoryName}
        </div>
      {/if}
    {/if}{@render coverTopRight?.({ video: video })}{@render coverBottomLeft?.({
      video: video
    })}{#if coverBottomRight}
      {@render coverBottomRight({ video: video })}
    {:else}
      {#if durationText}
        <div
          class="absolute right-1 bottom-1 rounded bg-black/60 px-1 py-0.5 text-[0.625rem] text-white"
        >
          {durationText}
        </div>
      {/if}
    {/if}{#if progress !== undefined && progress !== null}
      <div class="absolute bottom-0 left-0 w-full">
        <div class="absolute bottom-0 left-0 h-0.5 w-full bg-black/20">
          <div
            style={toStyle({ width: progressWidth })}
            class="h-full rounded-full bg-accent"
          ></div>
        </div>
      </div>
    {/if}{#if !selectMode && showActions}
      <div class="absolute top-1.5 right-1.5 z-20 hidden items-center gap-1 group-hover:flex">
        {@render actions?.({ video: video })}
      </div>
    {/if}{@render badges?.({ video: video })}
  </div>
  <div class="flex flex-col space-y-1 p-2">
    <div
      class="line-clamp-2 cursor-pointer text-xs font-medium text-gray-900 dark:text-gray-100"
      title={video.title}
      onclick={(e, ...rest) => {
        handleClick(e, ...rest);
      }}
    >
      {#if title}
        {@render title({ video: video })}
      {:else}
        {video.title}
      {/if}
    </div>
    {@render metaTop?.({ video: video })}{#if showOwner && ownerName}
      <div class="flex items-center space-x-1">
        {#if video.owner_face || video.author_face}
          <img
            class="h-3.5 w-3.5 cursor-pointer rounded-full object-cover"
            src={ownerFaceUrl}
            alt={ownerName}
            loading="lazy"
            onerror={(e) => {
              e.currentTarget.src = ownerErrorUrl;
            }}
            onclick={(e, ...rest) => {
              e.stopPropagation();
              handleOwnerClick(e, ...rest);
            }}
          />
        {/if}<span
          class="cursor-pointer truncate text-[0.625rem] text-gray-600 transition-colors hover:text-accent dark:text-gray-400"
          title={ownerName}
          onclick={(e, ...rest) => {
            e.stopPropagation();
            handleOwnerClick(e, ...rest);
          }}
        >
          {ownerName}
        </span>
      </div>
    {/if}
    <div class="flex items-center justify-between text-[0.625rem] text-gray-500">
      {#if metaBottomLeft}
        {@render metaBottomLeft({ video: video })}
      {:else}
        {#if showViews}
          <span>{viewsText} 次观看</span>
        {/if}
      {/if}{#if metaBottomRight}
        {@render metaBottomRight({ video: video })}
      {:else}
        {#if showTime && timeText}
          <span>{timeText}</span>
        {/if}
      {/if}
    </div>
  </div>
</div>
