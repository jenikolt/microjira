import type { MantineColorScheme, MantineColorSchemeManager } from '@mantine/core';

const schemeQuery = /^\s*\(\s*prefers-color-scheme\s*:\s*(light|dark)\s*\)\s*$/;

/**
 * installColorScheme makes the OS color scheme of the frame page `scheme`:
 * `matchMedia('(prefers-color-scheme: …)')` answers it, so Mantine resolves the
 * theme control «Авто» to the variant's scheme (brief §13). Every other media
 * query keeps the real answer (the mobile layout reads the viewport width).
 */
export function installColorScheme(scheme: 'light' | 'dark'): void {
  const realMatchMedia = window.matchMedia.bind(window);

  window.matchMedia = (query: string): MediaQueryList => {
    const match = schemeQuery.exec(query);
    if (match === null) {
      return realMatchMedia(query);
    }

    const list: MediaQueryList = {
      matches: match[1] === scheme,
      media: query,
      onchange: null,
      addListener: () => undefined,
      removeListener: () => undefined,
      addEventListener: () => undefined,
      removeEventListener: () => undefined,
      dispatchEvent: () => false,
    };

    return list;
  };
}

/**
 * memoryColorSchemeManager keeps the theme control value in memory: every frame
 * starts on «Авто», and the iframes of the gallery, which share one origin and
 * one localStorage, never change each other's scheme.
 */
export function memoryColorSchemeManager(): MantineColorSchemeManager {
  let value: MantineColorScheme | null = null;

  return {
    get: (defaultValue) => value ?? defaultValue,
    set: (next) => {
      value = next;
    },
    subscribe: () => undefined,
    unsubscribe: () => undefined,
    clear: () => {
      value = null;
    },
  };
}
