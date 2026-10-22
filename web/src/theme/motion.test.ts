import type { DropAnimationFunctionArguments } from '@dnd-kit/core';
import { MantineProvider } from '@mantine/core';
import { act, renderHook, waitFor } from '@testing-library/react';
import { createElement, type ReactNode } from 'react';
import { describe, expect, it, vi } from 'vitest';
import {
  DROP_SETTLE_MS,
  dropAnimation,
  EASE_IN_OUT,
  EASE_OUT,
  FADE,
  MODAL_CLOSE_MS,
  motionVariables,
  overlayTransitions,
  SMOOTH,
  SNAPPY,
  SPRING_SMOOTH,
  SPRING_SNAPPY,
  sortableTransition,
  springTiming,
  unscaledRect,
  useModalPresence,
} from './motion';
import { reducedMotionTheme, theme } from './theme';

/** The points of a CSS `linear()` easing. */
function points(easing: string): number[] {
  const inner = /^linear\((.*)\)$/.exec(easing)?.[1] ?? '';

  return inner.split(',').map((point) => Number.parseFloat(point));
}

// Brief §16, transcribed by hand: the brief is the oracle, this is regression proof.
describe('motion tokens', () => {
  it('match the Motion sheet', () => {
    expect(SPRING_SNAPPY).toEqual({ response: 0.3, damping: 0.86 });
    expect(SPRING_SMOOTH).toEqual({ response: 0.45, damping: 1 });
    expect(EASE_OUT).toEqual({ duration: 180, easing: 'cubic-bezier(.2, .8, .2, 1)' });
    expect(EASE_IN_OUT).toEqual({ duration: 240, easing: 'cubic-bezier(.4, 0, .2, 1)' });
    expect(FADE).toEqual({ duration: 120, easing: 'linear' });
    expect(MODAL_CLOSE_MS).toBe(180);
    expect(DROP_SETTLE_MS).toBe(300);
  });

  it('turns spring.smooth into a linear() curve from 0 to 1 without overshoot', () => {
    const curve = points(SMOOTH.easing);

    expect(SMOOTH.duration).toBeGreaterThan(0);
    expect(curve[0]).toBe(0);
    expect(curve.at(-1)).toBe(1);
    expect(Math.max(...curve)).toBeLessThanOrEqual(1);
    expect(curve).toEqual([...curve].sort((a, b) => a - b));
  });

  it('turns spring.snappy into a faster curve with a small overshoot', () => {
    const curve = points(SNAPPY.easing);

    expect(SNAPPY.duration).toBeLessThan(SMOOTH.duration);
    expect(Math.max(...curve)).toBeGreaterThan(1);
    expect(Math.max(...curve)).toBeLessThan(1.01);
  });

  it('samples the spring with the sheet physics: a stiffer spring settles sooner', () => {
    expect(springTiming({ response: 0.2, damping: 1 }).duration).toBeLessThan(SMOOTH.duration);
  });

  it('exposes the CSS timings to the stylesheets', () => {
    expect(motionVariables).toEqual({
      '--mj-spring-snappy': `${SNAPPY.duration}ms ${SNAPPY.easing}`,
      '--mj-spring-smooth': `${SMOOTH.duration}ms ${SMOOTH.easing}`,
      '--mj-ease-out': '180ms cubic-bezier(.2, .8, .2, 1)',
      '--mj-ease-in-out': '240ms cubic-bezier(.4, 0, .2, 1)',
      '--mj-fade': '120ms linear',
    });
  });
});

describe('overlayTransitions', () => {
  it('opens a Modal on spring.smooth and closes it on the same path in 180 ms', () => {
    const { modal } = overlayTransitions(false);

    // Mantine's timer (scroll lock) follows the close; the CSS timing is per state.
    expect(modal.duration).toBe(180);
    expect(modal.exitDuration).toBe(180);
    expect(modal.transition).toEqual({
      in: {
        transform: 'none',
        opacity: 1,
        transitionDuration: `${SMOOTH.duration}ms`,
        transitionTimingFunction: SMOOTH.easing,
      },
      out: {
        transform: 'translateY(12px) scale(.96)',
        opacity: 0,
        transitionDuration: '180ms',
        transitionTimingFunction: SMOOTH.easing,
      },
      transitionProperty: 'transform, opacity',
    });
  });

  it('pops a Menu on ease.out from scale .92', () => {
    const { pop, tooltip } = overlayTransitions(false);

    expect(pop).toMatchObject({ duration: 180, timingFunction: EASE_OUT.easing });
    expect(pop.transition).toMatchObject({
      in: { opacity: 1, transform: 'scale(1)' },
      out: { opacity: 0, transform: 'scale(.92)' },
    });
    expect(tooltip.transition).toMatchObject({ common: { transformOrigin: 'bottom center' } });
  });

  it('fades the overlay dim on its own 120 ms track in both modes', () => {
    const fade = { duration: 120, exitDuration: 120, timingFunction: 'linear' };

    expect(overlayTransitions(false).overlay).toEqual(fade);
    expect(overlayTransitions(true).overlay).toEqual(fade);
  });

  it('replaces every transform by a 120 ms crossfade under reduced motion', () => {
    const reduced = overlayTransitions(true);
    const crossfade = {
      transition: 'fade',
      duration: 120,
      exitDuration: 120,
      timingFunction: 'linear',
    };

    expect(reduced.modal).toEqual(crossfade);
    expect(reduced.drawer).toEqual(crossfade);
    expect(reduced.pop).toEqual(crossfade);
    expect(reduced.tooltip).toEqual(crossfade);
  });
});

describe('the theme', () => {
  it('carries the full transitions and keeps the glass defaults', () => {
    const modal = theme.components?.Modal?.defaultProps;

    expect(modal).toMatchObject({
      radius: 'xl',
      transitionProps: overlayTransitions(false).modal,
      overlayProps: { transitionProps: overlayTransitions(false).overlay },
    });
    expect(theme.components?.Menu?.defaultProps).toMatchObject({
      radius: 'lg',
      transitionProps: overlayTransitions(false).pop,
    });
  });

  it('has a reduced-motion twin with the crossfades', () => {
    const reduced = overlayTransitions(true);

    expect(reducedMotionTheme.components?.Modal?.defaultProps).toMatchObject({
      radius: 'xl',
      transitionProps: reduced.modal,
    });
    expect(reducedMotionTheme.components?.Drawer?.defaultProps).toMatchObject({
      transitionProps: reduced.drawer,
    });
    expect(reducedMotionTheme.components?.Popover?.defaultProps).toMatchObject({
      transitionProps: reduced.pop,
    });
    expect(reducedMotionTheme.components?.Tooltip?.defaultProps).toMatchObject({
      transitionProps: reduced.tooltip,
    });
  });
});

describe('drag & drop motion', () => {
  it('slides the siblings on ease.inOut, or not at all under reduced motion', () => {
    expect(sortableTransition(false)).toEqual({
      duration: 240,
      easing: 'cubic-bezier(.4, 0, .2, 1)',
    });
    expect(sortableTransition(true)).toBeNull();
  });

  it('settles the drop on spring.smooth in 300 ms', () => {
    expect(dropAnimation(false)).toMatchObject({ duration: 300, easing: SMOOTH.easing });
  });

  it('crossfades the drop in 120 ms under reduced motion, with no transform', () => {
    const drop = dropAnimation(true);
    const keyframes = drop.keyframes?.({} as Parameters<NonNullable<typeof drop.keyframes>>[0]);

    expect(drop).toMatchObject({ duration: 120, easing: 'linear' });
    expect(keyframes).toEqual([{ opacity: 1 }, { opacity: 0 }]);
  });

  it('marks the dropped copy as settling', () => {
    const overlayNode = document.createElement('div');
    const activeNode = document.createElement('div');
    const drop = dropAnimation(false);

    drop.sideEffects?.({
      active: { node: activeNode },
      dragOverlay: { node: overlayNode },
    } as unknown as DropAnimationFunctionArguments);

    expect(overlayNode.hasAttribute('data-settling')).toBe(true);
    expect(activeNode.style.opacity).toBe('0');
  });
});

describe('useModalPresence', () => {
  // Outside Mantine's test env: the path the app runs.
  const wrapper = ({ children }: { children: ReactNode }) =>
    createElement(MantineProvider, null, children);

  it('opens a frame after mount and leaves only when the close path ends', async () => {
    const onClose = vi.fn();
    const { result } = renderHook(() => useModalPresence(onClose), { wrapper });

    expect(result.current.opened).toBe(false);
    await waitFor(() => expect(result.current.opened).toBe(true));

    act(() => result.current.close());

    expect(result.current.opened).toBe(false);
    expect(onClose).not.toHaveBeenCalled();

    result.current.onExitTransitionEnd?.();

    expect(onClose).toHaveBeenCalledOnce();
  });
});

describe('unscaledRect', () => {
  it('measures the layout box of a pressed Card around its center', () => {
    const element = document.createElement('div');
    Object.defineProperty(element, 'offsetWidth', { value: 300 });
    Object.defineProperty(element, 'offsetHeight', { value: 60 });
    element.getBoundingClientRect = () =>
      ({ left: 103, top: 200.6, width: 294, height: 58.8 }) as DOMRect;

    expect(unscaledRect(element)).toEqual({
      left: 100,
      top: 200,
      width: 300,
      height: 60,
      right: 400,
      bottom: 260,
    });
  });
});
