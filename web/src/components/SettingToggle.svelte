<script>
  import { toClass } from '~/utils/dom';
  let {
    label,
    description = '',
    modelValue = false,
    disabled = false,
    onUpdateModelValue = undefined
  } = $props();
</script>

<div
  class="border-b border-gray-50 px-5 py-4 transition-colors duration-200 last:border-b-0 hover:bg-gray-50/50 md:px-6 dark:border-gray-700/30 dark:hover:bg-gray-700/20"
>
  <div class="flex items-start justify-between gap-4">
    <div class="min-w-0 flex-1">
      <h3 class="text-[0.8125rem] font-medium text-gray-900 md:text-sm dark:text-gray-100">
        {label}
      </h3>
      {#if description}
        <p class="mt-0.5 text-[0.6875rem] text-gray-500 md:text-xs dark:text-gray-400">
          {description}
        </p>
      {/if}
    </div>
    <label
      class={toClass('relative inline-flex shrink-0 cursor-pointer items-center', {
        'cursor-not-allowed opacity-60': disabled
      })}
    >
      <input
        class="peer sr-only"
        type="checkbox"
        checked={modelValue}
        {disabled}
        onchange={(e) => {
          onUpdateModelValue?.(e.target.checked);
        }}
      />
      <div
        class="peer h-6 w-11 rounded-full bg-gray-200 peer-checked:bg-accent peer-focus:ring-4 peer-focus:ring-accent/20 after:absolute after:top-[2px] after:left-[2px] after:h-5 after:w-5 after:translate-x-0 after:rounded-full after:border after:border-gray-300 after:bg-white after:transition-all after:content-[''] peer-checked:after:translate-x-full peer-checked:after:border-white dark:bg-gray-600"
      ></div>
    </label>
  </div>
</div>
