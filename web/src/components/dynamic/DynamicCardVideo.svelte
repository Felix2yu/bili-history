<script>
  import { openInBrowser } from '~/utils/openUrl';
  import { toStaticUrl, normalizeImageUrl } from '~/utils/imageUrl';

  let { item, faceUrl = '', onDeleted = undefined } = $props();

  // 优先使用动态中的作者头像，其次使用传入的 faceUrl
  let displayFaceUrl = $derived.by(() => {
    const face = item?.author_face || faceUrl || '';
    if (!face) return '';
    if (face.startsWith('http://') || face.startsWith('https://')) return normalizeImageUrl(face);
    return toStaticUrl(face);
  });

  let coverUrl = $derived.by(() => {
    const it = item || {};
    if (it.cover) return toStaticUrl(it.cover);
    const list = Array.isArray(it.media_locals) ? it.media_locals : [];
    if (list.length) return toStaticUrl(list[0]);
    return '';
  });

  let formattedTime = $derived.by(() => {
    const ts = item?.publish_ts;
    if (!ts) return '-';
    try {
      const d = new Date(ts * 1000);
      const pad = (n) => String(n).padStart(2, '0');
      return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
    } catch {
      return String(ts);
    }
  });

  let opusUrl = $derived(item?.id_str ? `https://www.bilibili.com/opus/${item.id_str}` : '#');
  let videoUrl = $derived(item?.bvid ? `https://www.bilibili.com/video/${item.bvid}` : opusUrl);

  const openLink = (url) => {
    try {
      openInBrowser(url);
    } catch {
      window.open(url, '_blank');
    }
  };
</script>

<div class="overflow-hidden rounded-lg border bg-white">
  <div class="flex items-center px-3 py-2">
    {#if displayFaceUrl}
      <img class="h-6 w-6 rounded-full border object-cover" src={displayFaceUrl} alt="face" />
    {/if}
    <div class="ml-2 min-w-0">
      <div class="truncate text-sm font-medium">
        {item.author_name || `UID ${item.host_mid || ''}`}
      </div>
      {#if formattedTime !== '-'}
        <div class="truncate text-[0.6875rem] text-gray-500">{formattedTime}</div>
      {/if}
    </div>
    <div class="ml-auto flex items-center space-x-2">
      {#if item.id_str}
        <button
          class="text-[0.6875rem] text-accent hover:underline"
          type="button"
          onclick={(_e) => {
            openLink(opusUrl);
          }}
        >
          查看动态
        </button>
      {/if}{#if item.id_str}
        <button
          class="text-[0.6875rem] text-red-500 hover:underline"
          type="button"
          onclick={(e) => {
            e.stopPropagation();
            onDeleted?.(item.id_str);
          }}
        >
          删除
        </button>
      {/if}
    </div>
  </div>
  <div class="px-3 pb-3">
    <div class="flex items-start">
      <div
        class="relative w-40 flex-shrink-0 cursor-pointer overflow-hidden rounded-md hover:opacity-90 sm:w-48 md:w-56"
        role="link"
        tabindex="0"
        onclick={(_e) => {
          openLink(videoUrl);
        }}
        onkeydown={(e) => {
          if (e.key !== 'Enter') return;
          openLink(videoUrl);
        }}
      >
        <div style="aspect-ratio: 16 / 9" class="w-full">
          {#if coverUrl}
            <img
              class="block h-full w-full object-cover"
              src={coverUrl}
              alt="cover"
              loading="lazy"
            />
          {:else}
            <div class="flex h-full w-full items-center justify-center text-xs text-gray-400">
              no cover
            </div>
          {/if}
        </div>
        {#if item.bvid}
          <div
            class="absolute bottom-1 left-1 rounded bg-black/60 px-1.5 py-0.5 text-[0.625rem] text-white"
          >
            {item.bvid}
          </div>
        {/if}
      </div>
      <div class="ml-3 min-w-0 flex-1">
        <div
          class="line-clamp-2 cursor-pointer text-sm leading-5 font-semibold hover:underline"
          role="link"
          tabindex="0"
          title={item.title || item.txt || ''}
          onclick={(_e) => {
            openLink(videoUrl);
          }}
          onkeydown={(e) => {
            if (e.key !== 'Enter') return;
            openLink(videoUrl);
          }}
        >
          {item.title || item.txt || '视频动态'}
        </div>
        {#if item.desc || item.txt}
          <div class="mt-1 line-clamp-2 text-xs text-gray-600">{item.desc || item.txt}</div>
        {/if}
      </div>
    </div>
  </div>
</div>

<style>
  .line-clamp-2 {
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }
</style>
