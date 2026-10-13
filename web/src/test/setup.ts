import '@testing-library/jest-dom/vitest';
import { cleanup } from '@testing-library/react';
import { afterEach, vi } from 'vitest';
import { mockMatchMedia } from './matchMedia';

const { getComputedStyle } = window;

window.getComputedStyle = (element) => getComputedStyle(element);

window.HTMLElement.prototype.scrollIntoView = vi.fn();

Object.defineProperty(document, 'fonts', {
  writable: true,
  configurable: true,
  value: {
    addEventListener: vi.fn(),
    removeEventListener: vi.fn(),
    ready: Promise.resolve(),
  },
});

class ResizeObserverMock {
  observe() {}
  unobserve() {}
  disconnect() {}
}

window.ResizeObserver = ResizeObserverMock;

mockMatchMedia();

afterEach(() => {
  cleanup();
  window.localStorage.clear();
  mockMatchMedia();
});

export { mockMatchMedia };
