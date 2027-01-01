<script>
  import { onMount, untrack } from 'svelte';
  import { useDarkMode } from '~/stores/darkMode.svelte';
  import { getHeatmapData } from '~/utils/api';
  import { toClass, toStyle } from '~/utils/dom';
  let { year } = $props();

  const { isDarkMode } = useDarkMode();
  let containerRef = $state.raw(null);
  let heatmapData = $state({});
  let tooltip = $state({ visible: false, cell: null, x: 0, y: 0 });

  const dayLabels = ['一', '二', '三', '四', '五', '六', '日'];

  // 计算年份的所有周
  let weeks = $derived.by(() => {
    const year = year;
    if (!year) return [];

    const result = [];
    // 从1月1日开始
    const startDate = new Date(Date.UTC(year, 0, 1));
    const endDate = new Date(Date.UTC(year, 11, 31));

    // 找到第一个周一 (getDay: 0=周日,1=周一...6=周六)
    let current = new Date(startDate);
    const firstDayOfWeek = current.getDay();
    // 转换为周一起始: 0=周一,6=周日
    const daysToMonday = (firstDayOfWeek + 6) % 7;
    if (daysToMonday !== 0) {
      // 回退到上一个周一
      current = new Date(current.getTime() - daysToMonday * 24 * 60 * 60 * 1000);
    }

    let lastMonth = -1;

    while (current <= endDate) {
      const weekCells = [];
      let monthLabel = '';

      // 填充一周的7天
      for (let dayOfWeek = 0; dayOfWeek < 7; dayOfWeek++) {
        const dateStr = current.toISOString().split('T')[0];
        const month = current.getMonth();

        // 如果是新的一周的第一天且月份变了，记录月份标签
        if (dayOfWeek === 0 && month !== lastMonth) {
          monthLabel = `${month + 1}月`;
          lastMonth = month;
        }

        if (current <= endDate) {
          const count = heatmapData[dateStr] || 0;
          weekCells.push({
            date: dateStr,
            count,
            weekday: dayOfWeek
          });
        } else {
          weekCells.push(null);
        }

        current = new Date(current.getTime() + 24 * 60 * 60 * 1000);
      }

      result.push({ monthLabel, cells: weekCells });
    }

    return result;
  });

  // 获取单元格颜色类
  const getCellClass = (count) => {
    if (count === 0) return 'bg-gray-100 dark:bg-gray-800';
    if (count <= 10) return isDarkMode ? 'bg-[#4B1F2C]' : 'bg-[#FFECF1]';
    if (count <= 50) return isDarkMode ? 'bg-[#7A2D47]' : 'bg-[#FFB3CA]';
    if (count <= 100) return isDarkMode ? 'bg-[#B3476A]' : 'bg-[#FF8CB0]';
    if (count <= 200) return isDarkMode ? 'bg-[#E35C8B]' : 'bg-[#FF6699]';
    return isDarkMode ? 'bg-[#FF7FA8]' : 'bg-[#E84B85]';
  };

  // 显示 tooltip
  const showTooltip = (event, cell) => {
    if (!cell) return;
    const rect = event.target.getBoundingClientRect();
    tooltip = {
      visible: true,
      cell,
      x: rect.left + rect.width / 2,
      y: rect.top - 8
    };
  };

  // 隐藏 tooltip
  const hideTooltip = () => {
    tooltip = { visible: false, cell: null, x: 0, y: 0 };
  };

  // 获取热力图数据
  const fetchHeatmapData = async () => {
    try {
      const response = await getHeatmapData(year);
      if (response.data.status === 'success') {
        heatmapData = response.data.data.data || {};
      }
    } catch (error) {
      console.error('获取热力图数据失败:', error);
    }
  };

  onMount(() => {
    fetchHeatmapData();
  });

  const watch0Source = () => year;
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
        fetchHeatmapData();
      })()
    );
  });
</script>

<div class="space-y-6">
  <div class="flex items-center justify-center space-x-6 text-sm text-gray-500 dark:text-gray-400">
    <div class="flex items-center">
      <span class="mr-1 inline-block h-3 w-3 rounded-sm bg-[#FFECF1] dark:bg-[#4B1F2C]"
      ></span><span>1-10</span>
    </div>
    <div class="flex items-center">
      <span class="mr-1 inline-block h-3 w-3 rounded-sm bg-[#FFB3CA] dark:bg-[#7A2D47]"
      ></span><span>11-50</span>
    </div>
    <div class="flex items-center">
      <span class="mr-1 inline-block h-3 w-3 rounded-sm bg-[#FF8CB0] dark:bg-[#B3476A]"
      ></span><span>51-100</span>
    </div>
    <div class="flex items-center">
      <span class="mr-1 inline-block h-3 w-3 rounded-sm bg-[#FF6699] dark:bg-[#E35C8B]"
      ></span><span>101-200</span>
    </div>
    <div class="flex items-center">
      <span class="mr-1 inline-block h-3 w-3 rounded-sm bg-[#E84B85] dark:bg-[#FF7FA8]"
      ></span><span>201+</span>
    </div>
  </div>
  <div class="overflow-x-auto" bind:this={containerRef}>
    <div class="flex w-full gap-0.5">
      <div
        class="mr-1 flex flex-shrink-0 flex-col gap-0.5 text-xs text-gray-500 dark:text-gray-400"
      >
        {#each dayLabels as day, i (i)}
          <div class="h-[14px] leading-[14px]">{i % 2 === 1 ? day : ''}</div>
        {/each}
      </div>
      {#each weeks as week, wi (wi)}
        <div class="flex min-w-[14px] flex-1 flex-col gap-0.5">
          <div
            class="h-[14px] text-center text-xs leading-[14px] whitespace-nowrap text-gray-500 dark:text-gray-400"
          >
            {week.monthLabel}
          </div>
          {#each week.cells as cell, ci (ci)}
            <div
              class={toClass(
                'h-[14px] w-full cursor-pointer rounded-[2px] transition-all duration-150',
                cell ? getCellClass(cell.count) : 'bg-gray-100 dark:bg-gray-800'
              )}
              onmouseenter={(e) => {
                showTooltip(e, cell);
              }}
              onmouseleave={(e, ...rest) => {
                hideTooltip(e, ...rest);
              }}
            ></div>
          {/each}
        </div>
      {/each}
    </div>
  </div>
  {#if tooltip.visible && tooltip.cell}
    <div
      style={toStyle({
        left: tooltip.x + 'px',
        top: tooltip.y + 'px',
        transform: 'translate(-50%, -100%)'
      })}
      class={toClass(
        'pointer-events-none fixed z-[9999] rounded-lg px-3 py-2 text-sm whitespace-nowrap shadow-lg',
        isDarkMode
          ? 'border border-gray-600 bg-gray-800 text-white'
          : 'border border-gray-200 bg-white text-gray-800'
      )}
    >
      <div class="font-medium">{tooltip.cell.date}</div>
      <div class="text-accent">{tooltip.cell.count} 个视频</div>
    </div>
  {/if}
</div>
