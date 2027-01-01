import js from '@eslint/js';
import prettier from 'eslint-config-prettier';
import svelte from 'eslint-plugin-svelte';
import { defineConfig } from 'eslint/config';
import globals from 'globals';
import ts from 'typescript-eslint';

export default defineConfig(
  // 生成产物与依赖目录不参与检查，eslint 只看 Svelte/TS 源码
  {
    ignores: ['dist/', 'node_modules/', '.svelte-kit/', '.svelte-check/']
  },
  js.configs.recommended,
  ts.configs.recommended,
  svelte.configs.recommended,
  prettier,
  svelte.configs.prettier,
  {
    languageOptions: { globals: { ...globals.browser, ...globals.node } },
    rules: {
      // 类型由 svelte-check 负责，no-undef 在 TS 项目里会误报全局类型
      'no-undef': 'off',
      // 存量放宽：这两类在既有代码里成片存在，一次性改造等于重写前端。
      // 降为 warn 保留可见性，新代码不应再引入。
      '@typescript-eslint/no-explicit-any': 'warn',
      // Date/Map/Set 在组件中多用于一次性计算（日期格式化、去重），并非响应式状态；
      // 迁到 SvelteDate 只会增加代理开销，故对存量计算保持原生对象。
      'svelte/prefer-svelte-reactivity': 'off',
      // SPA 导航统一经 goto/history.back（参数为运行时拼接字符串），
      // 静态路由 id 无法在调用点解析，故关闭此规则。
      'svelte/no-navigation-without-resolve': 'off',
      // `_` 是「有意丢弃」的约定写法（忽略的回调参数）；
      // ignoreRestSiblings：解构排除字段（const { a, b, ...rest } = params 里 a/b
      // 只为从 rest 中剔除、并不单独使用）是本仓常见写法（如 downloadCollection
      // 剔除 cid），默认 false 会把这种刻意排除误报为未使用——沿用既有配置。
      '@typescript-eslint/no-unused-vars': [
        'error',
        {
          argsIgnorePattern: '^_',
          varsIgnorePattern: '^_',
          caughtErrors: 'none',
          ignoreRestSiblings: true
        }
      ]
    }
  },
  {
    files: ['**/*.svelte', '**/*.svelte.ts', '**/*.svelte.js'],
    languageOptions: {
      parserOptions: {
        extraFileExtensions: ['.svelte'],
        parser: ts.parser
      }
    }
  },
  {
    // {\@html} 豁免（受控 HTML 注入的白名单）：
    // - analytics 目录：洞察文本统一走 utils/escapeHtml 转义后再包 <span>；
    // - Settings / VideoRecord / HistoryContent / SchedulerTasks：内容为受控 SVG 图标、
    //   内部固定模板或经 highlightText 转义后的关键词高亮。
    files: [
      'src/components/analytics/**/*.svelte',
      'src/components/Settings.svelte',
      'src/components/VideoRecord.svelte',
      'src/components/HistoryContent.svelte',
      'src/components/page/SchedulerTasks.svelte'
    ],
    rules: {
      'svelte/no-at-html-tags': 'off'
    }
  }
);
