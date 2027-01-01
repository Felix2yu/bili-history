<script>
  let {
    show = false,
    title = '选择日期',
    type: _type = 'range',
    showConfirm = false,
    class: className = '',
    style = '',
    onConfirm = undefined,
    onUpdateShow = undefined
  } = $props();

  const WEEK_LABELS = ['日', '一', '二', '三', '四', '五', '六'];
  const MONTH_LABELS = [
    '1月',
    '2月',
    '3月',
    '4月',
    '5月',
    '6月',
    '7月',
    '8月',
    '9月',
    '10月',
    '11月',
    '12月'
  ];

  let viewYear = $state(new Date().getFullYear());
  let start = $state(null);
  let end = $state(null);

  $effect(() => {
    if (show) {
      start = null;
      end = null;
    }
  });

  const sameDay = (a, b) =>
    !!a &&
    !!b &&
    a.getFullYear() === b.getFullYear() &&
    a.getMonth() === b.getMonth() &&
    a.getDate() === b.getDate();

  const inRange = (date) => {
    if (!start) return false;
    if (!end) return sameDay(date, start);
    return date.getTime() > start.getTime() && date.getTime() < end.getTime();
  };

  function isDisabled(date) {
    const today = new Date();
    today.setHours(23, 59, 59, 999);
    return date.getTime() > today.getTime();
  }

  function buildMonth(year, month) {
    const firstDay = new Date(year, month, 1);
    const daysInMonth = new Date(year, month + 1, 0).getDate();
    const startWeekday = firstDay.getDay();
    const cells = [];
    for (let i = 0; i < startWeekday; i++) cells.push(null);
    for (let d = 1; d <= daysInMonth; d++) cells.push(new Date(year, month, d));
    while (cells.length % 7 !== 0) cells.push(null);
    return cells;
  }

  const months = $derived(
    Array.from({ length: 12 }, (_, month) => ({
      month,
      label: MONTH_LABELS[month],
      weeks: (() => {
        const cells = buildMonth(viewYear, month);
        const weeks = [];
        for (let i = 0; i < cells.length; i += 7) weeks.push(cells.slice(i, i + 7));
        return weeks;
      })()
    }))
  );

  function handleDayClick(date) {
    if (isDisabled(date)) return;
    if (!start || (start && end)) {
      start = date;
      end = null;
      return;
    }
    if (date.getTime() < start.getTime()) {
      end = start;
      start = date;
    } else {
      end = date;
    }
    if (!showConfirm) {
      onConfirm?.([start, end]);
      onUpdateShow?.(false);
    }
  }

  function close() {
    onUpdateShow?.(false);
  }

  function confirmSelection() {
    if (!start) return;
    onConfirm?.([start, end || start]);
    onUpdateShow?.(false);
  }

  function handleKeydown(event) {
    if (event.key === 'Escape') close();
  }
</script>

<svelte:window onkeydown={show ? handleKeydown : undefined} />

{#if show}
  <div class="fixed inset-0 z-[2000] bg-black/50" role="presentation" onclick={close}></div>
  <div
    class="fixed inset-x-0 bottom-0 z-[2001] flex max-h-[90vh] flex-col overflow-hidden rounded-t-2xl bg-white shadow-2xl dark:bg-gray-800 {className}"
    style={style || 'height: 65%;'}
    role="dialog"
    aria-modal="true"
    aria-label={title}
  >
    <div
      class="flex shrink-0 items-center justify-between border-b border-gray-100 px-4 py-3 dark:border-gray-700"
    >
      <div class="flex items-center gap-2">
        <button
          type="button"
          class="flex h-7 w-7 items-center justify-center rounded-full text-gray-500 hover:bg-gray-100 dark:hover:bg-gray-700"
          aria-label="上一年"
          onclick={() => (viewYear -= 1)}
        >
          ‹
        </button>
        <span class="text-sm font-semibold text-gray-800 dark:text-gray-100">{viewYear}年</span>
        <button
          type="button"
          class="flex h-7 w-7 items-center justify-center rounded-full text-gray-500 hover:bg-gray-100 dark:hover:bg-gray-700"
          aria-label="下一年"
          onclick={() => (viewYear += 1)}
        >
          ›
        </button>
      </div>
      <span class="text-sm font-medium text-gray-800 dark:text-gray-100">{title}</span>
      <button
        type="button"
        class="rounded-md px-2 py-1 text-xs text-gray-500 hover:bg-gray-100 dark:text-gray-400 dark:hover:bg-gray-700"
        onclick={close}
      >
        取消
      </button>
    </div>

    <div class="min-h-0 flex-1 overflow-y-auto px-3 py-2">
      {#each months as m (m.month)}
        <div class="mb-4">
          <div class="mb-1 text-center text-xs font-semibold text-accent">{m.label}</div>
          <div
            class="grid grid-cols-7 gap-y-1 text-center text-[0.625rem] text-gray-400 dark:text-gray-500"
          >
            {#each WEEK_LABELS as label (label)}
              <span>{label}</span>
            {/each}
          </div>
          {#each m.weeks as week, wi (wi)}
            <div class="grid grid-cols-7 gap-y-1">
              {#each week as day, di (di)}
                {#if day}
                  {@const isStart = sameDay(day, start)}
                  {@const isEnd = sameDay(day, end)}
                  {@const between = inRange(day)}
                  <button
                    type="button"
                    class="mx-auto flex h-7 w-7 items-center justify-center rounded-full text-[0.6875rem] transition-colors {isStart ||
                    isEnd
                      ? 'bg-accent font-semibold text-white'
                      : between
                        ? 'bg-accent/15 text-accent'
                        : isDisabled(day)
                          ? 'cursor-not-allowed text-gray-300 dark:text-gray-600'
                          : 'text-gray-700 hover:bg-gray-100 dark:text-gray-200 dark:hover:bg-gray-700'}"
                    disabled={isDisabled(day)}
                    onclick={() => handleDayClick(day)}
                  >
                    {day.getDate()}
                  </button>
                {:else}
                  <span></span>
                {/if}
              {/each}
            </div>
          {/each}
        </div>
      {/each}
    </div>

    {#if showConfirm}
      <div class="shrink-0 border-t border-gray-100 p-3 dark:border-gray-700">
        <button
          type="button"
          class="w-full rounded-lg bg-accent py-2 text-sm font-medium text-white disabled:opacity-50"
          disabled={!start}
          onclick={confirmSelection}
        >
          确定
        </button>
      </div>
    {/if}
  </div>
{/if}
