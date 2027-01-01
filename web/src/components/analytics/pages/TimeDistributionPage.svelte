<script>
  import { onMount } from 'svelte';
  import gsap from 'gsap';
  import VChart from '~/lib/EChart.svelte';
  import { useDarkMode } from '~/stores/darkMode.svelte';
  import { getChartColor } from '~/utils/chartColors';
  import { escapeHtml } from '~/utils/escapeHtml';
  let { viewingData } = $props();

  let weeklyChartRef = $state.raw(null);
  let seasonalChartRef = $state.raw(null);
  const { isDarkMode } = useDarkMode();

  // 周度分布配置
  let weeklyOption = $derived.by(() => {
    if (!viewingData?.weekly_stats) return {};

    const weekdays = ['周一', '周二', '周三', '周四', '周五', '周六', '周日'];
    const data = weekdays.map((day) => viewingData.weekly_stats[day] || 0);

    return {
      tooltip: {
        trigger: 'axis',
        backgroundColor: isDarkMode ? 'rgba(28, 28, 28, 0.9)' : 'rgba(255, 255, 255, 0.95)',
        borderColor: 'var(--accent)',
        textStyle: { color: isDarkMode ? '#ffffff' : '#111111' }
      },
      grid: {
        top: '15%',
        left: '3%',
        right: '4%',
        bottom: '3%',
        containLabel: true
      },
      xAxis: {
        type: 'category',
        data: weekdays,
        axisLine: { lineStyle: { color: isDarkMode ? '#888888' : '#666' } },
        axisLabel: { color: isDarkMode ? '#bbbbbb' : '#999' }
      },
      yAxis: {
        type: 'value',
        name: '观看次数',
        axisLine: { lineStyle: { color: isDarkMode ? '#888888' : '#666' } },
        axisLabel: { color: isDarkMode ? '#bbbbbb' : '#999' },
        splitLine: {
          lineStyle: {
            color: isDarkMode ? 'rgba(255, 255, 255, 0.08)' : 'rgba(0, 0, 0, 0.1)'
          }
        }
      },
      series: [
        {
          data: data.map((value, index) => ({
            value,
            itemStyle: {
              color: getChartColor(index)
            }
          })),
          type: 'bar',
          barWidth: '60%',
          itemStyle: {
            borderRadius: [8, 8, 0, 0]
          },
          label: {
            show: true,
            position: 'top',
            color: isDarkMode ? '#cccccc' : '#666',
            formatter: '{c}次'
          }
        }
      ]
    };
  });

  // 季节分布配置
  let seasonalOption = $derived.by(() => {
    if (!viewingData?.seasonal_patterns) return {};

    const data = Object.entries(viewingData.seasonal_patterns).map(([season, stats]) => ({
      name: season,
      value: stats.view_count,
      avg_duration: Math.round(stats.avg_duration)
    }));

    return {
      tooltip: {
        trigger: 'axis',
        axisPointer: { type: 'shadow' },
        backgroundColor: isDarkMode ? 'rgba(28, 28, 28, 0.9)' : 'rgba(255, 255, 255, 0.95)',
        borderColor: 'var(--accent)',
        textStyle: { color: isDarkMode ? '#ffffff' : '#111111' },
        formatter: (params) => {
          const data = params[0];
          return `${data.name}<br/>
                观看次数：${data.value}<br/>
                平均时长：${data.data.avg_duration}秒`;
        }
      },
      grid: {
        top: '15%',
        left: '3%',
        right: '4%',
        bottom: '3%',
        containLabel: true
      },
      xAxis: {
        type: 'category',
        data: data.map((item) => item.name),
        axisLine: { lineStyle: { color: isDarkMode ? '#888888' : '#666' } },
        axisLabel: { color: isDarkMode ? '#bbbbbb' : '#999' }
      },
      yAxis: {
        type: 'value',
        name: '观看次数',
        axisLine: { lineStyle: { color: isDarkMode ? '#888888' : '#666' } },
        axisLabel: { color: isDarkMode ? '#bbbbbb' : '#999' },
        splitLine: {
          lineStyle: {
            color: isDarkMode ? 'rgba(255, 255, 255, 0.08)' : 'rgba(0, 0, 0, 0.1)'
          }
        }
      },
      series: [
        {
          data: data.map((item, index) => ({
            ...item,
            itemStyle: {
              color: getChartColor(index)
            }
          })),
          type: 'bar',
          barWidth: '60%',
          label: {
            show: true,
            position: 'top',
            color: isDarkMode ? '#cccccc' : '#666',
            formatter: '{c}次'
          }
        }
      ]
    };
  });

  onMount(() => {
    if (weeklyChartRef && seasonalChartRef) {
      gsap.from([weeklyChartRef.getEl(), seasonalChartRef.getEl()], {
        opacity: 0,
        y: 20,
        duration: 0.5,
        stagger: 0.1,
        ease: 'power2.out',
        delay: 0.2
      });
    }
  });

  // 格式化洞察文本，为数字添加颜色
  const formatInsightText = (text) => {
    if (!text) return '';
    return escapeHtml(text).replace(/(\d+(\.\d+)?)/g, '<span class="text-accent">$1</span>');
  };
</script>

{#if viewingData}
  <div class="space-y-6">
    <h3 class="text-center text-4xl font-bold text-accent">时间分布分析</h3>
    <div class="mb-8 space-y-2 text-center text-lg text-gray-600 dark:text-gray-300">
      {#if viewingData?.insights?.weekly_pattern}
        <div>{@html formatInsightText(viewingData.insights.weekly_pattern)}</div>
      {/if}{#if viewingData?.insights?.seasonal_pattern}
        <div>{@html formatInsightText(viewingData.insights.seasonal_pattern)}</div>
      {/if}
    </div>
    <div class="grid grid-cols-1 gap-6 lg:grid-cols-2">
      <div
        class="rounded-xl border border-gray-300/50 bg-white/50 p-6 backdrop-blur-sm dark:border-gray-500/50 dark:bg-white/5"
      >
        <h4 class="mb-4 text-xl font-bold text-accent">周度分布</h4>
        <div class="h-[220px]">
          <VChart
            class="h-full w-full"
            bind:this={weeklyChartRef}
            option={weeklyOption}
            autoresize={true}
          />
        </div>
      </div>
      <div
        class="rounded-xl border border-gray-300/50 bg-white/50 p-6 backdrop-blur-sm dark:border-gray-500/50 dark:bg-white/5"
      >
        <h4 class="mb-4 text-xl font-bold text-accent">季节分布</h4>
        <div class="h-[220px]">
          <VChart
            class="h-full w-full"
            bind:this={seasonalChartRef}
            option={seasonalOption}
            autoresize={true}
          />
        </div>
      </div>
    </div>
  </div>
{/if}
