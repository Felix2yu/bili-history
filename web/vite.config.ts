import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import { vitePreprocess } from '@sveltejs/vite-plugin-svelte';
import tailwindcss from '@tailwindcss/vite';
import { VitePWA } from 'vite-plugin-pwa';
import { fileURLToPath } from 'node:url';
import { defineConfig } from 'vite';

// 开发期 API 代理到 Go 后端（SERVER_URLS 里的默认端口）；生产由 Go 单二进制同源托管。
const api = 'http://127.0.0.1:8899';

// SvelteKit 3 下 vite-plugin-pwa 的 precache 清单在 adapter 写出 index.html 之前
// 生成，根入口必须显式补录，否则离线导航（与 SW 初始化）会失败。同 qingye。
const BUILD_REVISION = Date.now().toString();

export default defineConfig({
  plugins: [
    tailwindcss(),
    // SvelteKit 3 起配置统一由 sveltekit() 插件承接
    sveltekit({
      preprocess: vitePreprocess(),
      compilerOptions: {
        // 全局强制 Svelte 5 runes 模式，防止误写遗留语法而不报错
        runes: true,
        warningFilter(warning) {
          return ![
            'state_referenced_locally',
            'a11y_click_events_have_key_events',
            'a11y_no_static_element_interactions',
            'a11y_consider_explicit_label',
            'a11y_label_has_associated_control',
            'a11y_missing_attribute',
            'a11y_no_noninteractive_element_interactions',
            'a11y_no_noninteractive_element_to_interactive_role',
            'a11y_interactive_supports_focus',
            'css_unused_selector',
            'action_deprecated',
            'class_directive_deprecated',
            'const_tag_deprecated',
            'element_invalid_self_closing_tag',
            'node_invalid_placement_ssr'
          ].includes(warning.code);
        },
        // 保留页面中的顶层 await（useAsyncData 初始数据）写法
        experimental: { async: true }
      },
      // 纯 SPA：产物直落 go:embed 目录 internal/web/dist，不再经 .output 中转拷贝
      adapter: adapter({
        pages: '../internal/web/dist',
        assets: '../internal/web/dist',
        fallback: 'index.html',
        precompress: false,
        strict: false
      })
    }),
    ...VitePWA({
      // manifest 由下方配置生成
      registerType: 'autoUpdate',
      // 显式钉死根路径：不设时客户端注册代码里写的是相对路径 `./sw.js`，
      // 深链（/date/2026…）下会解析成 /date/sw.js 而 404。
      base: '/',
      // kit3 无 transformIndexHtml，HTML 注入不生效：必须显式 false + 应用内手动注册
      injectRegister: false,
      // sw.js 必须落进 kit 的 client 产物目录，才能被 adapter 一并复制进 dist/
      outDir: '.svelte-kit/output/client',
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
        categories: ['entertainment', 'utilities'],
        start_url: '/',
        icons: [
          { src: '/icons/icon-192.png', sizes: '192x192', type: 'image/png', purpose: 'any' },
          { src: '/icons/icon-512.png', sizes: '512x512', type: 'image/png', purpose: 'any' },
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
        globDirectory: '.svelte-kit/output/client',
        globPatterns: ['**/*.{js,css,html,ico,png,svg,webp,webmanifest}'],
        additionalManifestEntries: [{ url: '/index.html', revision: BUILD_REVISION }],
        // 预缓存里只有 /index.html（不存在根路径条目），回落目标必须指向它；
        // 否则 Workbox 在 createHandlerBoundToURL('/') 阶段直接抛 non-precached-url。
        navigateFallback: '/index.html',
        // 数据接口与健康检查不走导航回落
        navigateFallbackDenylist: [/^\/api\//],
        cleanupOutdatedCaches: true,
        clientsClaim: true,
        skipWaiting: true,
        // 以下四条 runtimeCaching 承接自原 PWA workbox 配置
        runtimeCaching: [
          {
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
      devOptions: { enabled: false }
    })
  ],
  resolve: {
    alias: {
      '~': fileURLToPath(new URL('./src', import.meta.url))
    }
  },
  server: {
    port: 5173,
    proxy: { '/api': { target: api, changeOrigin: true } }
  }
});
