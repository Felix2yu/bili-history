<script lang="ts">
  import { toClass } from '~/utils/dom';
  import { page } from '$app/state';
  import { onMount } from 'svelte';
  let isHidden = $state(false);
  let lastScrollY = 0;
  let ticking = false;

  const onScroll = () => {
    if (ticking) return;
    ticking = true;

    requestAnimationFrame(() => {
      const scrollContainer = document.querySelector('main');
      if (!scrollContainer) {
        ticking = false;
        return;
      }

      const currentScrollY = scrollContainer.scrollTop;
      const scrollDelta = currentScrollY - lastScrollY;

      if (currentScrollY < 10) {
        isHidden = false;
      } else if (scrollDelta > 8) {
        isHidden = true;
      } else if (scrollDelta < -8) {
        isHidden = false;
      }

      lastScrollY = currentScrollY;
      ticking = false;
    });
  };

  onMount(() => {
    const scrollContainer = document.querySelector('main');
    if (!scrollContainer) return;
    scrollContainer.addEventListener('scroll', onScroll, { passive: true });
    return () => {
      scrollContainer.removeEventListener('scroll', onScroll);
    };
  });

  const tabs = [
    {
      label: '首页',
      route: '/',
      path: 'M3 12l2-2m0 0l7-7 7 7M5 10v10a1 1 0 001 1h3m10-11l2 2m-2-2v10a1 1 0 01-1 1h-3m-6 0a1 1 0 001-1v-4a1 1 0 011-1h2a1 1 0 011 1v4a1 1 0 001 1m-6 0h6'
    },
    {
      label: '收藏',
      route: '/favorites',
      path: 'M5 5a2 2 0 012-2h10a2 2 0 012 2v16l-7-3.5L5 21V5z'
    },
    {
      label: '稍后再看',
      route: '/watchlater',
      path: 'M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z'
    },
    {
      label: '我的点赞',
      route: '/likes',
      path: 'M4.318 6.318a4.5 4.5 0 000 6.364L12 20.364l7.682-7.682a4.5 4.5 0 00-6.364-6.364L12 7.636l-1.318-1.318a4.5 4.5 0 00-6.364 0z'
    },
    {
      label: '我的',
      route: '/settings',
      path: 'M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z'
    }
  ];

  const isActive = (tabRoute: string) => {
    if (tabRoute === '/') {
      return (
        page.url.pathname === '/' ||
        page.url.pathname.startsWith('/page/') ||
        page.url.pathname.startsWith('/date/')
      );
    }
    return page.url.pathname.startsWith(tabRoute);
  };
</script>

<nav
  class={toClass(
    'glass-tabbar fixed right-0 bottom-0 left-0 z-50 transition-transform duration-300 ease-in-out md:hidden',
    { 'translate-y-full': isHidden }
  )}
>
  <div class="safe-area-bottom flex h-14 items-center justify-around px-1">
    {#each tabs as tab (tab.route)}
      <a
        href={tab.route}
        class={toClass(
          'flex h-full flex-1 flex-col items-center justify-center gap-0.5 transition-all duration-200',
          isActive(tab.route) ? 'text-accent' : 'text-gray-500 dark:text-gray-400'
        )}
      >
        <div
          class={toClass(
            'relative flex h-6 w-6 items-center justify-center transition-transform duration-200',
            { 'scale-110': isActive(tab.route) }
          )}
        >
          <svg
            class="h-5 w-5"
            fill="none"
            viewBox="0 0 24 24"
            stroke="currentColor"
            stroke-width="1.8"
          >
            <path stroke-linecap="round" stroke-linejoin="round" d={tab.path} />
          </svg>
          {#if isActive(tab.route)}
            <div class="absolute -top-1 left-1/2 h-1 w-1 -translate-x-1/2 rounded-full bg-accent" />
          {/if}
        </div>
        <span class="text-[0.625rem] leading-none font-medium">{tab.label}</span>
      </a>
    {/each}
  </div>
</nav>

<style>
  .safe-area-bottom {
    padding-bottom: env(safe-area-inset-bottom, 0px);
  }
</style>
