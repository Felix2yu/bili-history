<script>
  import { onMount, untrack } from 'svelte';
  import { syncData, getSyncResult, checkDataIntegrity, getIntegrityReport } from '~/utils/api';
  import { showNotify } from '~/lib/vant-shim.svelte';
  import { toClass, toStyle } from '~/utils/dom';
  // 定义Props

  let {
    showModal = false,
    initialTab = 'integrity',
    onUpdateShowModal = undefined,
    onSyncComplete = undefined,
    onCheckComplete = undefined
  } = $props();

  // 定义事件

  // 状态变量
  let currentTab = $state(initialTab);
  let isSyncing = $state(false);
  let isChecking = $state(false);
  let syncResult = $state(null);
  let checkResult = $state(null);
  let reportData = $state(null);

  // 格式化日期时间
  const formatDateTime = (dateTimeString) => {
    if (!dateTimeString) return '';
    const date = new Date(dateTimeString);
    return date.toLocaleString('zh-CN', {
      year: 'numeric',
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit'
    });
  };

  // 关闭模态框
  const closeModal = () => {
    onUpdateShowModal?.(false);
  };

  // 获取上次同步结果
  const fetchSyncResult = async () => {
    try {
      const response = await getSyncResult();
      if (response.data && response.data.success) {
        syncResult = response.data;
      }
    } catch (error) {
      console.error('获取状态失败:', error);
    }
  };

  // 开始同步数据
  const startSync = async () => {
    isSyncing = true;
    try {
      const response = await syncData();
      const res = response.data;

      const isSuccess =
        res && (res.success === true || (res.success === undefined && res.status === 'success'));

      if (isSuccess) {
        syncResult = res.success === true ? res : null;
        showNotify({
          type: 'success',
          message: res.message || res.data?.message || '状态刷新完成'
        });
        await fetchSyncResult();
        onSyncComplete?.(res);
      } else {
        showNotify({ type: 'danger', message: res?.message || res?.data?.message || '操作失败' });
      }
    } catch (error) {
      console.error('获取状态失败:', error);
      showNotify({ type: 'danger', message: error.response?.data?.detail || '获取状态失败' });
    } finally {
      isSyncing = false;
    }
  };

  // 开始数据完整性检查
  const startCheck = async () => {
    isChecking = true;
    try {
      const response = await checkDataIntegrity();

      if (response.data.success) {
        checkResult = response.data;

        if (response.data.message && response.data.message.includes('配置中禁用')) {
          showNotify({
            type: 'warning',
            message: '数据完整性校验已在配置中禁用，但已强制执行检查'
          });
        } else {
          showNotify({ type: 'success', message: '数据完整性检查完成' });
        }

        onCheckComplete?.(response.data);
        await fetchIntegrityReport();
      } else {
        showNotify({ type: 'danger', message: response.data.message || '检查失败' });
      }
    } catch (error) {
      console.error('数据完整性检查失败:', error);
      showNotify({ type: 'danger', message: error.response?.data?.detail || '数据完整性检查失败' });
    } finally {
      isChecking = false;
    }
  };

  // 获取完整性报告内容
  const fetchIntegrityReport = async () => {
    try {
      const response = await getIntegrityReport();
      if (response.data && response.data.data) {
        reportData = response.data.data;
      }
    } catch (error) {
      console.error('获取报告失败:', error);
    }
  };

  // 监听模态框状态变化
  const watch0Source = () => showModal;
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
      (async (newVal) => {
        if (newVal) {
          await fetchIntegrityReport();
          await fetchSyncResult();
        }
      })(watch0Next)
    );
  });

  // 监听initialTab变化
  const watch1Source = () => initialTab;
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
      ((newVal) => {
        currentTab = newVal;
      })(watch1Next)
    );
  });

  // 组件挂载时
  onMount(async () => {
    if (showModal) {
      await fetchIntegrityReport();
      await fetchSyncResult();
    }
  });
</script>

{#if showModal}
  <div class="bg-opacity-50 fixed inset-0 z-50 flex items-center justify-center bg-black">
    <div
      class="max-h-[80vh] w-full max-w-2xl overflow-y-auto rounded-lg border border-gray-200 bg-white p-6 text-gray-800 shadow-lg dark:border-gray-700 dark:bg-gray-800 dark:text-gray-100"
    >
      <div class="mb-4 flex items-center justify-between">
        <h2 class="text-xl font-bold text-gray-800 dark:text-gray-100">
          {currentTab === 'sync' ? '数据状态' : '数据完整性检查'}
        </h2>
        <button
          class="text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-300"
          onclick={(e, ...rest) => {
            closeModal(e, ...rest);
          }}
        >
          <svg class="h-6 w-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path
              stroke-linecap="round"
              stroke-linejoin="round"
              stroke-width="2"
              d="M6 18L18 6M6 6l12 12"
            ></path>
          </svg>
        </button>
      </div>
      <div class="mb-4 flex border-b">
        <button
          class={toClass(
            'px-4 py-2 text-sm font-medium transition-colors duration-200',
            currentTab === 'sync'
              ? 'border-b-2 border-pink-500 text-pink-500'
              : 'text-gray-600 hover:text-pink-400'
          )}
          onclick={(_e) => {
            currentTab = 'sync';
          }}
        >
          数据状态
        </button><button
          class={toClass(
            'px-4 py-2 text-sm font-medium transition-colors duration-200',
            currentTab === 'integrity'
              ? 'border-b-2 border-pink-500 text-pink-500'
              : 'text-gray-600 hover:text-pink-400'
          )}
          onclick={(_e) => {
            currentTab = 'integrity';
          }}
        >
          数据完整性检查
        </button>
      </div>
      {#if currentTab === 'sync'}
        <div>
          <div class="mb-4">
            <p class="mb-2 text-sm text-gray-600">查看当前数据库状态。</p>
            <button
              class="w-full rounded-md bg-pink-600 px-4 py-2 font-medium text-white shadow-sm hover:bg-pink-700 focus:ring-2 focus:ring-pink-500 focus:ring-offset-2 focus:outline-none disabled:cursor-not-allowed disabled:opacity-50"
              disabled={isSyncing}
              onclick={(e, ...rest) => {
                startSync(e, ...rest);
              }}
            >
              {#if isSyncing}
                <span class="flex items-center justify-center">
                  <svg
                    class="mr-2 -ml-1 h-4 w-4 animate-spin text-white"
                    fill="none"
                    viewBox="0 0 24 24"
                  >
                    <circle
                      class="opacity-25"
                      cx="12"
                      cy="12"
                      r="10"
                      stroke="currentColor"
                      stroke-width="4"
                    ></circle><path
                      class="opacity-75"
                      fill="currentColor"
                      d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
                    ></path>
                  </svg> 检查中...
                </span>
              {:else}
                <span>刷新状态</span>
              {/if}
            </button>
          </div>
          {#if syncResult}
            <div class="mt-6 border-t pt-4">
              <h3 class="mb-2 font-medium text-gray-900">数据库状态</h3>
              <div
                class="rounded-md border border-gray-200 bg-gray-50 p-3 dark:border-gray-700 dark:bg-gray-900"
              >
                <div class="mb-3 grid grid-cols-2 gap-2">
                  <div class="text-sm">
                    <span class="text-gray-500">检查时间：</span><span
                      class="text-gray-900 dark:text-gray-100"
                    >
                      {formatDateTime(syncResult.timestamp)}
                    </span>
                  </div>
                  <div class="text-sm">
                    <span class="text-gray-500">数据库记录：</span><span
                      class="font-medium text-gray-900 dark:text-gray-100"
                    >
                      {syncResult.total_db_records}
                    </span>
                  </div>
                </div>
                <div
                  class="rounded-md bg-green-100 p-2 text-sm text-green-800 dark:bg-green-900/30 dark:text-green-300"
                >
                  {syncResult.message}
                </div>
              </div>
            </div>
          {/if}
        </div>
      {/if}{#if currentTab === 'integrity'}
        <div>
          {#if reportData}
            <div class="mb-6">
              <div
                class="mb-4 rounded-lg border border-pink-100 bg-pink-50 p-4 dark:border-pink-800/30 dark:bg-pink-900/20"
              >
                <div class="flex items-center justify-between">
                  <div>
                    <p class="text-sm text-gray-500 dark:text-gray-400">数据库总记录</p>
                    <p class="text-2xl font-bold text-pink-600 dark:text-pink-400">
                      {reportData.total_records?.toLocaleString()}
                    </p>
                  </div>
                  <div class="text-right">
                    <p class="text-sm text-gray-500 dark:text-gray-400">数据年份</p>
                    <p class="text-2xl font-bold text-gray-800 dark:text-gray-200">
                      {reportData.years?.length || 0}
                    </p>
                  </div>
                </div>
              </div>
              {#if reportData.years && reportData.years.length}
                <div
                  class="rounded-lg border border-gray-200 bg-white p-4 dark:border-gray-700 dark:bg-gray-800"
                >
                  <h4 class="mb-3 text-sm font-medium text-gray-700 dark:text-gray-300">
                    各年份记录分布
                  </h4>
                  <div class="space-y-2">
                    {#each reportData.years as year (year.year)}
                      <div class="flex items-center gap-3">
                        <span class="w-10 text-right font-mono text-xs text-gray-500">
                          {year.year}
                        </span>
                        <div
                          class="h-5 flex-1 overflow-hidden rounded-full bg-gray-100 dark:bg-gray-700"
                        >
                          <div
                            style={toStyle({
                              width: reportData.max_year_count
                                ? (year.count / reportData.max_year_count) * 100 + '%'
                                : '0%'
                            })}
                            class={toClass(
                              'h-full rounded-full transition-all duration-500',
                              year.count === reportData.max_year_count
                                ? 'bg-pink-500'
                                : 'bg-pink-300 dark:bg-pink-600'
                            )}
                          ></div>
                        </div>
                        <span
                          class="w-20 text-right text-xs font-medium text-gray-600 dark:text-gray-400"
                        >
                          {year.count?.toLocaleString()}
                        </span>
                      </div>
                    {/each}
                  </div>
                </div>
              {/if}
            </div>
          {/if}
          <div class="mb-4">
            <button
              class="w-full rounded-md bg-pink-600 px-4 py-2 font-medium text-white shadow-sm hover:bg-pink-700 focus:ring-2 focus:ring-pink-500 focus:ring-offset-2 focus:outline-none disabled:cursor-not-allowed disabled:opacity-50"
              disabled={isChecking}
              onclick={(e, ...rest) => {
                startCheck(e, ...rest);
              }}
            >
              {#if isChecking}
                <span class="flex items-center justify-center">
                  <svg
                    class="mr-2 -ml-1 h-4 w-4 animate-spin text-white"
                    fill="none"
                    viewBox="0 0 24 24"
                  >
                    <circle
                      class="opacity-25"
                      cx="12"
                      cy="12"
                      r="10"
                      stroke="currentColor"
                      stroke-width="4"
                    ></circle><path
                      class="opacity-75"
                      fill="currentColor"
                      d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
                    ></path>
                  </svg> 检查中...
                </span>
              {:else}
                <span>刷新数据</span>
              {/if}
            </button>
          </div>
          {#if checkResult}
            <div
              class={toClass(
                'rounded-md p-2 text-sm',
                checkResult.difference === 0
                  ? 'bg-green-100 text-green-800 dark:bg-green-900/30 dark:text-green-300'
                  : 'bg-yellow-100 text-yellow-800 dark:bg-yellow-900/30 dark:text-yellow-300'
              )}
            >
              {checkResult.message}
            </div>
          {/if}
        </div>
      {/if}
    </div>
  </div>
{/if}
