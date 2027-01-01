<script>
  import { onMount } from 'svelte';
  import gsap from 'gsap';
  import VChart from '~/lib/EChart.svelte';
  import { useDarkMode } from '~/stores/darkMode.svelte';
  import { getChartColor } from '~/utils/chartColors';
  import { escapeHtml } from '~/utils/escapeHtml';
  let { viewingData } = $props();

  let distributionChartRef = $state.raw(null);
  let completionChartRef = $state.raw(null);

  let tagDistributionOption = $derived.by(() => {
    const { isDarkMode } = useDarkMode();
    const isDark = !!isDarkMode;
    const axisLabelColor = isDark ? '#bbbbbb' : '#999999';
    const axisLineColor = isDark ? '#888888' : '#666666';
    const splitLineColor = isDark ? 'rgba(255, 255, 255, 0.08)' : 'rgba(0, 0, 0, 0.1)';
    const tooltipBg = isDark ? 'rgba(28, 28, 28, 0.9)' : 'rgba(255, 255, 255, 0.95)';
    const tooltipText = isDark ? '#ffffff' : '#111111';

    if (!viewingData?.watch_counts?.tag_distribution) return {};

    const data = Object.entries(viewingData.watch_counts.tag_distribution || {})
      .sort((a, b) => b[1] - a[1])
      .map(([tag, count]) => ({
        name: tag,
        value: count
      }));

    return {
      tooltip: {
        trigger: 'axis',
        axisPointer: {
          type: 'shadow'
        },
        backgroundColor: tooltipBg,
        borderColor: 'var(--accent)',
        textStyle: { color: tooltipText }
      },
      grid: {
        top: '3%',
        left: '3%',
        right: '15%',
        bottom: '3%',
        containLabel: true
      },
      xAxis: {
        type: 'value',
        axisLine: { lineStyle: { color: axisLineColor } },
        axisLabel: { color: axisLabelColor },
        splitLine: { lineStyle: { color: splitLineColor } }
      },
      yAxis: {
        type: 'category',
        data: data.map((item) => item.name),
        axisLine: { lineStyle: { color: axisLineColor } },
        axisLabel: { color: axisLabelColor },
        inverse: true
      },
      series: [
        {
          name: '视频数量',
          type: 'bar',
          data: data.map((item, index) => ({
            value: item.value,
            itemStyle: { color: getChartColor(index) }
          })),
          label: {
            show: true,
            position: 'right',
            color: axisLabelColor,
            formatter: '{c} 个'
          }
        }
      ]
    };
  });

  let tagCompletionOption = $derived.by(() => {
    const { isDarkMode } = useDarkMode();
    const isDark = !!isDarkMode;
    const axisLabelColor = isDark ? '#bbbbbb' : '#999999';
    const axisLineColor = isDark ? '#888888' : '#666666';
    const splitLineColor = isDark ? 'rgba(255, 255, 255, 0.08)' : 'rgba(0, 0, 0, 0.1)';
    const tooltipBg = isDark ? 'rgba(28, 28, 28, 0.9)' : 'rgba(255, 255, 255, 0.95)';
    const tooltipText = isDark ? '#ffffff' : '#111111';

    if (!viewingData?.completion_rates?.tag_completion_rates) return {};

    const data = Object.entries(viewingData.completion_rates.tag_completion_rates || {})
      .map(([tag, stats]) => ({
        tag,
        completion: stats.average_completion_rate,
        count: stats.video_count
      }))
      .sort((a, b) => b.completion - a.completion)
      .slice(0, 10);

    return {
      tooltip: {
        trigger: 'axis',
        axisPointer: { type: 'shadow' },
        backgroundColor: tooltipBg,
        borderColor: 'var(--accent)',
        textStyle: { color: tooltipText },
        formatter: (params) => {
          const data = params[0].data;
          return `${params[0].name}<br/>完成率：${data.value}%<br/>视频数：${data.count}个`;
        }
      },
      grid: {
        top: '3%',
        left: '3%',
        right: '15%',
        bottom: '3%',
        containLabel: true
      },
      xAxis: {
        type: 'value',
        name: '完成率',
        axisLine: { lineStyle: { color: axisLineColor } },
        axisLabel: {
          color: axisLabelColor,
          formatter: '{value}%'
        },
        splitLine: { lineStyle: { color: splitLineColor } }
      },
      yAxis: {
        type: 'category',
        data: data.map((item) => `${item.tag}(${item.count}个)`),
        axisLine: { lineStyle: { color: axisLineColor } },
        axisLabel: { color: axisLabelColor },
        inverse: true
      },
      series: [
        {
          type: 'bar',
          data: data.map((item, index) => ({
            value: item.completion,
            count: item.count,
            itemStyle: { color: getChartColor(index) }
          })),
          label: {
            show: true,
            position: 'right',
            color: axisLabelColor,
            formatter: (params) => Number(params.value).toFixed(1) + '%'
          }
        }
      ]
    };
  });

  onMount(() => {
    const charts = [distributionChartRef, completionChartRef];
    if (charts.every((chart) => chart)) {
      gsap.from(
        charts.map((chart) => chart.getEl()),
        {
          opacity: 0,
          y: 20,
          duration: 0.5,
          stagger: 0.1,
          ease: 'power2.out',
          delay: 0.2
        }
      );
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
    <h3 class="text-center text-4xl font-bold text-accent">标签分析</h3>
    <div class="mb-8 space-y-2 text-center text-lg text-gray-600 dark:text-gray-300">
      {#if viewingData?.insights?.tag_preference}
        <div>{@html formatInsightText(viewingData.insights.tag_preference)}</div>
      {/if}{#if viewingData?.insights?.tag_completion}
        <div>{@html formatInsightText(viewingData.insights.tag_completion)}</div>
      {/if}
    </div>
    <div class="grid grid-cols-1 gap-6 lg:grid-cols-2">
      <div
        class="rounded-xl border border-gray-300/50 bg-white/50 p-6 backdrop-blur-sm dark:border-gray-500/50 dark:bg-white/5"
      >
        <h4 class="mb-4 text-xl font-bold text-accent">观看分布</h4>
        <div class="h-[280px]">
          <VChart
            class="h-full w-full"
            bind:this={distributionChartRef}
            option={tagDistributionOption}
            autoresize={true}
          />
        </div>
      </div>
      <div
        class="rounded-xl border border-gray-300/50 bg-white/50 p-6 backdrop-blur-sm dark:border-gray-500/50 dark:bg-white/5"
      >
        <h4 class="mb-4 text-xl font-bold text-accent">完成率排行</h4>
        <div class="h-[280px]">
          <VChart
            class="h-full w-full"
            bind:this={completionChartRef}
            option={tagCompletionOption}
            autoresize={true}
          />
        </div>
      </div>
    </div>
  </div>
{/if}
