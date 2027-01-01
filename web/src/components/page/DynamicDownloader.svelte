<script>
  import { onDestroy, tick, untrack } from 'svelte';
  import { showDialog } from '~/lib/vant-shim.svelte';
  import { toStaticUrl, normalizeImageUrl } from '~/utils/imageUrl';
  import { confirmDialog } from '~/composables/useConfirm.svelte';
  import DynamicCardVideo from '~/components/dynamic/DynamicCardVideo.svelte';
  import DynamicCardNormal from '~/components/dynamic/DynamicCardNormal.svelte';
  import SimpleSearchBar from '~/components/SimpleSearchBar.svelte';
  import {
    getDynamicDbHosts,
    getDynamicDbSpace,
    getDynamicUserCard,
    startDynamicAutoFetch,
    createDynamicProgressSSE,
    stopDynamicAutoFetch,
    deleteDynamicSpace,
    deleteDynamicItem
  } from '~/utils/api';
  // 输入 mid
  let inputMid = $state('');
  let hostMid = $state('');

  // 动态类型选项
  const dynamicTypeOptions = [
    { value: 'DYNAMIC_TYPE_AV', label: '视频' },
    { value: 'DYNAMIC_TYPE_DRAW', label: '图文' },
    { value: 'DYNAMIC_TYPE_OPUS', label: '文章' },
    { value: 'DYNAMIC_TYPE_FORWARD', label: '转发' },
    { value: 'DYNAMIC_TYPE_NONE', label: '纯文本' }
  ];
  let selectedDynamicTypes = $state([]);

  // 主机信息与头像
  let hostInfo = $state(null);
  let hostFaceUrl = $derived.by(() => {
    const face = hostInfo?.face_path;
    if (!face) return '';
    if (face.startsWith('http://') || face.startsWith('https://')) {
      return normalizeImageUrl(face);
    }
    return toStaticUrl(face);
  });

  // UP 列表
  let hosts = $state([]);
  let hostsLoading = $state(false);

  // 列表 & 分页
  let items = $state([]);
  let limit = $state(20);
  let offset = $state(0);
  let total = $state(0);
  let loadingMore = $state(false);
  let loadingAll = $state(false);
  let noMore = $state(false);

  // 多选删除
  let selectedIds = $state([]);
  let selectAll = $state(false);

  // 下载状态与 SSE
  let downloading = $state(false);
  let deleting = $state(false);
  let sse = null;
  let logs = $state([]);
  let queryTimer = null;
  let logsContainer = $state.raw(null);

  let canStartDownload = $derived(!!hostMid && !downloading);

  const formatTs = (ts) => {
    if (!ts) return '-';
    try {
      const d = new Date(ts * 1000);
      return (
        [d.getFullYear(), d.getMonth() + 1, d.getDate()].join('-') +
        ' ' +
        [d.getHours(), d.getMinutes(), d.getSeconds()]
          .map((n) => String(n).padStart(2, '0'))
          .join(':')
      );
    } catch {
      return String(ts);
    }
  };

  // 从 hosts 里尝试读取基本信息（face/up_name），如果没有则从B站API获取
  const fetchHostInfo = async (mid) => {
    // 先从数据库获取
    const res = await getDynamicDbHosts(200, 0);
    const list = res?.data?.data || [];
    const found = list.find((x) => String(x.host_mid) === String(mid));

    if (found && found.face_path) {
      hostInfo = found;
      return;
    }

    // 数据库没有或头像为空，从B站API获取用户信息
    try {
      const cardRes = await getDynamicUserCard(mid);
      if (cardRes?.data?.success && cardRes.data.data) {
        const card = cardRes.data.data;
        hostInfo = {
          host_mid: String(mid),
          up_name: card.name || found?.up_name || '',
          face_path: card.face || '',
          item_count: found?.item_count || 0,
          core_count: found?.core_count || 0,
          last_publish_ts: found?.last_publish_ts || 0,
          last_fetch_time: found?.last_fetch_time || 0
        };
      } else {
        hostInfo = found || { host_mid: String(mid) };
      }
    } catch {
      hostInfo = found || { host_mid: String(mid) };
    }
  };

  const loadHosts = async () => {
    try {
      hostsLoading = true;
      const res = await getDynamicDbHosts(50, 0);
      let list = res?.data?.data || [];

      // 对于没有头像的UP，从动态数据中获取作者头像
      const hostsToFetch = list.filter((h) => !h.face_path);
      for (const h of hostsToFetch.slice(0, 10)) {
        try {
          const spaceRes = await getDynamicDbSpace(h.host_mid, 1, 0);
          const items = spaceRes?.data?.items || [];
          if (items.length > 0 && items[0].author_face) {
            h.face_path = items[0].author_face;
          }
        } catch {
          // 单个 UP 主头像获取失败不影响其他项，继续循环
        }
      }

      hosts = list;
    } catch {
      // 忽略错误
    } finally {
      hostsLoading = false;
    }
  };

  const selectHost = async (mid) => {
    inputMid = String(mid);
    await triggerQueryNow();
  };

  const refreshList = async (reset = true) => {
    if (!hostMid) return;
    if (reset) {
      items = [];
      offset = 0;
      noMore = false;
    }
    const res = await getDynamicDbSpace(hostMid, limit, offset);
    total = res?.data?.total || 0;
    const rows = res?.data?.items || [];
    items = reset ? rows : items.concat(rows);
    offset += rows.length;
    if (!rows.length || items.length >= total) noMore = true;
  };

  // 手动查询入口已移除，改为输入 1 秒后自动触发

  // 去重追加日志：仅当与上一条不同才加入
  const addLog = (line) => {
    const msg = String(line || '').trim();
    if (!msg) return;
    const last = logs[logs.length - 1];
    if (last !== msg) {
      logs.push(msg);
      // 追加后自动滚动到底部
      void tick().then(() => {
        if (logsContainer) {
          logsContainer.scrollTop = logsContainer.scrollHeight;
        }
      });
    }
  };

  const openSSE = (mid) => {
    closeSSE();
    try {
      sse = createDynamicProgressSSE(mid);
      sse.onopen = () => {
        addLog(`[SSE] connected for ${mid}`);
      };
      // 仅识别最终完成格式："抓取完成！共获取 xx 条动态(，跳过 xx 条)，总计 xx 页"
      const FINAL_DONE_RE =
        /\[全部抓取完毕\]\s*抓取完成！共获取\s+\d+\s*条动态(，跳过\s+\d+\s*条)?，\s*总计\s+\d+\s*页/;
      // 显式监听 progress 事件名（后端事件名: progress）
      sse.addEventListener('progress', (evt) => {
        try {
          const data = JSON.parse(evt.data);
          const msg = data?.message || evt.data;
          addLog(String(msg));
          // 仅在最终完成消息出现时自动停止
          if (FINAL_DONE_RE.test(String(msg))) {
            if (downloading) handleStop();
          }
        } catch {
          addLog(String(evt.data));
        }
      });
      // 兜底接收未命名事件
      sse.onmessage = (evt) => {
        try {
          const data = JSON.parse(evt.data);
          const msg = data?.message || evt.data;
          addLog(String(msg));
          if (FINAL_DONE_RE.test(String(msg))) {
            if (downloading) handleStop();
          }
        } catch {
          addLog(String(evt.data));
        }
      };
      sse.onerror = () => {
        addLog('[SSE] error, will close');
        closeSSE();
      };
    } catch (e) {
      addLog(`[SSE] create failed: ${e?.message || e}`);
    }
  };

  const closeSSE = () => {
    if (sse) {
      try {
        sse.close();
      } catch {
        // 连接可能已断开，close 重复调用抛错时忽略
      }
      sse = null;
    }
  };

  const handleStartDownload = async () => {
    if (!hostMid || downloading) return;
    downloading = true;
    const typesMsg =
      selectedDynamicTypes.length > 0 ? ` types: ${selectedDynamicTypes.join(', ')}` : ' all types';
    logs.push(`Start auto fetch for MID ${hostMid}${typesMsg}`);
    openSSE(hostMid);
    try {
      await startDynamicAutoFetch(hostMid, {
        need_top: false,
        save_to_db: true,
        save_media: true,
        dynamic_types: selectedDynamicTypes
      });
    } catch (e) {
      logs.push(`start error: ${e?.message || e}`);
    }
  };

  const handleStop = async () => {
    if (!hostMid) return;
    try {
      await stopDynamicAutoFetch(hostMid);
      addLog('Stop requested');
    } catch (e) {
      addLog(`stop error: ${e?.message || e}`);
    } finally {
      downloading = false;
      closeSSE();
      // 停止后刷新一次列表
      await refreshList(true);
      // 停止后刷新头像（可能在抓取期间生成了face）
      await fetchHostInfo(hostMid);
    }
  };

  const confirmDelete = (mid, name) => {
    return new Promise((resolve) => {
      showDialog({
        title: '⚠️ 危险操作',
        message: `即将删除 ${name} (UID: ${mid}) 的所有动态媒体与数据库记录。\n\n此操作不可恢复，请谨慎确认！`,
        showCancelButton: true,
        confirmButtonText: '确认删除',
        cancelButtonText: '取消'
      })
        .then(() => {
          // 第二次确认
          showDialog({
            title: '🚨 最终确认',
            message: `请再次确认删除 ${name} (UID: ${mid}) 的所有数据。\n\n点击确认后将立即执行删除操作！`,
            showCancelButton: true,
            confirmButtonText: '立即删除',
            cancelButtonText: '取消'
          })
            .then(() => resolve(true))
            .catch(() => resolve(false));
        })
        .catch(() => resolve(false));
    });
  };

  const handleDeleteHost = async () => {
    if (!hostMid || downloading || deleting) return;
    const mid = String(hostMid);
    const name = hostInfo?.up_name || `UID ${mid}`;
    const confirmed = await confirmDelete(mid, name);
    if (!confirmed) return;
    await executeDelete(mid, name, true);
  };

  const executeDelete = async (mid, name, clearSelection) => {
    try {
      deleting = true;
      addLog(`Delete requested for ${name} (MID: ${mid})`);
      await deleteDynamicSpace(mid);
      addLog(`Delete success for ${name} (MID: ${mid})`);

      if (clearSelection) {
        // 清空本地列表、选择状态并刷新
        items = [];
        offset = 0;
        total = 0;
        noMore = true;
        hostInfo = null;
        hostMid = '';
        inputMid = '';
      }

      await loadHosts();
    } catch (e) {
      const errorMsg = e?.message || e;
      addLog(`delete error: ${errorMsg}`);
      showDialog({
        title: '删除失败',
        message: `删除 ${name} 失败：\n${errorMsg}`,
        confirmButtonText: '确定'
      });
    } finally {
      deleting = false;
    }
  };

  const isVideoDynamic = (it) => {
    // 有 bvid 即视为视频动态；或 type 包含 VIDEO
    if (it?.bvid) return true;
    const t = String(it?.type || '');
    return t.includes('VIDEO') || t.includes('AV');
  };

  const handleDynamicDeleted = (idStr) => {
    // 从列表中移除已删除的动态
    items = items.filter((it) => it.id_str !== idStr);
    selectedIds = selectedIds.filter((id) => id !== idStr);
    total = Math.max(0, total - 1);
    addLog(`已删除动态 ${idStr}`);
  };

  const loadMore = async () => {
    if (loadingMore || noMore) return;
    loadingMore = true;
    try {
      await refreshList(false);
    } finally {
      loadingMore = false;
    }
  };

  const loadAll = async () => {
    if (loadingAll || noMore) return;
    loadingAll = true;
    try {
      while (!noMore) {
        await refreshList(false);
        // 防止请求过快
        await new Promise((r) => setTimeout(r, 100));
      }
    } finally {
      loadingAll = false;
    }
  };

  const toggleSelectAll = () => {
    if (selectAll) {
      selectedIds = items.map((it) => it.id_str);
    } else {
      selectedIds = [];
    }
  };

  const batchDelete = async () => {
    if (selectedIds.length === 0) return;
    const confirmed = await confirmDialog({
      title: '批量删除动态',
      message: `确定要删除选中的 ${selectedIds.length} 条动态吗？此操作不可恢复。`,
      danger: true,
      confirmText: '删除'
    });
    if (!confirmed) return;

    addLog(`开始批量删除 ${selectedIds.length} 条动态...`);
    let deletedCount = 0;
    let failedCount = 0;

    for (const idStr of selectedIds) {
      try {
        await deleteDynamicItem(idStr);
        deletedCount++;
      } catch {
        failedCount++;
      }
    }

    // 从列表中移除已删除的动态
    const deletedSet = new Set(selectedIds);
    items = items.filter((it) => !deletedSet.has(it.id_str));
    total = Math.max(0, total - deletedCount);
    selectedIds = [];
    selectAll = false;

    addLog(
      `批量删除完成：成功 ${deletedCount} 条${failedCount > 0 ? `，失败 ${failedCount} 条` : ''}`
    );
  };

  onDestroy(() => {
    closeSSE();
    if (queryTimer) clearTimeout(queryTimer);
  });

  // 监听输入，1秒后自动查询
  const watch0Source = () => inputMid;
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
      ((val) => {
        const mid = String(val || '').trim();
        if (!mid) return;
        if (queryTimer) clearTimeout(queryTimer);
        queryTimer = setTimeout(async () => {
          if (hostMid !== mid) {
            hostMid = mid;
            await fetchHostInfo(mid);
            await refreshList(true);
          }
        }, 1000);
      })(watch0Next)
    );
  });

  // 立即触发查询（供按回车使用）
  const triggerQueryNow = async () => {
    const mid = String(inputMid || '').trim();
    if (!mid) return;
    if (queryTimer) clearTimeout(queryTimer);
    if (hostMid !== mid) {
      hostMid = mid;
      await fetchHostInfo(mid);
      await refreshList(true);
    }
  };

  // 初始化加载UP列表
  loadHosts();
</script>

<div class="space-y-4">
  <div class="glass-card p-4">
    <div class="flex items-center space-x-3">
      <div class="flex-1">
        <SimpleSearchBar
          class="w-full"
          modelValue={inputMid}
          placeholder="输入用户 MID"
          onUpdateModelValue={(v) => (inputMid = v)}
          onSearch={(e, ...rest) => {
            triggerQueryNow(e, ...rest);
          }}
        />
      </div>
      <button
        class="rounded-md bg-green-600 px-4 py-2 text-white hover:opacity-90 disabled:opacity-50"
        disabled={!canStartDownload}
        onclick={(e, ...rest) => {
          handleStartDownload(e, ...rest);
        }}
      >
        下载
      </button><button
        class="rounded-md bg-gray-700 px-4 py-2 text-white hover:opacity-90 disabled:opacity-50"
        disabled={!downloading}
        onclick={(e, ...rest) => {
          handleStop(e, ...rest);
        }}
      >
        停止
      </button>
    </div>
    <div class="mt-3 border-t border-gray-200 pt-3 dark:border-gray-700">
      <div class="mb-2 text-xs text-gray-500 dark:text-gray-400">
        获取动态类型（不选则全部获取）
      </div>
      <div class="flex flex-wrap gap-2">
        {#each dynamicTypeOptions as dt (dt.value)}
          <label class="flex cursor-pointer items-center space-x-1">
            <input
              class="h-3.5 w-3.5 rounded border-gray-300 bg-gray-100 text-green-600 focus:ring-green-500 dark:border-gray-600 dark:bg-gray-700"
              bind:group={selectedDynamicTypes}
              type="checkbox"
              value={dt.value}
              disabled={downloading}
            /><span class="text-xs text-gray-700 dark:text-gray-300">{dt.label}</span>
          </label>
        {/each}
      </div>
    </div>
  </div>
  {#if hostInfo}
    <div class="glass-card flex items-center space-x-4 p-4">
      <img class="h-14 w-14 rounded-full border object-cover" src={hostFaceUrl} alt="face" />
      <div class="min-w-0 flex-1">
        <div class="truncate text-base font-medium">
          {hostInfo.up_name || `UID ${hostInfo.host_mid}`}
        </div>
        <div class="text-xs text-gray-500 dark:text-gray-400">
          动态数：{hostInfo.item_count} · 核心数：{hostInfo.core_count}
        </div>
        <div class="text-xs text-gray-400 dark:text-gray-500">
          最近发布时间：{formatTs(hostInfo.last_publish_ts)} · 最近抓取：{formatTs(
            hostInfo.last_fetch_time
          )}
        </div>
      </div>
      <button
        class="rounded-md bg-green-600 px-3 py-1.5 text-white hover:opacity-90 disabled:opacity-50"
        disabled={!canStartDownload}
        onclick={(e, ...rest) => {
          handleStartDownload(e, ...rest);
        }}
      >
        下载
      </button><button
        class="ml-2 rounded-md bg-red-600 px-3 py-1.5 text-white hover:opacity-90 disabled:opacity-50"
        disabled={!hostMid || downloading || deleting}
        onclick={(e, ...rest) => {
          handleDeleteHost(e, ...rest);
        }}
      >
        删除
      </button>
    </div>
  {/if}
  <div class="glass-card p-4">
    <div class="mb-3 flex items-center justify-between">
      <div class="text-sm font-medium">已抓取的UP</div>
      <button
        class="text-xs text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-300"
        onclick={(e, ...rest) => {
          loadHosts(e, ...rest);
        }}
      >
        刷新
      </button>
    </div>
    {#if hostsLoading}
      <div class="text-xs text-gray-400">加载中...</div>
    {:else}
      <div>
        {#if hosts.length}
          <div
            class="grid grid-cols-1 gap-4 sm:grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-3"
          >
            {#each hosts as h (h.host_mid)}
              <div
                class="group flex cursor-pointer items-center space-x-2 rounded-md border p-2 hover:border-accent dark:border-gray-700"
                onclick={(_e) => {
                  selectHost(h.host_mid);
                }}
              >
                <img
                  class="h-9 w-9 rounded-full border object-cover"
                  src={h.face_path
                    ? h.face_path.startsWith('http')
                      ? normalizeImageUrl(h.face_path)
                      : toStaticUrl(h.face_path)
                    : ''}
                  alt="face"
                  loading="lazy"
                />
                <div class="min-w-0 flex-1">
                  <div class="truncate text-xs font-medium">{h.up_name || h.host_mid}</div>
                  <div class="truncate text-[0.6875rem] text-gray-500">
                    动态：{h.item_count} · 抓取：{formatTs(h.last_fetch_time)}
                  </div>
                </div>
              </div>
            {/each}
          </div>
        {:else}
          <div class="text-xs text-gray-400">暂无数据</div>
        {/if}
      </div>
    {/if}
  </div>
  {#if downloading || logs.length}
    <div class="glass-card p-4">
      <div class="flex items-center justify-between">
        <div class="text-sm font-medium">实时日志</div>
        <button
          class="text-xs text-gray-500 hover:text-gray-700"
          onclick={(_e) => {
            logs = [];
          }}
        >
          清空
        </button>
      </div>
      <div
        class="mt-2 h-40 overflow-auto rounded border bg-gray-50 p-2 text-xs whitespace-pre-wrap dark:border-gray-700 dark:bg-gray-900"
        bind:this={logsContainer}
      >
        {#if logs.length}
          {#each logs as line, idx (idx)}
            <div class="text-gray-700 dark:text-gray-300">{line}</div>
          {/each}
        {:else}
          <div class="text-gray-400 dark:text-gray-500">暂无日志</div>
        {/if}
      </div>
    </div>
  {/if}{#if hostMid && items.length}
    <div class="glass-card p-4">
      <div class="mb-3 flex items-center justify-between">
        <div class="text-sm font-medium">已下载动态 ({items.length}/{total})</div>
        <div class="flex items-center space-x-2">
          {#if !noMore}
            <button
              class="rounded bg-gray-100 px-2 py-1 text-xs hover:bg-gray-200 dark:bg-gray-700 dark:hover:bg-gray-600"
              onclick={(e, ...rest) => {
                loadAll(e, ...rest);
              }}
            >
              显示全部
            </button>
          {/if}<label class="flex cursor-pointer items-center space-x-1">
            <input
              class="h-3.5 w-3.5 rounded border-gray-300 bg-gray-100 text-red-600 dark:bg-gray-700"
              checked={selectAll}
              type="checkbox"
              onchange={(e, ...rest) => {
                ((e) => {
                  selectAll = e.currentTarget.checked;
                })(e, ...rest);
                ((e, ...rest) => {
                  toggleSelectAll(e, ...rest);
                })(e, ...rest);
              }}
            /><span class="text-xs text-gray-600 dark:text-gray-400">全选</span>
          </label>{#if selectedIds.length > 0}
            <button
              class="rounded bg-red-500 px-2 py-1 text-xs text-white hover:bg-red-600"
              onclick={(e, ...rest) => {
                batchDelete(e, ...rest);
              }}
            >
              删除选中 ({selectedIds.length})
            </button>
          {/if}
        </div>
      </div>
      <div class="space-y-3">
        {#each items as it (it.id_str)}
          <div class="flex items-start">
            <input
              class="mt-3 mr-2 h-4 w-4 cursor-pointer rounded border-gray-300 bg-gray-100 text-red-600 dark:bg-gray-700"
              bind:group={selectedIds}
              type="checkbox"
              value={it.id_str}
            />
            <div class="min-w-0 flex-1">
              {#if isVideoDynamic(it)}
                <DynamicCardVideo
                  item={it}
                  faceUrl={hostFaceUrl}
                  onDeleted={(e, ...rest) => {
                    handleDynamicDeleted(e, ...rest);
                  }}
                />
              {:else}
                <DynamicCardNormal
                  item={it}
                  faceUrl={hostFaceUrl}
                  onDeleted={(e, ...rest) => {
                    handleDynamicDeleted(e, ...rest);
                  }}
                />
              {/if}
            </div>
          </div>
        {/each}
      </div>
      {#if loadingAll}
        <div class="mt-3 text-center text-xs text-gray-500">加载中，请稍候...</div>
      {/if}
      <div class="mt-3 flex justify-center">
        <button
          class="rounded border border-gray-200 bg-white px-3 py-1.5 text-sm text-gray-700 hover:bg-gray-50 disabled:opacity-50 dark:border-gray-700 dark:bg-gray-800 dark:text-gray-300 dark:hover:bg-gray-700"
          disabled={loadingMore || noMore}
          onclick={(e, ...rest) => {
            loadMore(e, ...rest);
          }}
        >
          {noMore ? '没有更多了' : loadingMore ? '加载中...' : '加载更多'}
        </button>
      </div>
    </div>
  {/if}
</div>
