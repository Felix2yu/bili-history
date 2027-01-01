<script>
  let {
    modelValue = '',
    onUpdateModelValue = undefined,
    type = 'text',
    rows = 2,
    autosize,
    placeholder = '',
    class: className = '',
    onBlur = undefined
  } = $props();

  function handleInput(event) {
    onUpdateModelValue?.(event.currentTarget.value);
  }

  function handleBlur(event) {
    onBlur?.(event);
  }
</script>

{#if type === 'textarea'}
  <textarea
    class="w-full resize-none border-none bg-transparent text-sm leading-6 text-gray-800 outline-none placeholder:text-gray-400 dark:text-gray-100 {className}"
    rows={Number(rows) || 2}
    {placeholder}
    value={modelValue}
    oninput={handleInput}
    onblur={handleBlur}
    style={autosize?.minHeight ? `min-height: ${autosize.minHeight}px` : undefined}></textarea>
{:else}
  <input
    class="w-full border-none bg-transparent text-sm text-gray-800 outline-none placeholder:text-gray-400 dark:text-gray-100 {className}"
    {type}
    {placeholder}
    value={modelValue}
    oninput={handleInput}
    onblur={handleBlur}
  />
{/if}
