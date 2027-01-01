<script>
  import { untrack } from 'svelte';
  import { showNotify } from '~/lib/vant-shim.svelte';
  import SelectDialog from './SelectDialog.svelte';
  import {
    createSchedulerTask,
    updateSchedulerTask,
    getSchedulerTaskDetail,
    getAvailableEndpoints,
    addSubTask,
    getPopularCleanupYears
  } from '~/utils/api';

  let {
    show = false,
    isEditing = false,
    taskId = '',
    parentTaskId = '',
    tasks = [],
    currentTask: _currentTask = null,
    onUpdateShow = undefined,
    onTaskSaved = undefined
  } = $props();

  const form = $state({
    task_id: '',
    name: '',
    endpoint: '',
    method: '',
    params: {},
    schedule_type: 'daily',
    schedule_time: '00:00',
    interval: 1,
    unit: 'hours',
    depends_on: [],
    enabled: true,
    sub_tasks: []
  });

  let showApiSelector = $state(false);
  let showDependencySelector = $state(false);
  let selectedEndpoint = $state('');
  let availableEndpoints = $state([]);

  const POPULAR_CLEANUP_ENDPOINT_PATH = '/bilibili/popular/cleanup';
  let popularCleanupYears = $state([]);
  let popularCleanupDefaultYear = $state(null);
  let popularCleanupYearsLoading = $state(false);
  let popularCleanupYearTouched = $state(false);

  const parseEndpointUrlParts = (endpoint) => {
    const raw = (endpoint || '').trim();
    if (!raw) return { path: '', searchParams: new URLSearchParams() };
    try {
      const url = new URL(raw, 'http://placeholder');
      return { path: url.pathname || '', searchParams: url.searchParams || new URLSearchParams() };
    } catch {
      const [pathPart, queryPart] = raw.split('?');
      return { path: (pathPart || raw).trim(), searchParams: new URLSearchParams(queryPart || '') };
    }
  };

  const normalizeEndpointPath = (path) => {
    let normalized = (path || '').trim();
    if (!normalized) return '';
    if (!normalized.startsWith('/')) normalized = `/${normalized}`;
    return normalized.replace(/\/+$/, '') || '/';
  };

  let isPopularCleanupEndpoint = $derived.by(() => {
    const normalized = normalizeEndpointPath(parseEndpointUrlParts(form.endpoint).path);
    return (
      normalized === POPULAR_CLEANUP_ENDPOINT_PATH ||
      normalized.endsWith(POPULAR_CLEANUP_ENDPOINT_PATH)
    );
  });

  const __get_popularCleanupYear = () => form.params?.year ?? null;
  const __set_popularCleanupYear = (year) => {
    popularCleanupYearTouched = true;
    if (year === null || year === undefined || year === '') {
      delete form.params.year;
      return;
    }
    form.params.year = year;
  };
  let popularCleanupYear = $derived.by(__get_popularCleanupYear);

  let popularCleanupYearOptions = $derived.by(() => {
    const years = Array.isArray(popularCleanupYears) ? [...popularCleanupYears] : [];
    const current = form.params?.year;
    const n = typeof current === 'string' ? Number.parseInt(current, 10) : current;
    if (Number.isFinite(n) && !years.includes(n)) years.push(n);
    return years.filter((y) => Number.isFinite(y)).sort((a, b) => b - a);
  });

  const fetchPopularCleanupYears = async () => {
    if (popularCleanupYearsLoading) return;
    popularCleanupYearsLoading = true;
    try {
      const response = await getPopularCleanupYears();
      if (response.data?.status === 'success') {
        popularCleanupYears = Array.isArray(response.data.data) ? response.data.data : [];
        popularCleanupDefaultYear = response.data.default_year ?? null;
        if (
          isPopularCleanupEndpoint &&
          !isEditing &&
          !popularCleanupYearTouched &&
          !('year' in form.params) &&
          popularCleanupDefaultYear !== null
        ) {
          form.params.year = popularCleanupDefaultYear;
        }
      }
    } catch {
      // 可选年份列表获取失败时保持为空，仅影响默认年份预填
    }
    popularCleanupYearsLoading = false;
  };

  const getTaskName = (taskId) => {
    const task = tasks.find((t) => t.task_id === taskId);
    return task?.config?.name || taskId;
  };

  const removeTask = (taskId) => {
    form.depends_on = form.depends_on.filter((id) => id !== taskId);
  };

  const handleApiSelect = (endpoint) => {
    if (!endpoint) return;
    let endpointPath = endpoint.path || '';
    if (!endpointPath && endpoint.operationId) {
      const found = availableEndpoints.find((e) => e.operationId === endpoint.operationId);
      if (found && found.path) {
        endpointPath = found.path;
      }
    }
    if (!endpointPath && endpoint.id) {
      const found = availableEndpoints.find(
        (e) => e.operationId === endpoint.id || e.path === endpoint.id
      );
      if (found && found.path) {
        endpointPath = found.path;
      }
    }
    if (endpointPath && !endpointPath.startsWith('/')) {
      endpointPath = '/' + endpointPath;
    }
    form.endpoint = endpointPath;
    form.method = endpoint.method || 'GET';
    form.task_id = endpoint.operationId || endpoint.id || '';
    if (!form.name.trim()) {
      form.name = endpoint.name || endpoint.summary || '';
    }
  };

  const loadEndpoints = async () => {
    try {
      const response = await getAvailableEndpoints();
      if (response.data?.status === 'success' && Array.isArray(response.data.endpoints)) {
        availableEndpoints = response.data.endpoints;
      }
    } catch {
      // 端点目录获取失败时下拉保持为空，用户仍可手动输入
    }
  };

  const loadTaskData = async () => {
    if (!taskId) return;
    try {
      const response = await getSchedulerTaskDetail(taskId);
      if (response.data?.status === 'success' && response.data.tasks?.length > 0) {
        const task = response.data.tasks[0];
        form.task_id = task.task_id || '';
        form.name = task.config?.name || '';
        form.endpoint = task.config?.endpoint || '';
        form.method = task.config?.method || 'GET';
        form.params = task.config?.params || {};
        form.schedule_type = task.config?.schedule_type || 'daily';
        form.schedule_time = task.config?.schedule_time || '00:00';
        form.interval = task.config?.interval_value || 1;
        form.unit = task.config?.interval_unit || 'hours';
        form.depends_on = task.config?.depends_on || [];
        form.enabled = task.config?.enabled !== false;
      }
    } catch {
      // 任务详情加载失败时表单保持空白，由用户手动填写
    }
  };

  const validateForm = () => {
    if (!form.task_id.trim()) {
      showNotify({ type: 'warning', message: '请输入任务ID' });
      return false;
    }
    if (!form.name.trim()) {
      showNotify({ type: 'warning', message: '请输入任务名称' });
      return false;
    }
    if (!form.endpoint.trim()) {
      showNotify({ type: 'warning', message: '请选择API端点' });
      return false;
    }
    return true;
  };

  const submitForm = async () => {
    if (!validateForm()) return;

    const taskData = {
      task_id: form.task_id.trim(),
      name: form.name.trim(),
      endpoint: form.endpoint.trim(),
      method: form.method,
      params: { ...form.params },
      schedule_type: form.schedule_type,
      schedule_time: form.schedule_time,
      interval_value: form.interval,
      interval_unit: form.unit,
      depends_on: form.depends_on,
      enabled: form.enabled
    };

    try {
      let response;
      if (isEditing) {
        response = await updateSchedulerTask(taskId, taskData);
      } else if (parentTaskId) {
        response = await addSubTask(parentTaskId, taskData);
      } else {
        response = await createSchedulerTask(taskData);
      }

      if (response.data?.status === 'success') {
        showNotify({ type: 'success', message: isEditing ? '修改成功' : '创建成功' });
        onUpdateShow?.(false);
        onTaskSaved?.();
      } else {
        showNotify({ type: 'danger', message: response.data?.message || '操作失败' });
      }
    } catch (error) {
      showNotify({
        type: 'danger',
        message: error.response?.data?.message || error.message || '操作失败'
      });
    }
  };

  const cancel = () => {
    onUpdateShow?.(false);
  };

  const watch0Source = () => show;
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
      (async (val) => {
        if (val) {
          await loadEndpoints();
          if (isEditing && taskId) {
            await loadTaskData();
          } else {
            Object.assign(form, {
              task_id: '',
              name: '',
              endpoint: '',
              method: '',
              params: {},
              schedule_type: parentTaskId ? 'chain' : 'daily',
              schedule_time: '00:00',
              interval: 1,
              unit: 'hours',
              depends_on: parentTaskId ? [] : [],
              enabled: true
            });
          }
          if (isPopularCleanupEndpoint) fetchPopularCleanupYears();
        }
      })(watch0Next)
    );
  });
</script>

{#if show}
  <div class="fixed inset-0 z-[9999] flex items-center justify-center">
    <div
      class="fixed inset-0 bg-black/60"
      onclick={(e, ...rest) => {
        cancel(e, ...rest);
      }}
    ></div>
    <div
      class="relative z-10 mx-4 flex max-h-[90vh] w-full max-w-lg flex-col rounded-2xl bg-white shadow-2xl dark:bg-gray-800"
    >
      <div
        class="flex items-center justify-between border-b border-gray-100 px-5 py-4 dark:border-gray-700"
      >
        <div class="flex items-center gap-2.5">
          <div class="flex h-8 w-8 items-center justify-center rounded-xl bg-accent/10">
            <svg
              class="h-4 w-4 text-accent"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
              stroke-width="2"
            >
              {#if isEditing}
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  d="M16.862 4.487l1.687-1.688a1.875 1.875 0 112.652 2.652L10.582 16.07a4.5 4.5 0 01-1.897 1.13L6 18l.8-2.685a4.5 4.5 0 011.13-1.897l8.932-8.931zm0 0L19.5 7.125M18 14v4.75A2.25 2.25 0 0115.75 21H5.25A2.25 2.25 0 013 18.75V8.25A2.25 2.25 0 015.25 6H10"
                ></path>
              {:else}
                <path stroke-linecap="round" stroke-linejoin="round" d="M12 4v16m8-8H4"></path>
              {/if}
            </svg>
          </div>
          <div>
            <h3 class="text-sm font-semibold text-gray-900 dark:text-gray-100">
              {isEditing ? '编辑任务' : parentTaskId ? '添加子任务' : '新建任务'}
            </h3>
            <p class="text-[0.6875rem] text-gray-500 dark:text-gray-400">
              {isEditing ? '修改任务配置' : parentTaskId ? '创建链式子任务' : '配置定时执行任务'}
            </p>
          </div>
        </div>
        <button
          class="flex h-7 w-7 items-center justify-center rounded-lg text-gray-400 transition-colors hover:bg-gray-100 hover:text-gray-600 dark:hover:bg-gray-700 dark:hover:text-gray-300"
          onclick={(e, ...rest) => {
            cancel(e, ...rest);
          }}
        >
          <svg
            class="h-4 w-4"
            fill="none"
            viewBox="0 0 24 24"
            stroke="currentColor"
            stroke-width="2"
          >
            <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12"></path>
          </svg>
        </button>
      </div>
      <form
        class="flex-1 space-y-4 overflow-y-auto px-5 py-4"
        onsubmit={(e, ...rest) => {
          e.preventDefault();
          submitForm(e, ...rest);
        }}
      >
        <div>
          <h4
            class="mb-2 text-xs font-semibold tracking-wider text-gray-500 uppercase dark:text-gray-400"
          >
            基本信息
          </h4>
          <div class="space-y-3">
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">
                任务 ID
              </label><input
                class="w-full rounded-xl border border-gray-200 bg-gray-50 px-3 py-2 text-sm text-gray-900 transition-all focus:border-accent focus:ring-2 focus:ring-accent/30 focus:outline-none disabled:opacity-50 dark:border-gray-600 dark:bg-gray-700/50 dark:text-gray-100"
                bind:value={form.task_id}
                type="text"
                disabled={isEditing}
                placeholder="选择端点后自动填充"
                required
              />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">
                任务名称 <span class="text-accent">*</span>
              </label><input
                class="w-full rounded-xl border border-gray-200 bg-gray-50 px-3 py-2 text-sm text-gray-900 transition-all focus:border-accent focus:ring-2 focus:ring-accent/30 focus:outline-none dark:border-gray-600 dark:bg-gray-700/50 dark:text-gray-100"
                bind:value={form.name}
                type="text"
                placeholder="例如：获取B站历史记录"
                required
              />
            </div>
          </div>
        </div>
        <div>
          <h4
            class="mb-2 text-xs font-semibold tracking-wider text-gray-500 uppercase dark:text-gray-400"
          >
            API 设置
          </h4>
          <div class="space-y-3">
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">
                API 端点 <span class="text-accent">*</span>
              </label><button
                class="w-full rounded-xl border border-gray-200 bg-gray-50 px-3 py-2 text-left text-sm text-gray-900 transition-all focus:border-accent focus:ring-2 focus:ring-accent/30 focus:outline-none dark:border-gray-600 dark:bg-gray-700/50 dark:text-gray-100"
                type="button"
                onclick={(_e) => {
                  showApiSelector = true;
                }}
              >
                {form.endpoint || '选择 API 端点...'}
              </button>
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">
                请求方法
              </label><input
                class="w-full rounded-xl border border-gray-200 bg-gray-100 px-3 py-2 text-sm text-gray-500 dark:border-gray-600 dark:bg-gray-700/30 dark:text-gray-400"
                bind:value={form.method}
                type="text"
                disabled
              />
            </div>
          </div>
        </div>
        {#if isPopularCleanupEndpoint}
          <div>
            <h4
              class="mb-2 text-xs font-semibold tracking-wider text-gray-500 uppercase dark:text-gray-400"
            >
              热门视频清理
            </h4>
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">
                清理年份
              </label><select
                class="w-full rounded-xl border border-gray-200 bg-gray-50 px-3 py-2 text-sm text-gray-900 transition-all focus:border-accent focus:ring-2 focus:ring-accent/30 focus:outline-none disabled:opacity-50 dark:border-gray-600 dark:bg-gray-700/50 dark:text-gray-100"
                value={popularCleanupYear}
                disabled={popularCleanupYearsLoading}
                onchange={(e) => {
                  __set_popularCleanupYear(
                    e.currentTarget.value === 'null' ? null : e.currentTarget.value
                  );
                }}
              >
                <option value={null}>
                  全部年份
                </option>{#each popularCleanupYearOptions as year (year)}
                  <option value={year}>{year}</option>
                {/each}
              </select>{#if popularCleanupDefaultYear}
                <p class="mt-1 text-[0.6875rem] text-gray-400">建议：{popularCleanupDefaultYear}</p>
              {/if}
            </div>
          </div>
        {/if}
        <div>
          <h4
            class="mb-2 text-xs font-semibold tracking-wider text-gray-500 uppercase dark:text-gray-400"
          >
            调度设置
          </h4>
          <div class="space-y-3">
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">
                调度类型 <span class="text-accent">*</span>
              </label><select
                class="w-full rounded-xl border border-gray-200 bg-gray-50 px-3 py-2 text-sm text-gray-900 transition-all focus:border-accent focus:ring-2 focus:ring-accent/30 focus:outline-none disabled:opacity-50 dark:border-gray-600 dark:bg-gray-700/50 dark:text-gray-100"
                bind:value={form.schedule_type}
                disabled={!!parentTaskId}
                required
              >
                {#if !parentTaskId}
                  <option value="daily">每日执行</option>
                {/if}{#if !parentTaskId}
                  <option value="interval">间隔执行</option>
                {/if}<option value="chain">链式依赖</option>
              </select>
            </div>
            {#if form.schedule_type === 'daily' && !parentTaskId}
              <div>
                <label class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">
                  执行时间 <span class="text-accent">*</span>
                </label><input
                  class="w-full rounded-xl border border-gray-200 bg-gray-50 px-3 py-2 text-sm text-gray-900 transition-all focus:border-accent focus:ring-2 focus:ring-accent/30 focus:outline-none dark:border-gray-600 dark:bg-gray-700/50 dark:text-gray-100"
                  bind:value={form.schedule_time}
                  type="time"
                  required
                />
              </div>
            {/if}{#if form.schedule_type === 'interval' && !parentTaskId}
              <div class="grid grid-cols-2 gap-3">
                <div>
                  <label class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">
                    间隔 <span class="text-accent">*</span>
                  </label><input
                    class="w-full rounded-xl border border-gray-200 bg-gray-50 px-3 py-2 text-sm text-gray-900 transition-all focus:border-accent focus:ring-2 focus:ring-accent/30 focus:outline-none dark:border-gray-600 dark:bg-gray-700/50 dark:text-gray-100"
                    value={form.interval}
                    type="number"
                    min="1"
                    required
                    oninput={(e) => {
                      form.interval = Number(e.currentTarget.value);
                    }}
                  />
                </div>
                <div>
                  <label class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">
                    单位 <span class="text-accent">*</span>
                  </label><select
                    class="w-full rounded-xl border border-gray-200 bg-gray-50 px-3 py-2 text-sm text-gray-900 transition-all focus:border-accent focus:ring-2 focus:ring-accent/30 focus:outline-none dark:border-gray-600 dark:bg-gray-700/50 dark:text-gray-100"
                    bind:value={form.unit}
                    required
                  >
                    <option value="minutes">分钟</option><option value="hours">小时</option><option
                      value="days"
                    >
                      天
                    </option><option value="months">月</option><option value="years">年</option>
                  </select>
                </div>
              </div>
            {/if}
          </div>
        </div>
        <div>
          <h4
            class="mb-2 text-xs font-semibold tracking-wider text-gray-500 uppercase dark:text-gray-400"
          >
            依赖任务
          </h4>
          <button
            class="min-h-[2.5rem] w-full rounded-xl border border-gray-200 bg-gray-50 px-3 py-2 text-left text-sm text-gray-900 transition-all focus:border-accent focus:ring-2 focus:ring-accent/30 focus:outline-none disabled:opacity-50 dark:border-gray-600 dark:bg-gray-700/50 dark:text-gray-100"
            type="button"
            disabled={!!parentTaskId || isEditing}
            onclick={(_e) => {
              showDependencySelector = true;
            }}
          >
            {#if form.depends_on.length === 0}
              <div class="text-gray-400">
                {parentTaskId ? '自动依赖父任务' : isEditing ? '不可修改' : '选择依赖任务...'}
              </div>
            {:else}
              <div class="flex flex-wrap gap-1">
                {#each form.depends_on as depId (depId)}
                  <span
                    class="inline-flex items-center gap-1 rounded-full bg-accent/10 px-2 py-0.5 text-xs text-accent"
                  >
                    {getTaskName(depId)}
                    {#if !parentTaskId && !isEditing}
                      <button
                        class="hover:text-accent/70"
                        type="button"
                        onclick={(e) => {
                          e.stopPropagation();
                          removeTask(depId);
                        }}
                      >
                        <svg
                          class="h-3 w-3"
                          fill="none"
                          viewBox="0 0 24 24"
                          stroke="currentColor"
                          stroke-width="2"
                        >
                          <path
                            stroke-linecap="round"
                            stroke-linejoin="round"
                            d="M6 18L18 6M6 6l12 12"
                          ></path>
                        </svg>
                      </button>
                    {/if}
                  </span>
                {/each}
              </div>
            {/if}
          </button>
        </div>
      </form>
      <div
        class="flex items-center justify-end gap-2 border-t border-gray-100 px-5 py-3 dark:border-gray-700"
      >
        <button
          class="rounded-xl bg-gray-100 px-4 py-2 text-sm font-medium text-gray-700 transition-colors hover:bg-gray-200 dark:bg-gray-700 dark:text-gray-300 dark:hover:bg-gray-600"
          type="button"
          onclick={(e, ...rest) => {
            cancel(e, ...rest);
          }}
        >
          取消
        </button><button
          class="rounded-xl bg-accent px-4 py-2 text-sm font-medium text-white shadow-sm transition-colors hover:bg-accent/90"
          type="submit"
          onclick={(e, ...rest) => {
            submitForm(e, ...rest);
          }}
        >
          {isEditing ? '保存修改' : '创建任务'}
        </button>
      </div>
    </div>
  </div>
{/if}<SelectDialog
  show={showApiSelector}
  selected={selectedEndpoint}
  title="选择API端点"
  items={availableEndpoints}
  showMethodFilter={true}
  searchPlaceholder="搜索API端点..."
  groupBy="tags"
  idField="id"
  nameField="name"
  descriptionField="description"
  onUpdateShow={(v) => (showApiSelector = v)}
  onUpdateSelected={(v) => (selectedEndpoint = v)}
  onSelect={(e, ...rest) => {
    handleApiSelect(e, ...rest);
  }}
/><SelectDialog
  show={showDependencySelector}
  selected={form.depends_on}
  title="选择依赖任务"
  items={availableEndpoints}
  multiple={false}
  showMethodFilter={true}
  searchPlaceholder="搜索任务..."
  groupBy="tags"
  idField="operationId"
  nameField="summary"
  descriptionField="path"
  onUpdateShow={(v) => (showDependencySelector = v)}
  onUpdateSelected={(v) => (form.depends_on = v)}
/>
