<script>
  let {
    modelValue = '',
    placeholder = '输入关键词搜索...',
    onUpdateModelValue = undefined,
    onSearch = undefined
  } = $props();
</script>

<div class="relative">
  <div
    class="flex h-9 items-center rounded-md border border-gray-300 bg-transparent transition-colors duration-200 focus-within:border-accent dark:border-gray-600"
  >
    <div class="pl-3 text-gray-400 dark:text-gray-500">
      <svg
        class="h-3.5 w-3.5"
        xmlns="http://www.w3.org/2000/svg"
        fill="none"
        viewBox="0 0 24 24"
        stroke="currentColor"
      >
        <path
          stroke-linecap="round"
          stroke-linejoin="round"
          stroke-width="2"
          d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z"
        ></path>
      </svg>
    </div>
    <input
      class="h-full w-full border-none bg-transparent px-2 pr-3 text-xs leading-none text-gray-700 focus:ring-0 focus:outline-none dark:text-gray-200"
      value={modelValue}
      type="search"
      {placeholder}
      oninput={(e) => {
        onUpdateModelValue?.(e.target.value);
      }}
      onkeyup={(e) => {
        if (e.key !== 'Enter') return;
        onSearch?.();
      }}
      onsearch={() => {
        onSearch?.();
      }}
    />
  </div>
</div>

<style>
  /* 移除搜索框的默认样式 */
  input[type='search']::-webkit-search-decoration,
  input[type='search']::-webkit-search-cancel-button,
  input[type='search']::-webkit-search-results-button,
  input[type='search']::-webkit-search-results-decoration {
    display: none;
  }

  /* 移除输入框的默认focus样式 */
  input:focus {
    box-shadow: none !important;
    outline: none !important;
  }
</style>
