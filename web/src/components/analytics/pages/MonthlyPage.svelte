<script>
  import { onMount } from 'svelte';
  import gsap from 'gsap';
  import VChart from '~/lib/EChart.svelte';
  import { useDarkMode } from '~/stores/darkMode.svelte';
  import { getChartColor } from '~/utils/chartColors';
  import { escapeHtml } from '~/utils/escapeHtml';
  let { viewingData } = $props();

  let chartRef = $state.raw(null);

  let monthlyOption = $derived.by(() => {
    const { isDarkMode } = useDarkMode();
    const isDark = !!isDarkMode;
    const axisLabelColor = isDark ? '#bbbbbb' : '#999999';
    const axisLineColor = isDark ? '#888888' : '#666666';
    const splitLineColor = isDark ? 'rgba(255, 255, 255, 0.08)' : 'rgba(0, 0, 0, 0.1)';
    const tooltipBg = isDark ? 'rgba(28, 28, 28, 0.9)' : 'rgba(255, 255, 255, 0.95)';
    const tooltipText = isDark ? '#ffffff' : '#111111';

    if (!viewingData?.monthly_stats) return {};

    // 处理数组格式的 monthly_stats
    const statsArray = Array.isArray(viewingData.monthly_stats)
      ? viewingData.monthly_stats
      : Object.entries(viewingData.monthly_stats).map(([month, count]) => ({
          month,
          total_count: count
        }));

    const data = statsArray
      .sort((a, b) => (a.month || '').localeCompare(b.month || ''))
      .map((item) => [item.month, item.total_count || 0]);

    return {
      tooltip: {
        trigger: 'axis',
        backgroundColor: tooltipBg,
        borderColor: 'var(--accent)',
        textStyle: { color: tooltipText }
      },
      grid: {
        top: '15%',
        left: '8%',
        right: '4%',
        bottom: '3%',
        containLabel: true
      },
      xAxis: {
        type: 'category',
        data: data.map(([month]) => month),
        axisLine: { lineStyle: { color: axisLineColor } },
        axisLabel: { color: axisLabelColor }
      },
      yAxis: {
        type: 'value',
        name: '观看次数',
        axisLine: { lineStyle: { color: axisLineColor } },
        axisLabel: { color: axisLabelColor },
        splitLine: { lineStyle: { color: splitLineColor } }
      },
      series: [
        {
          data: data.map(([, count]) => count),
          type: 'line',
          smooth: true,
          lineStyle: {
            width: 2.5,
            color: getChartColor(0)
          },
          areaStyle: {
            opacity: 0.15,
            color: getChartColor(0)
          },
          symbolSize: 6,
          symbol: 'circle',
          itemStyle: {
            color: getChartColor(0)
          }
        }
      ]
    };
  });

  onMount(() => {
    if (chartRef) {
      gsap.from(chartRef.getEl(), {
        opacity: 0,
        y: 20,
        duration: 0.5,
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
    <h3 class="text-center text-4xl font-bold text-accent">月度观看趋势</h3>
    {#if viewingData?.insights?.monthly_pattern}
      <div class="mb-8 text-center text-lg text-gray-600 dark:text-gray-300">
        {@html formatInsightText(viewingData.insights.monthly_pattern)}
      </div>
    {/if}
    <div
      class="rounded-xl border border-gray-300/50 bg-white/50 p-6 backdrop-blur-sm dark:border-gray-500/50 dark:bg-white/5"
    >
      <h4 class="mb-4 text-xl font-bold text-accent">月度趋势</h4>
      <div class="h-[220px]">
        <VChart
          class="h-full w-full"
          bind:this={chartRef}
          option={monthlyOption}
          autoresize={true}
        />
      </div>
    </div>
  </div>
{/if}
