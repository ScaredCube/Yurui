import { useEffect, useMemo, useRef, useState, type ReactNode } from 'react';
import { ExternalLink, Maximize2, Minimize2, RotateCw } from 'lucide-react';
import { withBase } from '~/lib/base-path';
import { UI_COPY, type Locale } from '~/lib/i18n';
import { useYuruiTheme } from '~/lib/theme-context';

interface WasmCanvasProps {
  story: string;
  title?: string;
  locale?: Locale;
  height?: number | string;
  /** Keep iframe alive once mounted (ideal for component story & playground pages). */
  keepAlive?: boolean;
  className?: string;
  hideChrome?: boolean;
  frameless?: boolean;
  headerClassName?: string;
  headerLeft?: ReactNode;
  headerCenter?: ReactNode;
  headerRight?: ReactNode;
  bodyOverlay?: ReactNode;
}

export function WasmCanvas({
  story,
  title,
  locale = 'en',
  height = 420,
  keepAlive = false,
  className = '',
  hideChrome = false,
  frameless = false,
  headerClassName = '',
  headerLeft,
  headerCenter,
  headerRight,
  bodyOverlay,
}: WasmCanvasProps) {
  const { theme, registerFrame } = useYuruiTheme();
  const containerRef = useRef<HTMLDivElement>(null);
  const iframeRef = useRef<HTMLIFrameElement>(null);

  const [inView, setInView] = useState(keepAlive);
  const [hasMountedOnce, setHasMountedOnce] = useState(keepAlive);
  const [ready, setReady] = useState(false);
  const [reloadNonce, setReloadNonce] = useState(0);
  const [isFullscreen, setIsFullscreen] = useState(false);

  // Capture initial theme at mount/reload time so changing theme later uses postMessage without reloading WASM
  const initialParamsRef = useRef(theme);
  const [mountKey, setMountKey] = useState(() => `${story}-${reloadNonce}`);

  useEffect(() => {
    initialParamsRef.current = theme;
    setReady(false);
    setMountKey(`${story}-${reloadNonce}`);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [story, reloadNonce]);

  useEffect(() => {
    if (keepAlive) {
      setInView(true);
      setHasMountedOnce(true);
      return;
    }
    const el = containerRef.current;
    if (!el || typeof IntersectionObserver === 'undefined') {
      setInView(true);
      setHasMountedOnce(true);
      return;
    }
    const observer = new IntersectionObserver(
      (entries) => {
        const entry = entries[0];
        if (!entry) return;
        if (entry.isIntersecting) {
          setInView(true);
          setHasMountedOnce(true);
        } else {
          // Release offscreen WebGL2 contexts on multi-band pages to stay well within browser limits
          setInView(false);
          setReady(false);
        }
      },
      { rootMargin: '220px 0px' },
    );
    observer.observe(el);
    return () => observer.disconnect();
  }, [keepAlive]);

  const shouldRenderIframe = keepAlive ? hasMountedOnce : inView;

  useEffect(() => {
    if (!shouldRenderIframe) return;
    return registerFrame(iframeRef.current);
  }, [shouldRenderIframe, mountKey, registerFrame]);

  useEffect(() => {
    function onMessage(ev: MessageEvent) {
      if (!iframeRef.current || ev.source !== iframeRef.current.contentWindow) return;
      if (ev.data && ev.data.type === 'yurui:ready') {
        setReady(true);
        // Push latest theme immediately in case user switched theme while WASM was booting
        iframeRef.current.contentWindow?.postMessage(
          {
            type: 'yurui:theme',
            mode: theme.mode,
            preset: theme.preset,
            contrast: theme.contrast,
          },
          '*',
        );
      }
    }
    window.addEventListener('message', onMessage);
    return () => window.removeEventListener('message', onMessage);
  }, [theme]);

  useEffect(() => {
    function onFsChange() {
      setIsFullscreen(document.fullscreenElement === containerRef.current);
    }
    document.addEventListener('fullscreenchange', onFsChange);
    return () => document.removeEventListener('fullscreenchange', onFsChange);
  }, []);

  const embedSrc = useMemo(() => {
    const p = initialParamsRef.current;
    const qs = new URLSearchParams({
      story,
      mode: p.mode,
      preset: p.preset,
      contrast: p.contrast,
    });
    return `${withBase('/wasm/embed.html')}?${qs.toString()}`;
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [mountKey]);

  const standaloneUrl = useMemo(() => {
    const qs = new URLSearchParams({
      story,
      mode: theme.mode,
      preset: theme.preset,
      contrast: theme.contrast,
    });
    return `${withBase('/wasm/embed.html')}?${qs.toString()}`;
  }, [story, theme]);

  const toggleFullscreen = async () => {
    const el = containerRef.current;
    if (!el) return;
    try {
      if (document.fullscreenElement === el) {
        await document.exitFullscreen();
      } else {
        await el.requestFullscreen();
      }
    } catch {
      // Ignore fullscreen rejection
    }
  };

  const t = UI_COPY[locale].canvas;

  return (
    <div
      ref={containerRef}
      className={`flex flex-col overflow-hidden bg-[var(--yurui-bg-surface)] ${
        frameless ? '' : 'yurui-container border border-[var(--yurui-border-subtle)]'
      } ${className}`}
      style={frameless ? undefined : { boxShadow: 'var(--yurui-shadow-subtle)' }}
    >
      {!hideChrome && (
        <div
          className={`flex h-10 shrink-0 items-center justify-between gap-2 border-b border-[var(--yurui-border-subtle)] bg-[var(--yurui-bg-surface)] px-3.5 text-xs ${headerClassName}`}
        >
          <div className="flex min-w-0 items-center gap-2">
            {headerLeft ?? (
              <span className="truncate font-medium text-[var(--yurui-text-primary)]">
                {title || story}
              </span>
            )}
          </div>

          {headerCenter && <div className="flex shrink-0 items-center">{headerCenter}</div>}

          <div className="flex shrink-0 items-center gap-1">
            {headerRight ?? (
              <>
                <button
                  type="button"
                  onClick={() => setReloadNonce((n) => n + 1)}
                  title={t.reload}
                  aria-label={t.reload}
                  className="yurui-control inline-flex h-7 w-7 items-center justify-center text-[var(--yurui-text-secondary)] transition-colors hover:bg-[var(--yurui-bg-hover)] hover:text-[var(--yurui-text-primary)] cursor-pointer"
                >
                  <RotateCw className="h-3.5 w-3.5" />
                </button>
                <a
                  href={standaloneUrl}
                  target="_blank"
                  rel="noreferrer"
                  title={t.openAlone}
                  aria-label={t.openAlone}
                  className="yurui-control inline-flex h-7 w-7 items-center justify-center text-[var(--yurui-text-secondary)] transition-colors hover:bg-[var(--yurui-bg-hover)] hover:text-[var(--yurui-text-primary)]"
                >
                  <ExternalLink className="h-3.5 w-3.5" />
                </a>
                <button
                  type="button"
                  onClick={toggleFullscreen}
                  title={isFullscreen ? t.exitFullscreen : t.fullscreen}
                  aria-label={isFullscreen ? t.exitFullscreen : t.fullscreen}
                  className="yurui-control inline-flex h-7 w-7 items-center justify-center text-[var(--yurui-text-secondary)] transition-colors hover:bg-[var(--yurui-bg-hover)] hover:text-[var(--yurui-text-primary)] cursor-pointer"
                >
                  {isFullscreen ? (
                    <Minimize2 className="h-3.5 w-3.5" />
                  ) : (
                    <Maximize2 className="h-3.5 w-3.5" />
                  )}
                </button>
              </>
            )}
          </div>
        </div>
      )}

      <div
        className="relative w-full bg-[var(--yurui-bg-canvas)]"
        style={{
          height: isFullscreen ? '100%' : typeof height === 'number' ? `${height}px` : height,
          flex: isFullscreen ? '1 1 auto' : undefined,
        }}
      >
        {!ready && (
          <div className="pointer-events-none absolute inset-0 z-10 flex flex-col items-center justify-center gap-2.5 bg-[var(--yurui-bg-canvas)] text-xs text-[var(--yurui-text-secondary)]">
            <div className="h-5 w-5 animate-spin rounded-full border-2 border-[var(--yurui-border-strong)] border-t-[var(--yurui-accent)]" />
            <span className="font-mono text-[11px]">Loading…</span>
          </div>
        )}

        {shouldRenderIframe && (
          <iframe
            key={mountKey}
            ref={iframeRef}
            src={embedSrc}
            title={title || `Yurui live ${story}`}
            className={`h-full w-full border-0 transition-opacity duration-200 ${
              ready ? 'opacity-100' : 'opacity-0'
            }`}
            allow="clipboard-write"
          />
        )}

        {bodyOverlay}
      </div>
    </div>
  );
}
