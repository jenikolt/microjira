import {
  KeyboardSensor,
  PointerSensor,
  type SensorDescriptor,
  type SensorOptions,
  useSensor,
  useSensors,
} from '@dnd-kit/core';
import { sortableKeyboardCoordinates } from '@dnd-kit/sortable';

/**
 * The one keyboard map of A-14.8 and brief §2: Space picks up and drops, Esc
 * cancels, Enter stays free for buttons, links and inputs. dnd-kit's default
 * codes start a drag on Enter and call `preventDefault`, so a sidebar link
 * would never open.
 */
export const KEYBOARD_CODES = {
  start: ['Space'],
  cancel: ['Escape'],
  end: ['Space', 'Tab'],
};

/**
 * useDndSensors is the one sensor set of the app (A-14.8): a pointer drag needs
 * a 5 px move first, and the keyboard drag uses `sortableKeyboardCoordinates`
 * with the map above. 012 (Columns) and 014 (Cards) reuse it.
 */
export function useDndSensors(): SensorDescriptor<SensorOptions>[] {
  return useSensors(
    useSensor(PointerSensor, { activationConstraint: { distance: 5 } }),
    useSensor(KeyboardSensor, {
      coordinateGetter: sortableKeyboardCoordinates,
      keyboardCodes: KEYBOARD_CODES,
    }),
  );
}
