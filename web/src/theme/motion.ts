import type { TransitionProps } from '@mantine/core';
import { useReducedMotion as useMantineReducedMotion } from '@mantine/hooks';
import { spring } from 'motion';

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

type Transition = Omit<TransitionProps, 'mounted' | 'children'>;

/** Reduced motion (brief §16): every transform becomes a 120 ms crossfade. */
const CROSSFADE: Transition = {
  transition: 'fade',
  duration: FADE.duration,
  exitDuration: FADE.duration,
  timingFunction: FADE.easing,
};

/**
 * springIn is the transition of a surface that opens on `spring.smooth` from
 * `from` and closes back to it on the same curve in 180 ms (brief §16, 1).
 * Mantine spreads the state styles after its own timing, so each state carries
 * its own duration and easing.
 */
function springIn(from: string, withOpacity: boolean): Transition {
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
    duration: SMOOTH.duration,
    exitDuration: MODAL_CLOSE_MS,
  };
}

/** The Mantine transitions of the overlays, full or reduced. */
export interface OverlayTransitions {
  modal: Transition;
  drawer: Transition;
  /** The dim of a Modal or the Drawer: its own 120 ms `fade` track, both modes. */
  overlay: Transition;
  /** Menu and Popover (Select, DatePickerInput too); the origin is `.mj-pop` in global.css. */
  pop: Transition;
  /** Every Tooltip of the app sits above its target (Mantine's default), so it pops from below. */
  tooltip: Transition;
}

/** popFrom is the `ease.out` pop of brief §16, 3. */
function popFrom(origin?: string): Transition {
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
  const overlay: Transition = {
    duration: FADE.duration,
    exitDuration: FADE.duration,
    timingFunction: FADE.easing,
  };

  if (reduced) {
    return { modal: CROSSFADE, drawer: CROSSFADE, overlay, pop: CROSSFADE, tooltip: CROSSFADE };
  }

  return {
    modal: springIn('translateY(12px) scale(.96)', true),
    // The Drawer floats 8 px from the edge (brief §6.2) and casts a shadow.
    drawer: springIn('translateX(calc(-100% - 32px))', false),
    overlay,
    pop: popFrom(),
    tooltip: popFrom('bottom center'),
  };
}

/**
 * useReducedMotion answers whether the OS asks for reduced motion, already on
 * the first render, so the first overlay never runs the full path by mistake.
 */
export function useReducedMotion(): boolean {
  return useMantineReducedMotion(false, { getInitialValueInEffect: false });
}
