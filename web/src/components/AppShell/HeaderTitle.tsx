import { Title } from '@mantine/core';
import {
  createContext,
  type ReactNode,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
} from 'react';
import { createPortal } from 'react-dom';
import { useMatches } from 'react-router';
import { type MessageKey, t } from '../../i18n/t';

/** The `handle` of a route that shows a static page title (brief §6.1). */
export interface RouteHandle {
  titleKey?: MessageKey;
}

interface HeaderSlotsValue {
  titleTarget: HTMLElement | null;
  actionsTarget: HTMLElement | null;
  setTitleTarget: (node: HTMLElement | null) => void;
  setActionsTarget: (node: HTMLElement | null) => void;
  registerTitle: () => () => void;
  titleCount: number;
}

const HeaderSlotsContext = createContext<HeaderSlotsValue | null>(null);

export function HeaderSlotsProvider({ children }: { children: ReactNode }) {
  const [titleTarget, setTitleTarget] = useState<HTMLElement | null>(null);
  const [actionsTarget, setActionsTarget] = useState<HTMLElement | null>(null);
  const [titleCount, setTitleCount] = useState(0);

  const registerTitle = useCallback(() => {
    setTitleCount((count) => count + 1);
    return () => setTitleCount((count) => count - 1);
  }, []);

  const value = useMemo(
    () => ({
      titleTarget,
      actionsTarget,
      setTitleTarget,
      setActionsTarget,
      registerTitle,
      titleCount,
    }),
    [titleTarget, actionsTarget, registerTitle, titleCount],
  );

  return <HeaderSlotsContext.Provider value={value}>{children}</HeaderSlotsContext.Provider>;
}

function useHeaderSlots(): HeaderSlotsValue {
  const value = useContext(HeaderSlotsContext);
  if (value === null) {
    throw new Error('header slots are missing: render the page inside AppLayout');
  }
  return value;
}

/** The one page-title style of brief §4: 20/28 on desktop, 16/24 on mobile. */
export function PageTitle({ children }: { children: ReactNode }) {
  return (
    <Title order={1} fz={{ base: 16, sm: 20 }} lh={{ base: '24px', sm: '28px' }} lineClamp={1}>
      {children}
    </Title>
  );
}

/** A page with a data title (Board, Archive) renders its own node into the header. */
export function HeaderTitle({ children }: { children: ReactNode }) {
  const { titleTarget, registerTitle } = useHeaderSlots();

  useEffect(() => registerTitle(), [registerTitle]);

  if (titleTarget === null) {
    return null;
  }
  return createPortal(children, titleTarget);
}

/** Extra header controls of one page, for example the Project ⋯ menu. */
export function HeaderActions({ children }: { children: ReactNode }) {
  const { actionsTarget } = useHeaderSlots();

  if (actionsTarget === null) {
    return null;
  }
  return createPortal(children, actionsTarget);
}

/** The title slot: the page's own title, or the static title of the deepest route. */
export function HeaderTitleSlot() {
  const { setTitleTarget, titleCount } = useHeaderSlots();
  const matches = useMatches();
  const titleKey = matches.reduce<MessageKey | undefined>((found, match) => {
    const handle = match.handle as RouteHandle | undefined;
    return handle?.titleKey ?? found;
  }, undefined);

  return (
    <div ref={setTitleTarget} style={{ flex: 1, minWidth: 0 }}>
      {titleCount === 0 && titleKey !== undefined ? <PageTitle>{t(titleKey)}</PageTitle> : null}
    </div>
  );
}

/** The actions slot: rendered by `AppHeader`, filled by `HeaderActions`. */
export function HeaderActionsSlot() {
  const { setActionsTarget } = useHeaderSlots();

  return <div ref={setActionsTarget} />;
}
