import '@testing-library/jest-dom/vitest';
import { cleanup } from '@testing-library/react';
import { afterAll, afterEach, beforeAll, vi } from 'vitest';
import { mockMatchMedia } from './matchMedia';
import { server } from './msw/server';

// MSW answers every API call of the tests; an unhandled one is a bug (A-15).
// MSW 3.0.3 names the option `onUnhandledFrame`.
beforeAll(() => server.listen({ onUnhandledFrame: 'error' }));

const { getComputedStyle } = window;

window.getComputedStyle = (element) => getComputedStyle(element);

window.HTMLElement.prototype.scrollIntoView = vi.fn();

// jsdom has no layout: ProseMirror measures the caret of the Description editor when it
// scrolls a selection into view, and a missing method there is an unhandled error (016).
Range.prototype.getClientRects = () => [] as unknown as DOMRectList;
Range.prototype.getBoundingClientRect = () => new DOMRect();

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
  server.resetHandlers();
  cleanup();
  window.localStorage.clear();
  mockMatchMedia();
});

afterAll(() => server.close());

export { mockMatchMedia };
