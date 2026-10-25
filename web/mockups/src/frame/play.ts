import type { PlayStep, PlayTarget } from '../frames/types.ts';

/** How long a step waits for its element to appear. */
const findTimeoutMs = 5000;

/**
 * runPlaySteps reaches the state of a frame in the page itself, with Testing
 * Library and user-event, for the gallery and the frame viewer. A hover here is
 * a pointer event without the CSS `:hover`; `mockups:shots` runs the same steps
 * with Playwright, which holds a real hover during the capture.
 */
export async function runPlaySteps(steps: PlayStep[]): Promise<void> {
  const [{ screen }, { userEvent }] = await Promise.all([
    import('@testing-library/dom'),
    import('@testing-library/user-event'),
  ]);
  const user = userEvent.setup();

  async function find(target: PlayTarget): Promise<HTMLElement> {
    const options = { timeout: findTimeoutMs };

    if ('role' in target) {
      return screen.findByRole(target.role, { name: target.name }, options);
    }
    if ('text' in target) {
      return screen.findByText(target.text, {}, options);
    }
    if ('label' in target) {
      return screen.findByLabelText(target.label, {}, options);
    }

    const element = document.querySelector<HTMLElement>(target.css);
    if (element === null) {
      throw new Error(`play step: nothing matches ${target.css}`);
    }
    return element;
  }

  for (const step of steps) {
    const element = await find(step.target);

    switch (step.action) {
      case 'click':
        await user.click(element);
        break;
      case 'hover':
        await user.hover(element);
        break;
      case 'type':
        await user.type(element, step.text);
        break;
      case 'press':
        element.focus();
        await user.keyboard(`{${step.key}}`);
        break;
    }
  }
}
