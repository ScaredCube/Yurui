import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState } from 'react';

export type ThemeMode = 'dark' | 'light';
export type ThemePreset = 'lavender' | 'sakura' | 'ink';
export type ThemeContrast = 'standard' | 'medium' | 'high';

export interface YuruiThemeState {
  mode: ThemeMode;
  preset: ThemePreset;
  contrast: ThemeContrast;
}

export const DEFAULT_THEME: YuruiThemeState = {
  mode: 'dark',
  preset: 'lavender',
  contrast: 'standard',
};

const STORAGE_KEY = 'yurui-website-theme';

interface ThemeContextValue {
  theme: YuruiThemeState;
  setMode: (mode: ThemeMode) => void;
  toggleMode: () => void;
  setPreset: (preset: ThemePreset) => void;
  setContrast: (contrast: ThemeContrast) => void;
  setThemeState: (next: Partial<YuruiThemeState>) => void;
  registerFrame: (frame: HTMLIFrameElement | null) => () => void;
}

const ThemeContext = createContext<ThemeContextValue | null>(null);

function applyDomTheme(t: YuruiThemeState) {
  if (typeof document === 'undefined') return;
  const root = document.documentElement;
  root.classList.remove('dark', 'light');
  root.classList.add(t.mode);
  root.setAttribute('data-yurui-preset', t.preset);
  root.setAttribute('data-yurui-contrast', t.contrast);
  root.style.colorScheme = t.mode;
}

function loadStoredTheme(): YuruiThemeState {
  if (typeof window === 'undefined') return DEFAULT_THEME;
  try {
    const raw = window.localStorage.getItem(STORAGE_KEY);
    if (!raw) return DEFAULT_THEME;
    const parsed = JSON.parse(raw) as Partial<YuruiThemeState>;
    return {
      mode: parsed.mode === 'light' ? 'light' : 'dark',
      preset:
        parsed.preset === 'sakura' || parsed.preset === 'ink' || parsed.preset === 'lavender'
          ? parsed.preset
          : 'lavender',
      contrast:
        parsed.contrast === 'medium' || parsed.contrast === 'high' || parsed.contrast === 'standard'
          ? parsed.contrast
          : 'standard',
    };
  } catch {
    return DEFAULT_THEME;
  }
}

export function YuruiThemeProvider({ children }: { children: React.ReactNode }) {
  const [theme, setTheme] = useState<YuruiThemeState>(DEFAULT_THEME);
  const [hydrated, setHydrated] = useState(false);
  const framesRef = useRef<Set<HTMLIFrameElement>>(new Set());

  useEffect(() => {
    const stored = loadStoredTheme();
    setTheme(stored);
    applyDomTheme(stored);
    setHydrated(true);
  }, []);

  const broadcastToFrames = useCallback((next: YuruiThemeState) => {
    const payload = {
      type: 'yurui:theme',
      mode: next.mode,
      preset: next.preset,
      contrast: next.contrast,
    };
    for (const frame of framesRef.current) {
      try {
        frame.contentWindow?.postMessage(payload, '*');
      } catch {
        // Ignore detached frames
      }
    }
  }, []);

  useEffect(() => {
    if (!hydrated) return;
    applyDomTheme(theme);
    try {
      window.localStorage.setItem(STORAGE_KEY, JSON.stringify(theme));
    } catch {
      // Ignore storage quota errors
    }
    broadcastToFrames(theme);
  }, [theme, hydrated, broadcastToFrames]);

  const setThemeState = useCallback((partial: Partial<YuruiThemeState>) => {
    setTheme((prev) => ({ ...prev, ...partial }));
  }, []);

  const setMode = useCallback((mode: ThemeMode) => setThemeState({ mode }), [setThemeState]);
  const toggleMode = useCallback(
    () => setTheme((prev) => ({ ...prev, mode: prev.mode === 'dark' ? 'light' : 'dark' })),
    [],
  );
  const setPreset = useCallback((preset: ThemePreset) => setThemeState({ preset }), [setThemeState]);
  const setContrast = useCallback(
    (contrast: ThemeContrast) => setThemeState({ contrast }),
    [setThemeState],
  );

  const registerFrame = useCallback(
    (frame: HTMLIFrameElement | null) => {
      if (!frame) return () => {};
      framesRef.current.add(frame);
      return () => {
        framesRef.current.delete(frame);
      };
    },
    [],
  );

  const value = useMemo<ThemeContextValue>(
    () => ({
      theme,
      setMode,
      toggleMode,
      setPreset,
      setContrast,
      setThemeState,
      registerFrame,
    }),
    [theme, setMode, toggleMode, setPreset, setContrast, setThemeState, registerFrame],
  );

  return <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>;
}

export function useYuruiTheme(): ThemeContextValue {
  const ctx = useContext(ThemeContext);
  if (!ctx) {
    throw new Error('useYuruiTheme must be used inside YuruiThemeProvider');
  }
  return ctx;
}
