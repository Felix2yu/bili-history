// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
  compatibilityDate: '2025-01-01',
  devtools: { enabled: true },
  ssr: false,

  modules: ['@nuxt/eslint', '@pinia/nuxt', '@vueuse/nuxt', '@vite-pwa/nuxt'],

  css: ['~/assets/css/main.css', 'vant/lib/index.css'],

  postcss: {
    plugins: {
      '@tailwindcss/postcss': {}
    }
  },

  runtimeConfig: {
    public: {
      defaultBackendUrl: process.env.NUXT_PUBLIC_DEFAULT_BACKEND_URL || '/api'
    }
  },

  app: {
    head: {
      title: '拾帧集',
      script: [
        {
          innerHTML: `(function(){try{var s=localStorage.getItem('darkMode');var d=s?s==='dark'||(s==='system'&&window.matchMedia('(prefers-color-scheme:dark)').matches):window.matchMedia('(prefers-color-scheme:dark)').matches;if(d)document.documentElement.classList.add('dark');var t=localStorage.getItem('themeColor');if(t)document.documentElement.setAttribute('data-theme',t);var f=localStorage.getItem('fontSize');var fs={'small':'14px','default':'16px','large':'18px'};if(f&&fs[f])document.documentElement.style.fontSize=fs[f]}catch(e){}})()`
        }
      ],
      meta: [
        { charset: 'utf-8' },
        {
          name: 'viewport',
          content: 'width=device-width, initial-scale=1.0, viewport-fit=cover, user-scalable=no'
        },
        { name: 'theme-color', content: '#1e293b' },
        { name: 'apple-mobile-web-app-capable', content: 'yes' },
        { name: 'mobile-web-app-capable', content: 'yes' },
        { name: 'apple-mobile-web-app-status-bar-style', content: 'black-translucent' },
        { name: 'apple-mobile-web-app-title', content: '拾帧集' },
        { name: 'description', content: '拾起每帧画面，珍藏B站回忆' },
        { name: 'format-detection', content: 'telephone=no' },
        { property: 'og:title', content: '拾帧集' },
        { property: 'og:description', content: '拾起每帧画面，珍藏B站回忆' },
        { property: 'og:type', content: 'website' },
        { property: 'og:image', content: '/icons/icon-512.png' }
      ],
      link: [
        { rel: 'icon', href: '/favicon.ico', sizes: '16x16 32x32 48x48' },
        { rel: 'icon', type: 'image/svg+xml', href: '/favicon.svg' },
        { rel: 'icon', type: 'image/png', sizes: '192x192', href: '/icons/icon-192.png' },
        { rel: 'apple-touch-icon', sizes: '180x180', href: '/icons/apple-touch-icon.png' },
        { rel: 'mask-icon', href: '/logo.svg', color: '#fb7299' }
      ]
    }
  },

  pwa: {
    registerType: 'autoUpdate',
    manifest: {
      id: '/',
      name: '拾帧集',
      short_name: '拾帧集',
      description: '拾起每帧画面，珍藏B站回忆',
      lang: 'zh-CN',
      dir: 'ltr',
      display_override: ['standalone', 'minimal-ui', 'browser'],
      theme_color: '#1e293b',
      background_color: '#0f172a',
      display: 'standalone',
      orientation: 'portrait-primary',
      scope: '/',
      start_url: '/',
      categories: ['entertainment', 'utilities'],
      icons: [
        {
          src: '/icons/icon-192.png',
          sizes: '192x192',
          type: 'image/png',
          purpose: 'any'
        },
        {
          src: '/icons/icon-512.png',
          sizes: '512x512',
          type: 'image/png',
          purpose: 'any'
        },
        {
          src: '/icons/icon-maskable-192.png',
          sizes: '192x192',
          type: 'image/png',
          purpose: 'maskable'
        },
        {
          src: '/icons/icon-maskable-512.png',
          sizes: '512x512',
          type: 'image/png',
          purpose: 'maskable'
        }
      ]
    },
    workbox: {
      navigateFallback: '/',
      navigateFallbackDenylist: [/^\/api\//, /^\/_nuxt\//],
      runtimeCaching: [
        {
          // 数据接口：在线优先（5 秒超时回退），离线时读取上次缓存；
          // 原先是 NetworkOnly，离线打开只剩壳、所有页面都报加载失败。
          urlPattern: /^\/api\/.*/i,
          method: 'GET',
          handler: 'NetworkFirst',
          options: {
            cacheName: 'api-cache',
            networkTimeoutSeconds: 5,
            expiration: {
              maxEntries: 200,
              maxAgeSeconds: 60 * 60 * 24 * 7
            },
            cacheableResponse: { statuses: [0, 200] }
          }
        },
        {
          urlPattern: /\.(png|jpg|jpeg|svg|gif|webp|ico)$/i,
          handler: 'CacheFirst',
          options: {
            cacheName: 'image-cache',
            expiration: {
              maxEntries: 100,
              maxAgeSeconds: 60 * 60 * 24 * 30
            }
          }
        },
        {
          urlPattern: /\.(css|js)$/i,
          handler: 'StaleWhileRevalidate',
          options: {
            cacheName: 'static-cache',
            expiration: {
              maxEntries: 60,
              maxAgeSeconds: 60 * 60 * 24 * 7
            }
          }
        },
        {
          urlPattern: /^https:\/\/i[0-9]\.hdslb\.com\/.*/i,
          handler: 'CacheFirst',
          options: {
            cacheName: 'bilibili-image-cache',
            expiration: {
              maxEntries: 200,
              maxAgeSeconds: 60 * 60 * 24 * 7
            }
          }
        }
      ]
    },
    client: {
      installPrompt: true
    },
    devOptions: {
      enabled: false
    }
  },

  vite: {
    define: {
      __VUE_PROD_HYDRATION_MISMATCH_DETAILS__: 'false'
    }
  }
});
