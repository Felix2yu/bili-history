<script>
  import { onMount, untrack } from 'svelte';
  import { showNotify } from '~/lib/vant-shim.svelte';
  import {
    getWatchLaterBacklog,
    getWatchLaterBacklogStats,
    restoreWatchLaterBacklog,
    consumeWatchLaterBacklog,
    pinWatchLaterBacklog,
    metaWatchLaterBacklog,
    importWatchLaterBacklog,
    syncWatchLaterBacklog
  } from '~/utils/api';
  import { toClass, toStyle } from '~/utils/dom';
  let { onChanged } = $props();

  let stats = $state({
    counts: {},
    total: 0,
    hot_count: 0,
    capacity: 1000,
    high_watermark: 980,
    low_watermark: 900,
    mode: 'auto',
    pending_evict: 0
  });
  let list = $state([]);
  let total = $state(0);
  let page = $state(1);
  const size = 24;
  let loading = $state(false);
  let error = $state('');
  let keyword = $state('');
  let stateFilter = $state('');
  let sortKey = $state('last_add_at');
  let order = $state('desc');
  let busyBvid = $state('');
  let maintaining = $state(false);
  let importing = $state(false);
  let importText = $state('');
  let showImport = $state(false);

  const stateLabels = {
    hot: '官方列表',
    cold: '冷库',
    consumed: '已看完',
    dropped: '已放弃',
    unavailable: '已失效',
    removed_external: '需确认'
  };

  let stateChips = $derived([
    { value: '', label: '全部', count: stats.total || 0 },
    { value: 'cold', label: '冷库', count: stats.counts.cold || 0 },
    { value: 'consumed', label: '已看完', count: stats.counts.consumed || 0 },
    { value: 'hot', label: '官方列表', count: stats.counts.hot || 0 },
    { value: 'removed_external', label: '需确认', count: stats.counts.removed_external || 0 },
    { value: 'dropped', label: '已放弃', count: stats.counts.dropped || 0 },
    { value: 'unavailable', label: '已失效', count: stats.counts.unavailable || 0 }
  ]);

  let hotPercent = $derived.by(() => {
    const cap = stats.capacity || 1000;
    return Math.min(100, Math.round(((stats.hot_count || 0) / cap) * 100));
  });

  let capacityText = $derived.by(() => {
    if (stats.hot_count >= stats.high_watermark) return '接近上限';
    if (stats.hot_count >= stats.low_watermark) return '正常';
    return '从容';
  });

  let capacityBadgeClass = $derived.by(() => {
    if (stats.hot_count >= stats.high_watermark)
      return 'bg-amber-500/10 text-amber-600 dark:text-amber-400';
    return 'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400';
  });

  let capacityBarClass = $derived(
    stats.hot_count >= stats.high_watermark ? 'bg-amber-500' : 'bg-accent'
  );

  let modeText = $derived(
    { auto: '自动腾位', semi: '仅提示', observe: '只观察' }[stats.mode] || '自动腾位'
  );

  function stateLabel(state) {
    return stateLabels[state] || state;
  }

  function stateClass(state) {
    switch (state) {
      case 'cold':
        return 'bg-blue-500/10 text-blue-600 dark:text-blue-400';
      case 'consumed':
        return 'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400';
      case 'removed_external':
        return 'bg-amber-500/10 text-amber-600 dark:text-amber-400';
      case 'unavailable':
        return 'bg-red-500/10 text-red-600 dark:text-red-400';
      case 'dropped':
        return 'bg-gray-500/10 text-gray-500 dark:text-gray-400';
      default:
        return 'bg-accent/10 text-accent';
    }
  }

  function fmtDuration(sec) {
    const s = Math.max(0, Number(sec) || 0);
    const m = Math.floor(s / 60);
    const h = Math.floor(m / 60);
    if (h > 0) return `${h}:${String(m % 60).padStart(2, '0')}:${String(s % 60).padStart(2, '0')}`;
    return `${m}:${String(s % 60).padStart(2, '0')}`;
  }

  function fmtDate(ts) {
    if (!ts) return '';
    const d = new Date(ts * 1000);
    return `${d.getMonth() + 1}-${String(d.getDate()).padStart(2, '0')}`;
  }

  async function fetchStats() {
    try {
      const res = await getWatchLaterBacklogStats();
      if (res.data.status === 'success') stats = res.data.data;
    } catch (e) {
      console.warn('读取容量统计失败:', e);
    }
  }

  async function fetchList() {
    loading = true;
    error = '';
    try {
      const params = {
        page: page,
        size,
        keyword: keyword,
        sort: sortKey,
        order: order
      };
      if (stateFilter) params.state = stateFilter;
      const res = await getWatchLaterBacklog(params);
      if (res.data.status === 'success') {
        list = res.data.data.list || [];
        total = res.data.data.total || 0;
      } else {
        error = res.data.message || '读取失败';
      }
    } catch (e) {
      error = '请求失败: ' + (e.message || '未知错误');
    } finally {
      loading = false;
    }
  }

  async function reload() {
    await Promise.all([fetchStats(), fetchList()]);
    onChanged?.();
  }

  let searchTimer = null;
  const watch0Source = () => keyword;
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
      (() => {
        clearTimeout(searchTimer);
        searchTimer = setTimeout(() => {
          page = 1;
          fetchList();
        }, 300);
      })()
    );
  });

  const watch1Source = () => sortKey;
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
      (() => {
        page = 1;
        fetchList();
      })()
    );
  });

  function setState(value) {
    stateFilter = value;
    page = 1;
    fetchList();
  }

  function toggleOrder() {
    order = order === 'desc' ? 'asc' : 'desc';
    fetchList();
  }

  function changePage(delta) {
    page = Math.max(1, page + delta);
    fetchList();
  }

  function notifyResult(res, label) {
    const data = res?.data?.data || {};
    const failed = data.failed || 0;
    if (res?.data?.status !== 'success') {
      showNotify({ type: 'danger', message: res?.data?.message || `${label}失败` });
      return false;
    }
    if (failed > 0) {
      const first = (data.results || []).find((r) => !r.ok);
      showNotify({
        type: 'warning',
        message: `${label}：成功 ${data.success || 0}，失败 ${failed}${first ? `（${first.reason || first.bvid}）` : ''}`
      });
    } else {
      showNotify({ type: 'success', message: `${label}：${data.success || 0} 条` });
    }
    return true;
  }

  async function restore(item) {
    busyBvid = item.bvid;
    try {
      const res = await restoreWatchLaterBacklog([item.bvid]);
      if (notifyResult(res, '补回')) await reload();
    } catch (e) {
      showNotify({ type: 'danger', message: '补回失败: ' + (e.message || '请求超时') });
    } finally {
      busyBvid = '';
    }
  }

  async function markConsumed(item) {
    busyBvid = item.bvid;
    try {
      const res = await consumeWatchLaterBacklog([item.bvid]);
      if (notifyResult(res, '标记已看完')) await reload();
    } catch (e) {
      showNotify({ type: 'danger', message: '操作失败: ' + (e.message || '请求超时') });
    } finally {
      busyBvid = '';
    }
  }

  async function togglePin(item) {
    try {
      const res = await pinWatchLaterBacklog(item.bvid, !item.pinned, item.priority || 0);
      if (res.data.status === 'success') {
        item.pinned = !item.pinned;
        showNotify({
          type: 'success',
          message: item.pinned ? '已置顶，不会被自动腾出' : '已取消置顶'
        });
      }
    } catch {
      showNotify({ type: 'danger', message: '操作失败' });
    }
  }

  async function editMeta(item) {
    const tags = window.prompt('标签（逗号分隔）', item.tags || '');
    if (tags === null) return;
    const note = window.prompt('备注', item.note || '');
    if (note === null) return;
    try {
      const res = await metaWatchLaterBacklog(item.bvid, tags, note);
      if (res.data.status === 'success') {
        item.tags = tags;
        item.note = note;
        showNotify({ type: 'success', message: '已保存' });
      }
    } catch {
      showNotify({ type: 'danger', message: '保存失败' });
    }
  }

  async function maintain() {
    maintaining = true;
    try {
      const res = await syncWatchLaterBacklog();
      if (res.data.status === 'success') {
        const d = res.data.data || {};
        if (d.skipped) {
          showNotify({ type: 'warning', message: d.message || '已跳过本次库存维护' });
          return;
        }
        showNotify({
          type: 'success',
          message: `维护完成：腾出 ${d.evicted || 0} 条，清理已看完 ${d.consumed || 0} 条`
        });
        await reload();
      } else {
        showNotify({ type: 'danger', message: res.data.message || '维护失败' });
      }
    } catch (e) {
      showNotify({ type: 'danger', message: '维护失败: ' + (e.message || '请求超时') });
    } finally {
      maintaining = false;
    }
  }

  async function doImport() {
    if (!importText.trim()) return;
    importing = true;
    try {
      const res = await importWatchLaterBacklog(importText);
      if (notifyResult(res, '导入')) {
        importText = '';
        showImport = false;
        await reload();
      }
    } catch (e) {
      showNotify({ type: 'danger', message: '导入失败: ' + (e.message || '请求超时') });
    } finally {
      importing = false;
    }
  }

  onMount(() => {
    reload();
  });
</script>

<div class="min-w-0 space-y-4">
  <div class="glass-card p-5">
    <div class="flex flex-wrap items-start justify-between gap-4">
      <div class="min-w-0">
        <div class="flex flex-wrap items-center gap-2">
          <span class="text-2xl font-bold text-gray-900 dark:text-gray-100">
            {stats.hot_count}
          </span><span class="text-xs text-gray-500 dark:text-gray-400">
            / {stats.capacity} 官方槽位
          </span><span
            class={toClass(
              'rounded-md px-2 py-0.5 text-[0.6875rem] font-medium',
              capacityBadgeClass
            )}
          >
            {capacityText}
          </span>
        </div>
        <div
          class="mt-2 h-1.5 w-64 max-w-full overflow-hidden rounded-full bg-gray-200 dark:bg-gray-700"
        >
          <div
            style={toStyle({ width: hotPercent + '%' })}
            class={toClass('h-full rounded-full transition-all duration-300', capacityBarClass)}
          ></div>
        </div>
        <p class="mt-1.5 text-xs text-gray-500 dark:text-gray-400">
          腾位水位 {stats.high_watermark} / {stats.low_watermark} · 冷库
          <span class="font-medium text-gray-700 dark:text-gray-300">{stats.counts.cold || 0}</span>
          条 · 已看完 {stats.counts.consumed || 0} 条 · 共收录 {stats.total} 条
        </p>
        {#if stats.pending_evict > 0}
          <p class="mt-1 text-xs text-amber-600 dark:text-amber-400">
            已超出水位，还有 {stats.pending_evict} 条待腾出（当前模式：{modeText}）
          </p>
        {/if}
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <button
          class="flex items-center gap-1.5 rounded-xl bg-accent/10 px-3.5 py-1.5 text-xs font-medium text-accent transition-colors hover:bg-accent/20 disabled:opacity-50"
          disabled={maintaining}
          onclick={(e, ...rest) => {
            maintain(e, ...rest);
          }}
        >
          <svg
            class={toClass('h-3.5 w-3.5', { 'animate-spin': maintaining })}
            fill="none"
            viewBox="0 0 24 24"
            stroke="currentColor"
            stroke-width="2"
          >
            <path
              stroke-linecap="round"
              stroke-linejoin="round"
              d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15"
            ></path>
          </svg>
          {maintaining ? '维护中…' : '库存维护'}
        </button><button
          class="rounded-xl px-3.5 py-1.5 text-xs font-medium text-gray-600 transition-colors hover:bg-gray-100 dark:text-gray-400 dark:hover:bg-gray-700"
          onclick={(_e) => {
            showImport = !showImport;
          }}
        >
          粘贴导入
        </button>
      </div>
    </div>
    {#if showImport}
      <div class="mt-3 flex flex-wrap gap-2">
        <input
          class="min-w-0 flex-1 rounded-xl border border-gray-200 bg-white px-3 py-2 text-sm text-gray-800 placeholder:text-gray-400 focus:border-accent focus:outline-none dark:border-gray-700 dark:bg-gray-800 dark:text-gray-100"
          bind:value={importText}
          type="text"
          placeholder="粘贴 BV 号、视频链接或分享文案，支持一次多个"
          onkeyup={(e, ...rest) => {
            if (e.key !== 'Enter') return;
            doImport(e, ...rest);
          }}
        /><button
          class="rounded-xl bg-accent px-4 py-2 text-xs font-semibold text-white disabled:opacity-50"
          disabled={importing || !importText.trim()}
          onclick={(e, ...rest) => {
            doImport(e, ...rest);
          }}
        >
          {importing ? '导入中…' : '导入冷库'}
        </button>
      </div>
    {/if}
  </div>
  <div class="glass-card overflow-hidden">
    <div class="border-b border-glass-border bg-white/30 px-5 py-3 dark:bg-white/5">
      <div class="flex flex-wrap items-center gap-3">
        <div class="relative min-w-0 flex-1 sm:min-w-[200px]">
          <svg
            class="pointer-events-none absolute top-1/2 left-3 h-4 w-4 -translate-y-1/2 text-gray-400"
            fill="none"
            viewBox="0 0 24 24"
            stroke="currentColor"
            stroke-width="2"
          >
            <path
              stroke-linecap="round"
              stroke-linejoin="round"
              d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z"
            ></path>
          </svg><input
            class="w-full rounded-xl border border-gray-200 bg-white py-2 pr-3 pl-9 text-sm text-gray-800 placeholder:text-gray-400 focus:border-accent focus:outline-none dark:border-gray-700 dark:bg-gray-800 dark:text-gray-100"
            bind:value={keyword}
            type="search"
            placeholder="搜索标题、UP 主、标签或备注"
          />
        </div>
        <select
          class="rounded-xl border border-gray-200 bg-white px-3 py-2 text-xs text-gray-700 focus:border-accent focus:outline-none dark:border-gray-700 dark:bg-gray-800 dark:text-gray-200"
          bind:value={sortKey}
        >
          <option value="last_add_at">按加入时间</option><option value="progress_at">
            按最近观看
          </option><option value="duration">按时长</option><option value="priority">
            按优先级
          </option><option value="title">按标题</option>
        </select><button
          class="rounded-xl px-3 py-2 text-xs font-medium text-gray-600 hover:bg-gray-100 dark:text-gray-400 dark:hover:bg-gray-700"
          onclick={(e, ...rest) => {
            toggleOrder(e, ...rest);
          }}
        >
          {order === 'desc' ? '倒序' : '正序'}
        </button>
      </div>
      <div class="mt-3 flex flex-wrap gap-1.5">
        {#each stateChips as chip (chip.value)}
          <button
            class={toClass(
              'rounded-lg px-2.5 py-1 text-[0.6875rem] font-medium transition-colors',
              stateFilter === chip.value
                ? 'bg-accent text-white'
                : 'bg-gray-100 text-gray-600 hover:bg-gray-200 dark:bg-gray-800 dark:text-gray-300 dark:hover:bg-gray-700'
            )}
            onclick={(_e) => {
              setState(chip.value);
            }}
          >
            {chip.label} <span class="ml-0.5 opacity-70">{chip.count}</span>
          </button>
        {/each}
      </div>
    </div>
    {#if loading}
      <div class="flex justify-center py-16">
        <svg class="h-5 w-5 animate-spin text-accent" fill="none" viewBox="0 0 24 24">
          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"
          ></circle><path
            class="opacity-75"
            fill="currentColor"
            d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"
          ></path>
        </svg>
      </div>
    {:else if error}
      <div class="py-16 text-center">
        <p class="text-sm font-medium text-red-500">{error}</p>
        <button
          class="mt-4 rounded-xl bg-accent px-4 py-2 text-xs font-medium text-white"
          onclick={(e, ...rest) => {
            reload(e, ...rest);
          }}
        >
          重试
        </button>
      </div>
    {:else if list.length === 0}
      <div class="py-16 text-center">
        <p class="text-sm text-gray-500 dark:text-gray-400">没有匹配的记录</p>
        <p class="mt-1 text-xs text-gray-400">冷库会保存所有曾经加入稍后再看的视频</p>
      </div>
    {:else}
      <ul class="divide-y divide-glass-border">
        {#each list as item (item.bvid)}
          <li
            class="flex flex-wrap items-start gap-3 px-4 py-3 transition-colors hover:bg-gray-50/60 dark:hover:bg-white/5"
          >
            <a
              class="block h-[60px] w-[106px] flex-shrink-0 overflow-hidden rounded-lg bg-gray-200 dark:bg-gray-700"
              href={item.link}
              target="_blank"
              rel="noopener"
            >
              {#if item.pic}
                <img
                  class="h-full w-full object-cover"
                  src={item.pic}
                  alt={item.title}
                  loading="lazy"
                  referrerpolicy="no-referrer"
                  onerror={(e) => {
                    e.target.style.visibility = 'hidden';
                  }}
                />
              {:else}
                <div class="flex h-full w-full items-center justify-center text-gray-400">
                  <svg
                    class="h-5 w-5"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                    stroke-width="1.6"
                  >
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z"
                    ></path>
                  </svg>
                </div>
              {/if}
            </a>
            <div class="min-w-0 flex-1">
              <div class="flex items-start gap-2">
                <a
                  class="line-clamp-2 text-sm font-medium text-gray-900 hover:text-accent dark:text-gray-100"
                  href={item.link}
                  target="_blank"
                  rel="noopener"
                >
                  {item.title}
                </a><span
                  class={toClass(
                    'flex-shrink-0 rounded px-1.5 py-0.5 text-[0.625rem] font-medium',
                    stateClass(item.state)
                  )}
                >
                  {stateLabel(item.state)}
                </span>{#if item.pinned}
                  <span
                    class="flex-shrink-0 rounded bg-amber-500/10 px-1.5 py-0.5 text-[0.625rem] font-medium text-amber-600"
                  >
                    置顶
                  </span>
                {/if}
              </div>
              <p class="mt-1 truncate text-xs text-gray-500 dark:text-gray-400">
                {item.owner_name || '未知 UP'}
                {#if item.tname}
                  <span> · {item.tname}</span>
                {/if}<span> · {fmtDuration(item.duration)}</span>{#if item.last_add_at}
                  <span> · 加入 {fmtDate(item.last_add_at)}</span>
                {/if}
              </p>
              {#if item.tags || item.note}
                <p class="mt-1 truncate text-xs text-gray-400">
                  {#if item.tags}
                    <span class="text-accent/80">#{item.tags}</span>
                  {/if}{#if item.note}
                    <span> · {item.note}</span>
                  {/if}
                </p>
              {/if}{#if item.progress > 0 && item.duration > 0}
                <p class="mt-1 text-[0.6875rem] text-gray-400">
                  看到 {fmtDuration(item.progress)} / {fmtDuration(item.duration)}
                </p>
              {/if}
            </div>
            <div class="flex flex-shrink-0 items-center gap-1.5">
              {#if item.state !== 'hot' && item.state !== 'unavailable'}
                <button
                  class="rounded-lg bg-accent/10 px-2.5 py-1 text-[0.6875rem] font-medium text-accent hover:bg-accent/20 disabled:opacity-50"
                  disabled={busyBvid === item.bvid}
                  onclick={(_e) => {
                    restore(item);
                  }}
                >
                  补回
                </button>
              {/if}{#if item.state === 'hot'}
                <button
                  class="rounded-lg bg-gray-100 px-2.5 py-1 text-[0.6875rem] font-medium text-gray-600 hover:bg-gray-200 dark:bg-gray-800 dark:text-gray-300 dark:hover:bg-gray-700"
                  disabled={busyBvid === item.bvid}
                  onclick={(_e) => {
                    markConsumed(item);
                  }}
                >
                  已看完
                </button>
              {/if}<button
                class="rounded-lg px-1.5 py-1 text-[0.6875rem] text-gray-400 hover:bg-gray-100 hover:text-amber-500 dark:hover:bg-gray-800"
                title={item.pinned ? '取消置顶' : '置顶，永不自动腾出'}
                onclick={(_e) => {
                  togglePin(item);
                }}
              >
                <svg
                  class="h-3.5 w-3.5"
                  viewBox="0 0 24 24"
                  fill={item.pinned ? 'currentColor' : 'none'}
                  stroke="currentColor"
                  stroke-width="1.8"
                >
                  <path
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    d="M11.049 2.927c.3-.921 1.603-.921 1.902 0l1.519 4.674a1 1 0 00.95.69h4.915c.969 0 1.371 1.24.588 1.81l-3.976 2.888a1 1 0 00-.363 1.118l1.518 4.674c.3.922-.755 1.688-1.539 1.118l-3.976-2.888a1 1 0 00-1.176 0l-3.976 2.888c-.783.57-1.838-.196-1.539-1.118l1.518-4.674a1 1 0 00-.363-1.118L2.98 10.1c-.784-.57-.38-1.81.588-1.81h4.914a1 1 0 00.951-.69l1.519-4.674z"
                  ></path>
                </svg>
              </button><button
                class="rounded-lg px-1.5 py-1 text-[0.6875rem] text-gray-400 hover:bg-gray-100 hover:text-accent dark:hover:bg-gray-800"
                title="编辑标签与备注"
                onclick={(_e) => {
                  editMeta(item);
                }}
              >
                <svg
                  class="h-3.5 w-3.5"
                  fill="none"
                  viewBox="0 0 24 24"
                  stroke="currentColor"
                  stroke-width="1.8"
                >
                  <path
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z"
                  ></path>
                </svg>
              </button>
            </div>
          </li>
        {/each}
      </ul>
    {/if}{#if list.length > 0}
      <div class="flex items-center justify-between border-t border-glass-border px-5 py-3">
        <span class="text-xs text-gray-500 dark:text-gray-400">共 {total} 条，第 {page} 页</span>
        <div class="flex gap-2">
          <button
            class="rounded-lg px-3 py-1.5 text-xs text-gray-600 hover:bg-gray-100 disabled:opacity-40 dark:text-gray-400 dark:hover:bg-gray-700"
            disabled={page <= 1 || loading}
            onclick={(_e) => {
              changePage(-1);
            }}
          >
            上一页
          </button><button
            class="rounded-lg px-3 py-1.5 text-xs text-gray-600 hover:bg-gray-100 disabled:opacity-40 dark:text-gray-400 dark:hover:bg-gray-700"
            disabled={page * size >= total || loading}
            onclick={(_e) => {
              changePage(1);
            }}
          >
            下一页
          </button>
        </div>
      </div>
    {/if}
  </div>
</div>
