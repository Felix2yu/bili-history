<script>
  import { onDestroy, onMount } from 'svelte';
  import { openInBrowser } from '~/utils/openUrl';
  import { toStaticUrl, normalizeImageUrl } from '~/utils/imageUrl';
  import { confirmDialog } from '~/composables/useConfirm.svelte';
  import { deleteDynamicItem } from '~/utils/api';
  import { toClass } from '~/utils/dom';
  let { item, faceUrl = '', onDeleted = undefined } = $props();

  // 优先使用动态中的作者头像，其次使用传入的 faceUrl
  let displayFaceUrl = $derived.by(() => {
    const face = item?.author_face || faceUrl || '';
    if (!face) return '';
    if (face.startsWith('http://') || face.startsWith('https://')) return normalizeImageUrl(face);
    return toStaticUrl(face);
  });

  const handleDelete = async () => {
    if (!item?.id_str) return;
    const confirmed = await confirmDialog({
      title: '删除动态',
      message: '确定要删除这条动态吗？此操作不可恢复。',
      danger: true,
      confirmText: '删除'
    });
    if (!confirmed) return;
    try {
      await deleteDynamicItem(item.id_str);
      onDeleted?.(item.id_str);
    } catch (e) {
      alert('删除失败: ' + (e.message || e));
    }
  };

  // 是否图文动态
  let isDraw = $derived(String(item?.type || '') === 'DYNAMIC_TYPE_DRAW');
  let drawTitle = $derived(item?.opus_title || '');
  let drawSummary = $derived(item?.opus_summary_text || '');

  // 归一化扩展名检查
  const isVideoPath = (p) => /\.mp4$/i.test(String(p || '').replace(/\\/g, '/'));
  const isImagePath = (p) => /\.(png|jpe?g|gif|webp)$/i.test(String(p || '').replace(/\\/g, '/'));
  const getNameFromPath = (p) => {
    const filename =
      String(p || '')
        .split(/[/\\]/)
        .pop() || '';
    const decoded = decodeURIComponent(filename);
    return decoded.replace(/\.[^.]+$/, '');
  };

  // 从摘要中提取 [xxx] 表情名集合
  const extractEmojiNames = (text) => {
    const set = new Set();
    if (!text) return set;
    const re = /\[([^[\]]+?)\]/g;
    let m;
    while ((m = re.exec(text)) !== null) {
      set.add(m[1]);
    }
    return set;
  };

  let emojiNamesFromSummary = $derived(extractEmojiNames(drawSummary));
  let emojiNamesFromTxt = $derived(extractEmojiNames(item?.txt || ''));
  let allEmojiNames = $derived(new Set([...emojiNamesFromSummary, ...emojiNamesFromTxt]));

  // 构建 emoji 名称到图片URL的映射（仅使用摘要中出现过的表情名）
  let emojiMap = $derived.by(() => {
    const map = {};
    const ml = Array.isArray(item?.media_locals) ? item.media_locals : [];
    for (const p of ml) {
      if (!isImagePath(p)) continue;
      const name = getNameFromPath(p);
      if (/^live_/i.test(name)) continue;
      if (allEmojiNames.has(name)) {
        map[name] = toStaticUrl(p);
      }
    }
    return map;
  });

  // 将摘要解析为文本/emoji 片段
  const parseWithEmoji = (text) => {
    const map = emojiMap || {};
    if (!text) return [];
    const result = [];
    const re = /\[([^[\]]+?)\]/g;
    let last = 0;
    let m;
    while ((m = re.exec(text)) !== null) {
      const idx = m.index;
      const raw = m[0];
      const name = m[1];
      if (idx > last) {
        result.push({ type: 'text', text: text.slice(last, idx) });
      }
      if (map[name]) {
        result.push({ type: 'emoji', name, url: map[name] });
      } else {
        result.push({ type: 'text', text: raw });
      }
      last = idx + raw.length;
    }
    if (last < text.length) {
      result.push({ type: 'text', text: text.slice(last) });
    }
    return result;
  };

  let parsedSummary = $derived.by(() => {
    const text = drawSummary || '';
    return parseWithEmoji(text);
  });

  let parsedTxt = $derived(parseWithEmoji(item?.txt || ''));

  // 判断是否为完整URL
  const isFullUrl = (p) => p && (p.startsWith('http://') || p.startsWith('https://'));

  // 获取图片URL（完整URL直接使用，否则转换为本地静态URL）
  const getImageUrl = (p) => (isFullUrl(p) ? p : toStaticUrl(p));

  // 构造展示媒体：普通图片 + 实况照片（由 live_media_locals 配对 png+mp4）
  let displayMedias = $derived.by(() => {
    const medias = [];
    const ml = Array.isArray(item?.media_locals) ? item.media_locals : [];
    for (const p of ml) {
      if (isImagePath(p) && !/live_/i.test(p)) {
        const name = getNameFromPath(p);
        // 过滤掉作为emoji使用的图片
        if (!allEmojiNames.has(name)) {
          medias.push({ kind: 'image', url: getImageUrl(p) });
        }
      }
    }

    const live = Array.isArray(item?.live_media_locals) ? item.live_media_locals : [];
    if (live.length) {
      const covers = live.filter(isImagePath);
      const videos = live.filter(isVideoPath);
      const n = Math.min(covers.length, videos.length, 9);
      for (let i = 0; i < n; i++) {
        medias.push({
          kind: 'live',
          coverUrl: getImageUrl(covers[i]),
          videoUrl: getImageUrl(videos[i])
        });
      }
    }

    return medias.slice(0, 12); // 限制单条最多展示若干项
  });

  // 网格固定为每行最多6列（随断点 3/4/5/6 列）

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

  const openLink = (url) => {
    try {
      openInBrowser(url);
    } catch {
      window.open(url, '_blank');
    }
  };

  // 实况播放控制
  let liveRefs = $state({});
  const setLiveRef = (idx, el) => {
    if (!liveRefs) liveRefs = {};
    if (el) liveRefs[idx] = el;
    else delete liveRefs[idx];
  };
  const handleLiveEnter = (idx) => {
    const v = liveRefs?.[idx];
    if (v) {
      try {
        v.play();
      } catch {
        // 浏览器可能拦截无用户手势的自动播放，失败时静默
      }
    }
  };
  const handleLiveLeave = (idx) => {
    const v = liveRefs?.[idx];
    if (v) {
      try {
        v.pause();
        v.currentTime = 0;
      } catch {
        // 同上：播放器状态操作失败时静默
      }
    }
  };

  // 预览逻辑
  let showPreview = $state(false);
  let previewType = $state('image');
  let previewSrc = $state('');
  let previewPoster = $state('');
  let previewImages = $state([]);
  let previewIndex = $state(0);
  let previewLoading = $state(false);

  const openPreview = (type, src, poster = '') => {
    previewType = type;
    previewPoster = poster;
    previewLoading = true;

    // 收集所有图片用于切换
    if (type === 'image') {
      const allImages = displayMedias.filter((m) => m.kind === 'image').map((m) => m.url);
      previewImages = allImages;
      previewIndex = allImages.indexOf(src);
      if (previewIndex === -1) previewIndex = 0;
      previewSrc = allImages[previewIndex] || src;
    } else {
      previewImages = [];
      previewIndex = 0;
      previewSrc = src;
    }

    showPreview = true;
  };

  const switchImage = (newSrc) => {
    previewLoading = true;
    previewSrc = newSrc;
  };

  const prevImage = () => {
    if (previewImages.length <= 1) return;
    const newIndex = (previewIndex - 1 + previewImages.length) % previewImages.length;
    previewIndex = newIndex;
    switchImage(previewImages[newIndex]);
  };

  const nextImage = () => {
    if (previewImages.length <= 1) return;
    const newIndex = (previewIndex + 1) % previewImages.length;
    previewIndex = newIndex;
    switchImage(previewImages[newIndex]);
  };

  const closePreview = () => {
    showPreview = false;
  };

  // 键盘左右键切换图片
  const handleKeydown = (e) => {
    if (!showPreview) return;
    if (e.key === 'ArrowLeft') prevImage();
    else if (e.key === 'ArrowRight') nextImage();
    else if (e.key === 'Escape') closePreview();
  };

  onMount(() => {
    document.addEventListener('keydown', handleKeydown);
  });

  onDestroy(() => {
    document.removeEventListener('keydown', handleKeydown);
  });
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
          onclick={(e, ...rest) => {
            e.stopPropagation();
            handleDelete(e, ...rest);
          }}
        >
          删除
        </button>
      {/if}
    </div>
  </div>
  <div class="px-3 pb-3">
    {#if isDraw}
      {#if drawTitle}
        <div class="text-sm leading-6 font-semibold text-gray-900">{drawTitle}</div>
      {/if}{#if drawSummary}
        <div class="mt-1 text-sm leading-6 text-gray-700">
          <span class="whitespace-pre-wrap">
            {#each parsedSummary as seg, i (i)}
              {#if seg.type === 'text'}
                <span>{seg.text}</span>
              {:else}
                <img
                  class="emoji emoji-lg inline-block cursor-zoom-in align-text-bottom transition hover:opacity-90"
                  src={seg.url}
                  alt={seg.name}
                  role="button"
                  tabindex="0"
                  title="Click to preview"
                  onclick={(e) => {
                    e.stopPropagation();
                    openPreview('image', seg.url);
                  }}
                  onkeydown={(e) => {
                    if (e.key !== 'Enter') return;
                    e.stopPropagation();
                    openPreview('image', seg.url);
                  }}
                />
              {/if}
            {/each}
          </span>
        </div>
      {/if}
    {:else if item.txt}
      <div
        class="cursor-pointer text-sm leading-6 text-gray-800 hover:underline"
        role="link"
        tabindex="0"
        onclick={(_e) => {
          openLink(opusUrl);
        }}
        onkeydown={(e) => {
          if (e.key !== 'Enter') return;
          openLink(opusUrl);
        }}
      >
        <span class="whitespace-pre-wrap">
          {#each parsedTxt as seg, i ('t' + i)}
            {#if seg.type === 'text'}
              <span>{seg.text}</span>
            {:else}
              <img
                class="emoji emoji-lg inline-block cursor-zoom-in align-text-bottom transition hover:opacity-90"
                src={seg.url}
                alt={seg.name}
                role="button"
                tabindex="0"
                title="Click to preview"
                onclick={(e) => {
                  e.stopPropagation();
                  openPreview('image', seg.url);
                }}
                onkeydown={(e) => {
                  if (e.key !== 'Enter') return;
                  e.stopPropagation();
                  openPreview('image', seg.url);
                }}
              />
            {/if}
          {/each}
        </span>
      </div>
    {/if}{#if displayMedias.length}
      <div
        class="mt-2 grid grid-cols-3 gap-1 sm:grid-cols-4 md:grid-cols-5 md:gap-2 lg:grid-cols-6"
      >
        {#each displayMedias as m, idx (idx)}
          {#if m.kind === 'image'}
            <div
              class="relative h-28 cursor-pointer overflow-hidden rounded-md hover:opacity-90 sm:h-32 md:h-36"
              role="button"
              tabindex="0"
              onclick={(_e) => {
                openPreview('image', m.url);
              }}
              onkeydown={(e) => {
                if (e.key !== 'Enter') return;
                openPreview('image', m.url);
              }}
            >
              <img class="block h-full w-full object-cover" src={m.url} loading="lazy" />
            </div>
          {:else}
            <div
              class="relative h-28 cursor-pointer overflow-hidden rounded-md hover:opacity-90 sm:h-32 md:h-36"
              role="button"
              tabindex="0"
              onmouseenter={(_e) => {
                handleLiveEnter(idx);
              }}
              onmouseleave={(_e) => {
                handleLiveLeave(idx);
              }}
              onclick={(_e) => {
                openPreview('video', m.videoUrl, m.coverUrl);
              }}
              onkeydown={(e) => {
                if (e.key !== 'Enter') return;
                openPreview('video', m.videoUrl, m.coverUrl);
              }}
            >
              <video
                class="absolute inset-0 h-full w-full object-cover"
                ref={(el) => setLiveRef(idx, el)}
                poster={m.coverUrl}
                src={m.videoUrl}
                muted
                playsinline
                loop
              ></video>
              <div
                class="absolute right-1 bottom-1 flex items-center rounded bg-black/60 px-1.5 py-0.5 text-[0.625rem] text-white"
              >
                <img class="mr-1 h-3 w-3 invert filter" src="/live.svg" alt="live" /><span>
                  实况
                </span>
              </div>
            </div>
          {/if}
        {/each}
      </div>
    {/if}
  </div>
  {#if showPreview}
    <div
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/80"
      onclick={(e, ...rest) => {
        closePreview(e, ...rest);
      }}
    >
      <div
        class="relative max-h-[90vh] max-w-[95vw]"
        onclick={(e) => {
          e.stopPropagation();
        }}
      >
        {#if previewType === 'image' && previewImages.length > 1}
          <button
            class="absolute top-1/2 left-2 z-10 flex h-10 w-10 -translate-y-1/2 items-center justify-center rounded-full bg-black/60 text-white transition hover:bg-black/80"
            onclick={(e, ...rest) => {
              prevImage(e, ...rest);
            }}
          >
            <svg class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="2"
                d="M15 19l-7-7 7-7"
              ></path>
            </svg>
          </button>
        {/if}{#if previewLoading}
          <div class="absolute inset-0 flex items-center justify-center">
            <div
              class="h-10 w-10 animate-spin rounded-full border-4 border-white/30 border-t-white"
            ></div>
          </div>
        {/if}{#if previewType === 'image'}
          <img
            class={toClass(
              'max-h-[90vh] max-w-[95vw] rounded-md object-contain transition-opacity duration-200',
              { 'opacity-0': previewLoading }
            )}
            src={previewSrc}
            onload={(_e) => {
              previewLoading = false;
            }}
          />
        {:else}
          <video
            class="max-h-[90vh] max-w-[95vw] rounded-md"
            src={previewSrc}
            poster={previewPoster}
            controls
            autoplay
            loop
            muted
          ></video>
        {/if}{#if previewType === 'image' && previewImages.length > 1}
          <button
            class="absolute top-1/2 right-2 z-10 flex h-10 w-10 -translate-y-1/2 items-center justify-center rounded-full bg-black/60 text-white transition hover:bg-black/80"
            onclick={(e, ...rest) => {
              nextImage(e, ...rest);
            }}
          >
            <svg class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7"
              ></path>
            </svg>
          </button>
        {/if}<button
          class="absolute -top-3 -right-3 flex h-8 w-8 items-center justify-center rounded-full bg-black/70 text-white hover:bg-black/90"
          onclick={(e, ...rest) => {
            closePreview(e, ...rest);
          }}
        >
          ×
        </button>{#if previewType === 'image' && previewImages.length > 1}
          <div
            class="absolute bottom-2 left-1/2 -translate-x-1/2 rounded-full bg-black/60 px-3 py-1 text-xs text-white"
          >
            {previewIndex + 1} / {previewImages.length}
          </div>
        {/if}
      </div>
    </div>
  {/if}
</div>

<style>
  /* 使emoji图片与文字同高 */
  .emoji {
    height: 1em;
    width: 1em;
    margin: 0 2px;
  }
  .emoji-lg {
    height: 52px;
    width: 52px;
  }
</style>
