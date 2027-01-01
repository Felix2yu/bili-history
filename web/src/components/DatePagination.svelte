<script>
  import { untrack } from 'svelte';
  import { toClass, range } from '~/utils/dom';
  let {
    currentDate,
    availableDates = [],
    recordCount = 0,
    compact = false,
    onDateChange = undefined
  } = $props();

  let showCalendar = $state(false);
  let showYearPicker = $state(false);
  let showMonthPicker = $state(false);
  let dateBtnRef = $state.raw(null);
  const weekHeaders = ['一', '二', '三', '四', '五', '六', '日'];

  let today = $derived.by(() => {
    const now = new Date();
    return `${now.getFullYear()}${String(now.getMonth() + 1).padStart(2, '0')}${String(now.getDate()).padStart(2, '0')}`;
  });

  let formattedDate = $derived.by(() => {
    const d = parseDate(currentDate);
    if (!d) return currentDate;
    const weekdayIndex = (d.getDay() + 6) % 7;
    const weekday = weekHeaders[weekdayIndex];
    const pad = (n) => String(n).padStart(2, '0');
    return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} 周${weekday}`;
  });

  let shortDate = $derived.by(() => {
    const d = parseDate(currentDate);
    if (!d) return currentDate;
    const pad = (n) => String(n).padStart(2, '0');
    return `${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
  });

  let hasPrev = $derived.by(() => {
    const idx = availableDates.indexOf(currentDate);
    return idx >= 0 && idx < availableDates.length - 1;
  });

  let hasNext = $derived.by(() => {
    const idx = availableDates.indexOf(currentDate);
    return idx > 0;
  });

  // 日历视图
  let viewDate = $state(parseDate(currentDate) || new Date());
  let viewYear = $derived(viewDate.getFullYear());
  let viewMonth = $derived(viewDate.getMonth() + 1);

  let canGoNext = $derived.by(() => {
    const now = new Date();
    return !(
      viewDate.getFullYear() === now.getFullYear() && viewDate.getMonth() === now.getMonth()
    );
  });

  // 有数据的年份列表
  let availableYears = $derived.by(() => {
    const years = new Set();
    for (const d of availableDates) {
      years.add(parseInt(d.substring(0, 4)));
    }
    return [...years].sort((a, b) => b - a);
  });

  // 年份选择器
  let yearPageStart = $state(viewYear - 5);
  let yearOptions = $derived.by(() => {
    const years = [];
    for (let i = 0; i < 12; i++) {
      years.push(yearPageStart + i);
    }
    return years;
  });

  function openYearPicker() {
    showYearPicker = !showYearPicker;
    showMonthPicker = false;
    if (showYearPicker) {
      yearPageStart = viewYear - 5;
    }
  }

  function selectYear(y) {
    const d = new Date(viewDate);
    d.setFullYear(y);
    viewDate = d;
    showYearPicker = false;
  }

  function selectMonth(m) {
    const d = new Date(viewDate);
    d.setMonth(m - 1);
    viewDate = d;
    showMonthPicker = false;
  }

  function isMonthAvailable(year, month) {
    for (const dateStr of availableDates) {
      const y = parseInt(dateStr.substring(0, 4));
      const m = parseInt(dateStr.substring(4, 6));
      if (y === year && m === month) return true;
    }
    return false;
  }

  let calendarCells = $derived.by(() => {
    const year = viewDate.getFullYear();
    const month = viewDate.getMonth();
    // getDay(): 0=周日 -> 转换为周一起始: 0=周一,6=周日
    const firstDayOfWeek = (new Date(year, month, 1).getDay() + 6) % 7;
    const daysInMonth = new Date(year, month + 1, 0).getDate();

    const cells = [];
    for (let i = 0; i < firstDayOfWeek; i++) {
      cells.push({ day: null, dateStr: '', available: false, isToday: false });
    }
    for (let d = 1; d <= daysInMonth; d++) {
      const dateStr = `${year}${String(month + 1).padStart(2, '0')}${String(d).padStart(2, '0')}`;
      cells.push({
        day: d,
        dateStr,
        available: availableDates.includes(dateStr),
        isToday: dateStr === today
      });
    }
    return cells;
  });

  function prevMonth() {
    const d = new Date(viewDate);
    d.setMonth(d.getMonth() - 1);
    viewDate = d;
  }

  function nextMonth() {
    if (!canGoNext) return;
    const d = new Date(viewDate);
    d.setMonth(d.getMonth() + 1);
    viewDate = d;
  }

  function goPrev() {
    const idx = availableDates.indexOf(currentDate);
    if (idx >= 0 && idx < availableDates.length - 1) {
      onDateChange?.(availableDates[idx + 1]);
    }
  }

  function goNext() {
    const idx = availableDates.indexOf(currentDate);
    if (idx > 0) {
      onDateChange?.(availableDates[idx - 1]);
    }
  }

  function selectDate(d) {
    showCalendar = false;
    showYearPicker = false;
    showMonthPicker = false;
    onDateChange?.(d);
  }

  function goToday() {
    viewDate = new Date();
    showCalendar = false;
    showYearPicker = false;
    showMonthPicker = false;
    onDateChange?.(today);
  }

  function parseDate(str) {
    if (!str || str.length !== 8) return null;
    return new Date(
      parseInt(str.substring(0, 4)),
      parseInt(str.substring(4, 6)) - 1,
      parseInt(str.substring(6, 8))
    );
  }

  // 关闭日历时重置选择器状态
  const watch0Source = () => showCalendar;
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
      ((v) => {
        if (!v) {
          showYearPicker = false;
          showMonthPicker = false;
        }
      })(watch0Next)
    );
  });
</script>

<div class={toClass(compact ? '' : 'mx-auto max-w-4xl')}>
  <div
    class={toClass(
      compact
        ? 'flex items-center justify-center gap-1 md:gap-2'
        : 'glass-card flex items-center justify-between gap-2 px-4 py-3'
    )}
  >
    <button
      class={toClass(
        compact
          ? 'flex shrink-0 items-center gap-1 rounded-lg px-2 py-1.5 text-xs text-gray-600 transition-all duration-200 hover:bg-accent/10 hover:text-accent disabled:cursor-not-allowed disabled:opacity-30 md:text-sm dark:text-gray-400'
          : 'flex shrink-0 items-center gap-1 rounded-xl px-3 py-2 text-sm text-gray-600 transition-all duration-200 hover:bg-accent/10 hover:text-accent disabled:cursor-not-allowed disabled:opacity-30 dark:text-gray-400'
      )}
      disabled={!hasPrev}
      onclick={(e, ...rest) => {
        goPrev(e, ...rest);
      }}
    >
      <svg
        class={toClass(compact ? 'h-3.5 w-3.5' : 'h-4 w-4')}
        fill="none"
        viewBox="0 0 24 24"
        stroke="currentColor"
        stroke-width="2"
      >
        <path stroke-linecap="round" stroke-linejoin="round" d="M15 19l-7-7 7-7"></path>
      </svg><span class={toClass(compact ? 'hidden md:inline' : 'hidden sm:inline')}>前一天</span>
    </button>
    <div
      class={toClass(
        compact
          ? 'flex min-w-0 items-center justify-center gap-1 md:gap-2'
          : 'flex min-w-0 flex-1 items-center justify-center gap-3'
      )}
    >
      <button
        class={toClass(
          compact
            ? 'flex cursor-pointer items-center gap-1.5 rounded-lg px-2 py-1 text-xs font-medium text-gray-700 transition-all duration-200 hover:bg-accent/10 md:text-sm dark:text-gray-300'
            : 'flex cursor-pointer items-center gap-2 rounded-xl px-3 py-1.5 text-sm font-medium text-gray-700 transition-all duration-200 hover:bg-accent/10 dark:text-gray-300'
        )}
        bind:this={dateBtnRef}
        onclick={(_e) => {
          showCalendar = !showCalendar;
        }}
      >
        <svg
          class={toClass(compact ? 'h-3.5 w-3.5' : 'h-4 w-4')}
          fill="none"
          viewBox="0 0 24 24"
          stroke="currentColor"
          stroke-width="2"
        >
          <path
            stroke-linecap="round"
            stroke-linejoin="round"
            d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z"
          ></path>
        </svg><span class={toClass(compact ? 'hidden sm:inline' : '')}>{formattedDate}</span><span
          class={toClass(compact ? 'sm:hidden' : 'hidden')}
        >
          {shortDate}
        </span>
      </button>{#if recordCount > 0 && !compact}
        <span class="shrink-0 text-xs text-gray-400 dark:text-gray-500">{recordCount} 条 </span>
      {/if}
    </div>
    <button
      class={toClass(
        compact
          ? 'flex shrink-0 items-center gap-1 rounded-lg px-2 py-1.5 text-xs text-gray-600 transition-all duration-200 hover:bg-accent/10 hover:text-accent disabled:cursor-not-allowed disabled:opacity-30 md:text-sm dark:text-gray-400'
          : 'flex shrink-0 items-center gap-1 rounded-xl px-3 py-2 text-sm text-gray-600 transition-all duration-200 hover:bg-accent/10 hover:text-accent disabled:cursor-not-allowed disabled:opacity-30 dark:text-gray-400'
      )}
      disabled={!hasNext}
      onclick={(e, ...rest) => {
        goNext(e, ...rest);
      }}
    >
      <span class={toClass(compact ? 'hidden md:inline' : 'hidden sm:inline')}>后一天</span><svg
        class={toClass(compact ? 'h-3.5 w-3.5' : 'h-4 w-4')}
        fill="none"
        viewBox="0 0 24 24"
        stroke="currentColor"
        stroke-width="2"
      >
        <path stroke-linecap="round" stroke-linejoin="round" d="M9 5l7 7-7 7"></path>
      </svg>
    </button>
  </div>
  {#if showCalendar}
    <div
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/30"
      onclick={(e) => {
        if (e.target !== e.currentTarget) return;
        showCalendar = false;
      }}
    >
      <div class="glass-card w-80 rounded-2xl p-4 shadow-xl">
        <div class="mb-3 flex items-center justify-between">
          <div class="relative">
            <button
              class="rounded-lg px-2 py-1 text-sm font-medium text-gray-700 transition-colors hover:bg-accent/10 hover:text-accent dark:text-gray-300"
              onclick={(e, ...rest) => {
                openYearPicker(e, ...rest);
              }}
            >
              {viewYear}年
            </button>{#if showYearPicker}
              <div
                class="glass-card absolute top-full left-0 z-10 mt-1 w-56 rounded-xl p-3 shadow-xl"
              >
                <div class="mb-2 flex items-center justify-between">
                  <button
                    class="rounded p-1 text-gray-400 hover:text-accent"
                    onclick={(_e) => {
                      yearPageStart -= 12;
                    }}
                  >
                    <svg
                      class="h-3.5 w-3.5"
                      fill="none"
                      viewBox="0 0 24 24"
                      stroke="currentColor"
                      stroke-width="2"
                    >
                      <path stroke-linecap="round" stroke-linejoin="round" d="M15 19l-7-7 7-7"
                      ></path>
                    </svg>
                  </button><span class="text-xs text-gray-400">
                    {yearPageStart}-{yearPageStart + 11}
                  </span><button
                    class="rounded p-1 text-gray-400 hover:text-accent"
                    onclick={(_e) => {
                      yearPageStart += 12;
                    }}
                  >
                    <svg
                      class="h-3.5 w-3.5"
                      fill="none"
                      viewBox="0 0 24 24"
                      stroke="currentColor"
                      stroke-width="2"
                    >
                      <path stroke-linecap="round" stroke-linejoin="round" d="M9 5l7 7-7 7"></path>
                    </svg>
                  </button>
                </div>
                <div class="grid grid-cols-4 gap-1">
                  {#each yearOptions as y (y)}
                    <button
                      class={toClass([
                        'rounded-lg px-2 py-1.5 text-xs transition-all',
                        y === viewYear
                          ? 'bg-accent font-medium text-white'
                          : availableYears.includes(y)
                            ? 'text-gray-700 hover:bg-accent/10 dark:text-gray-300'
                            : 'text-gray-300 dark:text-gray-600'
                      ])}
                      onclick={(_e) => {
                        selectYear(y);
                      }}
                    >
                      {y}
                    </button>
                  {/each}
                </div>
              </div>
            {/if}
          </div>
          <div class="relative">
            <button
              class="rounded-lg px-2 py-1 text-sm font-medium text-gray-700 transition-colors hover:bg-accent/10 hover:text-accent dark:text-gray-300"
              onclick={(_e) => {
                showMonthPicker = !showMonthPicker;
                showYearPicker = false;
              }}
            >
              {viewMonth}月
            </button>{#if showMonthPicker}
              <div
                class="glass-card absolute top-full left-0 z-10 mt-1 w-52 rounded-xl p-3 shadow-xl"
              >
                <div class="grid grid-cols-4 gap-1">
                  {#each range(12) as m (m)}
                    <button
                      class={toClass([
                        'rounded-lg px-2 py-2 text-xs transition-all',
                        m === viewMonth
                          ? 'bg-accent font-medium text-white'
                          : isMonthAvailable(viewYear, m)
                            ? 'text-gray-700 hover:bg-accent/10 dark:text-gray-300'
                            : 'text-gray-300 dark:text-gray-600'
                      ])}
                      onclick={(_e) => {
                        selectMonth(m);
                      }}
                    >
                      {m}月
                    </button>
                  {/each}
                </div>
              </div>
            {/if}
          </div>
          <div class="flex items-center gap-1">
            <button
              class="rounded-lg p-1.5 text-gray-500 transition-all duration-200 hover:bg-accent/10 hover:text-accent dark:text-gray-400"
              onclick={(e, ...rest) => {
                prevMonth(e, ...rest);
              }}
            >
              <svg
                class="h-4 w-4"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
                stroke-width="2"
              >
                <path stroke-linecap="round" stroke-linejoin="round" d="M15 19l-7-7 7-7"></path>
              </svg>
            </button><button
              class="rounded-lg p-1.5 text-gray-500 transition-all duration-200 hover:bg-accent/10 hover:text-accent disabled:cursor-not-allowed disabled:opacity-30 dark:text-gray-400"
              disabled={!canGoNext}
              onclick={(e, ...rest) => {
                nextMonth(e, ...rest);
              }}
            >
              <svg
                class="h-4 w-4"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
                stroke-width="2"
              >
                <path stroke-linecap="round" stroke-linejoin="round" d="M9 5l7 7-7 7"></path>
              </svg>
            </button>
          </div>
        </div>
        <div class="mb-1 grid grid-cols-7">
          {#each weekHeaders as w (w)}
            <div class="py-1 text-center text-xs font-medium text-gray-400 dark:text-gray-500">
              {w}
            </div>
          {/each}
        </div>
        <div class="grid grid-cols-7 gap-y-0.5">
          {#each calendarCells as cell, i (i)}
            <div class="flex justify-center">
              {#if cell.day}
                <button
                  class={toClass([
                    'relative flex h-9 w-9 items-center justify-center rounded-lg text-sm transition-all duration-150',
                    cell.dateStr === currentDate
                      ? 'bg-accent font-medium text-white shadow-md'
                      : cell.isToday
                        ? 'font-semibold text-accent'
                        : cell.available
                          ? 'cursor-pointer text-gray-700 hover:bg-accent/10 dark:text-gray-300'
                          : 'cursor-default text-gray-300 dark:text-gray-600'
                  ])}
                  disabled={!cell.available}
                  onclick={(_e) => {
                    if (cell.available) selectDate(cell.dateStr);
                  }}
                >
                  {cell.day}
                </button>
              {/if}
            </div>
          {/each}
        </div>
        {#if currentDate !== today}
          <div
            class="mt-2 flex justify-center border-t border-gray-100 pt-2 dark:border-gray-700/50"
          >
            <button
              class="rounded-lg px-3 py-1 text-xs text-accent transition-colors duration-200 hover:bg-accent/10 hover:text-accent/80"
              onclick={(e, ...rest) => {
                goToday(e, ...rest);
              }}
            >
              回到今天
            </button>
          </div>
        {/if}
      </div>
    </div>
  {/if}
</div>
