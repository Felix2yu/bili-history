<script>
  import { onDestroy, onMount } from 'svelte';
  import { toClass, toStyle } from '~/utils/dom';
  let {
    modelValue = '',
    options = [],
    selectedText = '请选择',
    customClass = '',
    minWidth = 120,
    useFixedWidth = false,
    buttonWidth = null,
    triggerContent,
    children,
    onUpdateModelValue = undefined,
    onChange = undefined
  } = $props();

  // 计算容器样式（包括宽度控制）
  let containerStyle = $derived.by(() => {
    if (buttonWidth) {
      return {
        width: typeof buttonWidth === 'number' ? `${buttonWidth}px` : buttonWidth
      };
    }
    return {};
  });

  let triggerBtn = $state.raw(null);
  let showDropdown = $state(false);
  let dropdownStyle = $state({});

  // 切换下拉菜单
  const toggleDropdown = () => {
    showDropdown = !showDropdown;

    if (showDropdown) {
      // 计算位置
      calculateDropdownPosition();
    }
  };

  // 选择选项
  const selectOption = (value) => {
    onUpdateModelValue?.(value);
    onChange?.(value);
    showDropdown = false;
  };

  // 计算下拉菜单位置
  const calculateDropdownPosition = () => {
    setTimeout(() => {
      if (triggerBtn) {
        const rect = triggerBtn.getBoundingClientRect();
        // 使用按钮自身的宽度或指定的最小宽度，不自动放大
        const width = useFixedWidth ? rect.width : Math.max(rect.width, minWidth || 80);

        // 获取视口宽度，确保菜单不会超出边界
        const viewportWidth = window.innerWidth;
        let left = rect.left;

        // 如果下拉菜单右边缘超出视口，调整位置
        if (left + width > viewportWidth - 10) {
          left = Math.max(10, viewportWidth - width - 10);
        }

        dropdownStyle = {
          top: `${rect.bottom + window.scrollY}px`,
          left: `${left}px`,
          width: `${width}px`,
          maxWidth: viewportWidth - 20 + 'px' // 确保不会超过视口宽度
        };
      }
    }, 0);
  };

  // 点击外部关闭下拉菜单
  const closeDropdown = (event) => {
    if (triggerBtn && !triggerBtn.contains(event.target)) {
      showDropdown = false;
    }
  };

  // 处理窗口大小变化
  const handleResize = () => {
    if (showDropdown) {
      calculateDropdownPosition();
    }
  };

  // 处理滚动事件
  const handleScroll = () => {
    if (showDropdown) {
      calculateDropdownPosition();
    }
  };

  onMount(() => {
    document.addEventListener('click', closeDropdown);
    window.addEventListener('resize', handleResize);
    window.addEventListener('scroll', handleScroll);
  });

  onDestroy(() => {
    document.removeEventListener('click', closeDropdown);
    window.removeEventListener('resize', handleResize);
    window.removeEventListener('scroll', handleScroll);
  });
</script>

<div style={toStyle(containerStyle)} class="relative">
  <button
    class={toClass([
      'custom-dropdown-trigger flex w-full items-center justify-between rounded-md border border-gray-300 bg-white px-2 py-1.5 text-xs text-gray-800 transition-colors duration-200 hover:bg-gray-50 focus:border-accent focus:ring focus:ring-accent/20 focus:outline-none dark:border-gray-600 dark:bg-gray-800 dark:text-gray-200 dark:hover:bg-gray-700',
      customClass,
      'overflow-hidden whitespace-nowrap'
    ])}
    bind:this={triggerBtn}
    type="button"
    onclick={(e, ...rest) => {
      e.stopPropagation();
      toggleDropdown(e, ...rest);
    }}
  >
    {#if triggerContent}
      {@render triggerContent()}
    {:else}
      <span class="mr-1 truncate">{selectedText}</span>
    {/if}<svg
      class="h-3 w-3 flex-shrink-0 text-accent"
      fill="none"
      viewBox="0 0 24 24"
      stroke="currentColor"
    >
      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7"
      ></path>
    </svg>
  </button>{#if showDropdown}
    <div
      style={toStyle(dropdownStyle)}
      class="ring-opacity-5 fixed z-50 mt-1 max-w-[90vw] rounded-lg border border-gray-200 bg-white shadow-lg ring-1 ring-black focus:outline-none dark:border-gray-700 dark:bg-gray-800 dark:ring-white/10"
      onclick={(e) => {
        e.stopPropagation();
      }}
    >
      <div class="max-h-60 overflow-auto py-1">
        {#if children}
          {@render children()}
        {:else}
          {#each options as option, index (index)}
            <button
              class={toClass(
                'flex w-full items-center px-2 py-1 text-left text-xs whitespace-nowrap transition-colors hover:bg-accent/5 hover:text-accent',
                { 'bg-accent/5 font-medium text-accent': modelValue === option.value }
              )}
              onclick={(e) => {
                e.stopPropagation();
                selectOption(option.value);
              }}
            >
              {option.label}
            </button>
          {/each}
        {/if}
      </div>
    </div>
  {/if}
</div>

<style>
  /* 任何自定义样式 */
</style>
