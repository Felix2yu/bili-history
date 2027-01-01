<script>
  import { onMount } from 'svelte';
  import { getAllRemarks, updateVideoRemark, batchGetRemarks } from '~/utils/api';
  import { showNotify } from '~/lib/vant-shim.svelte';
  import Pagination from '../Pagination.svelte';
  import { normalizeImageUrl } from '~/utils/imageUrl.js';
  import { formatDuration, formatTimestamp } from '~/utils/format';
  import { toStyle } from '~/utils/dom';
  import { goto } from '$app/navigation';
  import VantField from '~/lib/VantField.svelte';
  // 状态管理
  let page = $state(1);
  let totalPages = $state(1);
  let total = $state(0);
  let remarkRecords = $state([]);

  // 获取备注列表
  const fetchRemarks = async () => {
    try {
      const response = await getAllRemarks(page, 12); // 每页显示12条
      if (response.data.status === 'success') {
        const records = response.data.data.records;
        // 构建批量查询请求
        const batchRecords = records.map((record) => ({
          bvid: record.bvid,
          view_at: record.view_at
        }));

        // 批量获取备注信息
        const remarksResponse = await batchGetRemarks(batchRecords);
        if (remarksResponse.data.status === 'success') {
          remarkRecords = records.map((record) => {
            const key = `${record.bvid}_${record.view_at}`;
            const remarkData = remarksResponse.data.data[key] || {};
            return {
              ...record,
              remark: remarkData.remark || '',
              remark_time: remarkData.remark_time,
              originalRemark: remarkData.remark || '' // 保存原始备注内容
            };
          });
        }

        totalPages = Math.ceil(response.data.data.total / response.data.data.size);
        total = response.data.data.total;
      } else {
        throw new Error(response.data.message || '获取备注列表失败');
      }
    } catch (error) {
      showNotify({
        type: 'danger',
        message: error.message
      });
    }
  };

  // 处理分页变化
  const handlePageChange = (newPage) => {
    page = newPage;
    fetchRemarks();
  };

  // 打开视频
  const openVideo = (record) => {
    const url = `https://www.bilibili.com/video/${record.bvid}`;
    window.open(url, '_blank');
  };

  // 获取进度条宽度
  const getProgressWidth = (progress, duration) => {
    if (progress === -1) return '100%';
    if (duration === 0) return '0%';
    return `${(progress / duration) * 100}%`;
  };

  // 格式化备注时间
  const formatRemarkTime = (timestamp) => {
    if (!timestamp) return '';
    const date = new Date(timestamp * 1000);
    return date.toLocaleString('zh-CN', {
      year: 'numeric',
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit'
    });
  };

  // 处理备注更新
  const handleRemarkUpdate = async (record) => {
    const newValue = record.remark;
    if (newValue === record.originalRemark) return;

    try {
      const response = await updateVideoRemark(record.bvid, record.view_at, newValue);
      if (response.data.status === 'success') {
        record.originalRemark = newValue;
        record.remark_time = response.data.data.remark_time; // 更新备注时间
        showNotify({
          type: 'success',
          message: '备注已更新'
        });
      } else {
        throw new Error(response.data.message);
      }
    } catch (error) {
      showNotify({
        type: 'danger',
        message: error.message
      });
      // 恢复原值
      record.remark = record.originalRemark;
    }
  };

  // 组件挂载时获取数据
  onMount(() => {
    fetchRemarks();
  });

  // 默认导出
</script>

<div>
  <div class="mb-8 flex items-center justify-between">
    <div class="flex items-center space-x-3 text-gray-900 dark:text-gray-100">
      <svg class="h-7 w-7 text-accent" fill="none" viewBox="0 0 24 24" stroke="currentColor">
        <path
          stroke-linecap="round"
          stroke-linejoin="round"
          stroke-width="2"
          d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z"
        ></path>
      </svg>
      <h1 class="text-2xl font-medium">我的备注</h1>
    </div>
    <div class="text-sm text-gray-500 dark:text-gray-400">共 {total} 条备注</div>
  </div>
  {#if remarkRecords.length > 0}
    <div class="grid grid-cols-1 gap-6">
      {#each remarkRecords as record (record.bvid + record.view_at)}
        <div class="glass-card-hover overflow-hidden">
          <div class="flex space-x-6 p-4">
            <div class="w-64 flex-shrink-0">
              <div class="relative mb-3 aspect-video w-full overflow-hidden rounded-lg">
                <img
                  class="h-full w-full object-cover"
                  src={normalizeImageUrl(record.cover)}
                  alt=""
                  loading="lazy"
                />
                <div
                  class="absolute right-2 bottom-2 rounded bg-black/70 px-2 py-1 text-xs text-white"
                >
                  {formatDuration(record.duration)}
                </div>
                <div class="absolute bottom-0 left-0 h-1 w-full bg-gray-200 dark:bg-gray-700">
                  <div
                    style={toStyle({ width: getProgressWidth(record.progress, record.duration) })}
                    class="h-full bg-accent"
                  ></div>
                </div>
              </div>
              <h3
                class="mb-2 line-clamp-2 text-sm font-medium text-gray-900 hover:line-clamp-none dark:text-gray-100"
              >
                {record.title}
              </h3>
              <div class="mb-2 flex items-center space-x-2">
                <img
                  class="h-4 w-4 rounded-full"
                  src={normalizeImageUrl(record.author_face)}
                  alt=""
                /><span class="text-xs text-gray-600 dark:text-gray-300">{record.author_name}</span>
              </div>
              <div
                class="flex items-center justify-between text-xs text-gray-400 dark:text-gray-400"
              >
                <span>{formatTimestamp(record.view_at)}</span><button
                  class="inline-flex items-center space-x-1 text-accent transition-colors duration-200 hover:text-accent/80"
                  onclick={(_e) => {
                    openVideo(record);
                  }}
                >
                  <svg class="h-3 w-3" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      stroke-width="2"
                      d="M14.752 11.168l-3.197-2.132A1 1 0 0010 9.87v4.263a1 1 0 001.555.832l3.197-2.132a1 1 0 000-1.664z"
                    ></path><path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      stroke-width="2"
                      d="M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
                    ></path>
                  </svg><span>查看视频</span>
                </button>
              </div>
            </div>
            <div class="relative min-w-0 flex-1">
              <VantField
                class="remarks-field !bg-transparent"
                modelValue={record.remark}
                type="textarea"
                rows="8"
                autosize={{ minHeight: 160 }}
                placeholder="'添加备注...'"
                onUpdateModelValue={(v) => (record.remark = v)}
                onBlur={(_e) => {
                  handleRemarkUpdate(record);
                }}
              />{#if record.remark_time}
                <div class="absolute right-2 bottom-1 text-xs text-gray-400 dark:text-gray-500">
                  最后更新: {formatRemarkTime(record.remark_time)}
                </div>
              {/if}
            </div>
          </div>
        </div>
      {/each}
    </div>
  {:else}
    <div
      class="flex flex-col items-center justify-center rounded-lg bg-white py-16 dark:bg-gray-900"
    >
      <svg
        class="mb-4 h-20 w-20 text-gray-300 dark:text-gray-600"
        fill="none"
        viewBox="0 0 24 24"
        stroke="currentColor"
      >
        <path
          stroke-linecap="round"
          stroke-linejoin="round"
          stroke-width="1.5"
          d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z"
        ></path>
      </svg>
      <h3 class="mb-2 text-xl font-medium text-gray-600 dark:text-gray-300">暂无备注</h3>
      <p class="mb-6 text-gray-500 dark:text-gray-400">当你添加备注后，将在这里显示</p>
      <button
        class="flex items-center space-x-2 rounded-md bg-accent px-4 py-2 text-white transition-colors duration-200 hover:bg-accent/90"
        onclick={(_e) => {
          void goto('/');
        }}
      >
        <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7"
          ></path>
        </svg><span>返回视频列表</span>
      </button>
    </div>
  {/if}{#if remarkRecords.length > 0}
    <div class="mt-8">
      <Pagination
        currentPage={page}
        {totalPages}
        useRouting={false}
        onPageChange={(e, ...rest) => {
          handlePageChange(e, ...rest);
        }}
      />
    </div>
  {/if}
</div>

<style>
  .line-clamp-2 {
    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    overflow: hidden;
  }

  :global(.remarks-field) {
    height: 100%;
  }

  :global(.remarks-field .van-field__control) {
    padding: 12px 16px;
    background-color: rgba(251, 114, 153, 0.03);
    border-radius: 8px;
    font-size: 0.875rem;
    line-height: 1.6;
    color: #4b5563;
    transition: all 0.2s ease;
    resize: none;
    min-height: 160px !important;
    border: 1px solid transparent;
  }

  :global(.remarks-field .van-field__control:hover) {
    background-color: rgba(251, 114, 153, 0.05);
  }

  :global(.remarks-field .van-field__control:focus) {
    background-color: rgba(251, 114, 153, 0.05);
    border-color: var(--accent);
    box-shadow: 0 0 0 2px rgba(251, 114, 153, 0.1);
    outline: none;
  }

  :global(.remarks-field .van-field__control::placeholder) {
    color: #9ca3af;
  }

  :global(.remarks-field.van-field) {
    padding: 0;
    border: none;
  }

  :global(.van-field__error-message) {
    display: none;
  }

  /* Dark mode overrides */
  :global(.dark .remarks-field .van-field__control) {
    background-color: rgba(251, 114, 153, 0.06);
    color: #e5e7eb;
    border-color: rgba(255, 255, 255, 0.08);
  }

  :global(.dark .remarks-field .van-field__control:hover) {
    background-color: rgba(251, 114, 153, 0.08);
  }

  :global(.dark .remarks-field .van-field__control:focus) {
    background-color: rgba(251, 114, 153, 0.08);
    border-color: var(--accent);
    box-shadow: 0 0 0 2px rgba(251, 114, 153, 0.15);
    outline: none;
  }

  :global(.dark .remarks-field .van-field__control::placeholder) {
    color: #9ca3af;
  }
</style>
