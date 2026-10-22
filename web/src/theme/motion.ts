import {
  type ClientRect,
  type DropAnimation,
  defaultDropAnimationSideEffects,
} from '@dnd-kit/core';
import type { TransitionProps } from '@mantine/core';
import { useMantineEnv } from '@mantine/core';
import { useReducedMotion as useMantineReducedMotion } from '@mantine/hooks';
import { spring } from 'motion';
import { useEffect, useState } from 'react';

/**
 * A spring in the terms of the Motion sheet (brief §16): `response` is the
 * period of the undamped spring in seconds, `damping` the damping ratio.
 */
export interface SpringToken {
  response: number;
  damping: number;
}

/** A CSS timing: a duration in ms and a `transition-timing-function`. */
export interface CssTiming {
  duration: number;
  easing: string;
}

/** Brief §16 tokens. */
export const SPRING_SNAPPY: SpringToken = { response: 0.3, damping: 0.86 };
export const SPRING_SMOOTH: SpringToken = { response: 0.45, damping: 1 };
export const EASE_OUT: CssTiming = { duration: 180, easing: 'cubic-bezier(.2, .8, .2, 1)' };
export const EASE_IN_OUT: CssTiming = { duration: 240, easing: 'cubic-bezier(.4, 0, .2, 1)' };
export const FADE: CssTiming = { duration: 120, easing: 'linear' };

/** Brief §16: a Modal closes on the path it opened on, in 180 ms. */
export const MODAL_CLOSE_MS = 180;

/** Brief §16 sequence 2: the drop settles in 300 ms. */
export const DROP_SETTLE_MS = 300;

/**
 * springTiming turns a spring token into a CSS duration and a `linear()`
 * easing sampled by `motion`. The physics are the sheet's own definition:
 * stiffness (2π / response)², damping 4π · ratio / response, mass 1.
 */
export function springTiming({ response, damping }: SpringToken): CssTiming {
  const text = String(
    spring({
      keyframes: [0, 1],
      stiffness: ((2 * Math.PI) / response) ** 2,
      damping: (4 * Math.PI * damping) / response,
      mass: 1,
    }),
  );
  const space = text.indexOf(' ');

  return { duration: Number.parseFloat(text.slice(0, space)), easing: text.slice(space + 1) };
}

export const SNAPPY = springTiming(SPRING_SNAPPY);
export const SMOOTH = springTiming(SPRING_SMOOTH);

/** The CSS variables the stylesheets read: `<duration> <easing>` for `transition` and `animation`. */
export const motionVariables: Record<string, string> = {
  '--mj-spring-snappy': `${SNAPPY.duration}ms ${SNAPPY.easing}`,
  '--mj-spring-smooth': `${SMOOTH.duration}ms ${SMOOTH.easing}`,
  '--mj-ease-out': `${EASE_OUT.duration}ms ${EASE_OUT.easing}`,
  '--mj-ease-in-out': `${EASE_IN_OUT.duration}ms ${EASE_IN_OUT.easing}`,
  '--mj-fade': `${FADE.duration}ms ${FADE.easing}`,
};

type TransitionSettings = Omit<TransitionProps, 'mounted' | 'children'>;

/** Reduced motion (brief §16): every transform becomes a 120 ms crossfade. */
const CROSSFADE: TransitionSettings = {
  transition: 'fade',
  duration: FADE.duration,
  exitDuration: FADE.duration,
  timingFunction: FADE.easing,
};

/**
 * springFrom is the transition of a surface that opens on `spring.smooth` from
 * `from` and closes back to it on the same curve in 180 ms (brief §16, 1).
 * Mantine spreads the state styles after its own timing, so each state carries
 * its own duration and easing.
 */
function springFrom(from: string, withOpacity: boolean): TransitionSettings {
  return {
    transition: {
      in: {
        transform: 'none',
        ...(withOpacity ? { opacity: 1 } : {}),
        transitionDuration: `${SMOOTH.duration}ms`,
        transitionTimingFunction: SMOOTH.easing,
      },
      out: {
        transform: from,
        ...(withOpacity ? { opacity: 0 } : {}),
        transitionDuration: `${MODAL_CLOSE_MS}ms`,
        transitionTimingFunction: SMOOTH.easing,
      },
      transitionProperty: withOpacity ? 'transform, opacity' : 'transform',
    },
    // The CSS timing is per state above; `duration` is only Mantine's timer,
    // which also holds the scroll lock that long after a close.
    duration: MODAL_CLOSE_MS,
    exitDuration: MODAL_CLOSE_MS,
  };
}

/** The Mantine transitions of the overlays, full or reduced. */
export interface OverlayTransitions {
  modal: TransitionSettings;
  drawer: TransitionSettings;
  /** The dim of a Modal or the Drawer: its own 120 ms `fade` track, both modes. */
  overlay: TransitionSettings;
  /** Menu and Popover (DatePickerInput too); the origin is `.mj-pop` in global.css. Select keeps
   * Combobox's own instant dropdown. */
  pop: TransitionSettings;
  /** Every Tooltip of the app sits above its target (Mantine's default), so it pops from below. */
  tooltip: TransitionSettings;
}

/** popFrom is the `ease.out` pop of brief §16, 3. */
function popFrom(origin?: string): TransitionSettings {
  return {
    transition: {
      in: { opacity: 1, transform: 'scale(1)' },
      out: { opacity: 0, transform: 'scale(.92)' },
      ...(origin === undefined ? {} : { common: { transformOrigin: origin } }),
      transitionProperty: 'transform, opacity',
    },
    duration: EASE_OUT.duration,
    exitDuration: EASE_OUT.duration,
    timingFunction: EASE_OUT.easing,
  };
}

/**
 * overlayTransitions maps the sheet onto Mantine `transitionProps`: the Modal
 * and the Task modal open on `spring.smooth` (sequence 1), the Drawer slides in
 * on it, a dropdown or Tooltip pops on `ease.out` from its anchor corner
 * (sequence 3), and under reduced motion each one crossfades instead.
 */
export function overlayTransitions(reduced: boolean): OverlayTransitions {
  const overlay: TransitionSettings = {
    duration: FADE.duration,
    exitDuration: FADE.duration,
    timingFunction: FADE.easing,
  };

  if (reduced) {
    return { modal: CROSSFADE, drawer: CROSSFADE, overlay, pop: CROSSFADE, tooltip: CROSSFADE };
  }

  return {
    modal: springFrom('translateY(12px) scale(.96)', true),
    // The Drawer floats 8 px from the edge (brief §6.2) and casts a shadow.
    drawer: springFrom('translateX(calc(-100% - 32px))', false),
    overlay,
    pop: popFrom(),
    tooltip: popFrom('bottom center'),
  };
}

/** @dnd-kit `transition` of a sortable: siblings slide on `ease.inOut`; none under reduced motion. */
export function sortableTransition(reduced: boolean) {
  return reduced ? null : { duration: EASE_IN_OUT.duration, easing: EASE_IN_OUT.easing };
}

/** The object form of a @dnd-kit drop animation (the package does not export its name). */
type DropAnimationOptions = Exclude<DropAnimation, (...args: never[]) => unknown>;

/** The attribute the dropped Card copy gets while it settles (Card.module.css). */
export const SETTLING_ATTRIBUTE = 'data-settling';

/**
 * dropAnimation is the end of a Card drag (brief §16, 2): the copy flies to its
 * place on `spring.smooth` in 300 ms and settles from the lift to scale 1
 * (`data-settling`, Card.module.css). Under reduced motion the copy fades out
 * where it was dropped while the Card fades in at its place, in 120 ms.
 */
export function dropAnimation(reduced: boolean): DropAnimationOptions {
  if (reduced) {
    return {
      duration: FADE.duration,
      easing: FADE.easing,
      keyframes: () => [{ opacity: 1 }, { opacity: 0 }],
      sideEffects: ({ active }) => {
        active.node.animate?.([{ opacity: 0 }, { opacity: 1 }], {
          duration: FADE.duration,
          easing: FADE.easing,
        });
      },
    };
  }

  // dnd-kit's default: the source stays hidden until the copy has landed.
  const hideSource = defaultDropAnimationSideEffects({ styles: { active: { opacity: '0' } } });

  return {
    duration: DROP_SETTLE_MS,
    easing: SMOOTH.easing,
    sideEffects: (parameters) => {
      parameters.dragOverlay.node.setAttribute(SETTLING_ATTRIBUTE, '');

      return hideSource(parameters);
    },
  };
}

/**
 * unscaledRect is the measure of a dragged node for @dnd-kit: its layout box
 * around the same center. The press of a Card scales it to .98 (brief §16, 4)
 * and dnd-kit only undoes `transform`, so its own measure would size the drag
 * copy from the pressed Card.
 */
export function unscaledRect(element: HTMLElement): ClientRect {
  const rect = element.getBoundingClientRect();
  const width = element.offsetWidth;
  const height = element.offsetHeight;
  const left = rect.left + (rect.width - width) / 2;
  const top = rect.top + (rect.height - height) / 2;

  return { left, top, width, height, right: left + width, bottom: top + height };
}

/**
 * useReducedMotion answers whether the OS asks for reduced motion, already on
 * the first render, so the first overlay never runs the full path by mistake.
 */
export function useReducedMotion(): boolean {
  return useMantineReducedMotion(false, { getInitialValueInEffect: false });
}

/** The `opened` state of a Modal that is mounted to be shown. */
export interface ModalPresence {
  opened: boolean;
  /** Runs the close path; the Modal calls `onClose` when it ends. */
  close: () => void;
  /** For the Modal's `onExitTransitionEnd`. */
  onExitTransitionEnd: (() => void) | undefined;
}

/**
 * useModalPresence makes a Modal that its parent mounts to show it (the Task
 * modal, the lightbox) run the open and close paths of brief §16: it mounts
 * closed and opens a frame later (Mantine's portal mounts after the first
 * render, and a transition that mounts open does not run), and a close runs
 * the close path before `onClose` unmounts it. Mantine's test env draws no
 * transitions, so there the Modal is open at once and closes at once.
 */
export function useModalPresence(onClose: () => void): ModalPresence {
  const animated = useMantineEnv() !== 'test';
  const [opened, setOpened] = useState(!animated);

  useEffect(() => {
    const frame = requestAnimationFrame(() => setOpened(true));

    return () => cancelAnimationFrame(frame);
  }, []);

  return animated
    ? { opened, close: () => setOpened(false), onExitTransitionEnd: onClose }
    : { opened, close: onClose, onExitTransitionEnd: undefined };
}
