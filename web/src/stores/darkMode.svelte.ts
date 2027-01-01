export const THEME_PRESETS = [
  { id: 'sakura', name: '樱花粉', color: '#fb7299' },
  { id: 'ocean', name: '海洋蓝', color: '#3b82f6' },
  { id: 'forest', name: '森林绿', color: '#10b981' },
  { id: 'amber', name: '琥珀橙', color: '#f59e0b' },
  { id: 'lavender', name: '薰衣草', color: '#8b5cf6' },
  { id: 'mint', name: '薄荷青', color: '#14b8a6' },
  { id: 'midnight', name: '暗夜金', color: '#eab308' },
  { id: 'crimson', name: '烈焰红', color: '#ef4444' }
];

export const FONT_SIZE_PRESETS = [
  { id: 'small', label: '小', size: '14px' },
  { id: 'default', label: '中', size: '16px' },
  { id: 'large', label: '大', size: '18px' }
];

const isClient = typeof window !== 'undefined';

export interface DarkModeStore {
  isDarkMode: boolean;
  darkMode: string;
  themeColor: string;
  fontSize: string;
  initialized: boolean;
  currentTheme: (typeof THEME_PRESETS)[number];
  initDarkMode(): Promise<void>;
  setupSystemListener(): void;
  applyThemeColor(): void;
  applyFontSize(): void;
  setFontSize(sizeId: string): Promise<void>;
  applyDarkMode(): void;
  setDarkMode(mode: string): Promise<void>;
  setThemeColor(themeId: string): Promise<void>;
  toggleDarkMode(): void;
}

function createDarkModeStore(): DarkModeStore {
  let isDarkMode = $state(false);
  let darkMode = $state('system');
  let themeColor = $state('sakura');
  let fontSize = $state('default');
  let initialized = $state(false);

  let mediaQuery: MediaQueryList | null = null;
  let mediaQueryHandler: (() => void) | null = null;

  const applyThemeColor = () => {
    if (!isClient) return;
    document.documentElement.setAttribute('data-theme', themeColor);
  };

  const applyFontSize = () => {
    if (!isClient) return;
    const preset = FONT_SIZE_PRESETS.find((item) => item.id === fontSize) || FONT_SIZE_PRESETS[1];
    document.documentElement.style.fontSize = preset.size;
  };

  const applyDarkMode = () => {
    if (!isClient) return;

    let shouldBeDark: boolean;
    if (darkMode === 'system') {
      shouldBeDark = window.matchMedia('(prefers-color-scheme: dark)').matches;
    } else {
      shouldBeDark = darkMode === 'dark';
    }

    isDarkMode = shouldBeDark;
    if (shouldBeDark) {
      document.documentElement.classList.add('dark');
    } else {
      document.documentElement.classList.remove('dark');
    }
  };

  const setupSystemListener = () => {
    if (!isClient) return;
    if (mediaQuery && mediaQueryHandler) {
      mediaQuery.removeEventListener('change', mediaQueryHandler);
    }
    mediaQuery = window.matchMedia('(prefers-color-scheme: dark)');
    mediaQueryHandler = () => {
      if (darkMode === 'system') {
        applyDarkMode();
      }
    };
    mediaQuery.addEventListener('change', mediaQueryHandler);
  };

  const initDarkMode = async () => {
    if (!isClient || initialized) return;

    try {
      const { getAppearanceConfig } = await import('~/utils/api');
      const response = await getAppearanceConfig();
      if (response.data && response.data.success) {
        darkMode = response.data.dark_mode || 'system';
        themeColor = response.data.theme_color || 'sakura';
      }
    } catch (error) {
      console.error('获取外观配置失败，使用默认值:', error);
      darkMode = 'system';
      themeColor = 'sakura';
    }

    try {
      const savedTheme = localStorage.getItem('themeColor');
      if (savedTheme && THEME_PRESETS.some((item) => item.id === savedTheme)) {
        themeColor = savedTheme;
      }
      const savedFontSize = localStorage.getItem('fontSize');
      if (savedFontSize && FONT_SIZE_PRESETS.some((item) => item.id === savedFontSize)) {
        fontSize = savedFontSize;
      }
      localStorage.setItem('darkMode', darkMode);
      localStorage.setItem('themeColor', themeColor);
      localStorage.setItem('fontSize', fontSize);
    } catch {
      // localStorage 不可用（隐私模式 / 配额满）时静默降级，不影响内存态
    }

    applyThemeColor();
    applyDarkMode();
    applyFontSize();
    setupSystemListener();
    initialized = true;
  };

  const setFontSize = async (sizeId: string) => {
    if (!FONT_SIZE_PRESETS.some((item) => item.id === sizeId)) return;

    fontSize = sizeId;
    applyFontSize();

    try {
      localStorage.setItem('fontSize', sizeId);
    } catch {
      // 同上：持久化失败不阻断交互
    }
  };

  const setDarkMode = async (mode: string) => {
    if (!['system', 'light', 'dark'].includes(mode)) return;

    darkMode = mode;
    applyDarkMode();

    try {
      localStorage.setItem('darkMode', mode);
    } catch {
      // 同上：持久化失败不阻断交互
    }

    if (isClient) {
      try {
        const { updateAppearanceConfig } = await import('~/utils/api');
        await updateAppearanceConfig({ dark_mode: mode, theme_color: themeColor });
      } catch (error) {
        console.error('保存外观配置失败:', error);
      }
    }
  };

  const setThemeColor = async (themeId: string) => {
    if (!THEME_PRESETS.some((item) => item.id === themeId)) return;

    themeColor = themeId;
    applyThemeColor();

    try {
      localStorage.setItem('themeColor', themeId);
    } catch {
      // 同上：持久化失败不阻断交互
    }

    if (isClient) {
      try {
        const { updateAppearanceConfig } = await import('~/utils/api');
        await updateAppearanceConfig({ dark_mode: darkMode, theme_color: themeId });
      } catch (error) {
        console.error('保存外观配置失败:', error);
      }
    }
  };

  const toggleDarkMode = () => {
    const modes = ['light', 'dark'];
    const currentMode = darkMode === 'system' ? (isDarkMode ? 'dark' : 'light') : darkMode;
    const currentIndex = modes.indexOf(currentMode);
    const nextMode = modes[(currentIndex + 1) % modes.length];
    void setDarkMode(nextMode);
  };

  return {
    get isDarkMode() {
      return isDarkMode;
    },
    get darkMode() {
      return darkMode;
    },
    set darkMode(value: string) {
      darkMode = value;
    },
    get themeColor() {
      return themeColor;
    },
    get fontSize() {
      return fontSize;
    },
    get initialized() {
      return initialized;
    },
    get currentTheme() {
      return THEME_PRESETS.find((item) => item.id === themeColor) || THEME_PRESETS[0];
    },
    initDarkMode,
    setupSystemListener,
    applyThemeColor,
    applyFontSize,
    setFontSize,
    applyDarkMode,
    setDarkMode,
    setThemeColor,
    toggleDarkMode
  };
}

const store = createDarkModeStore();

export function useDarkMode(): DarkModeStore {
  return store;
}
