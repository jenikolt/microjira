import { useDisclosure } from '@mantine/hooks';
import { createContext, type ReactNode, useContext, useMemo } from 'react';
import { ProjectModal } from './ProjectModal';

/** The one create-Project dialog of P-2 (brief 9.6) and the way to open it. */
interface ProjectCreateDialogValue {
  opened: boolean;
  openProjectCreate: () => void;
  closeProjectCreate: () => void;
}

const ProjectCreateDialogContext = createContext<ProjectCreateDialogValue | null>(null);

/**
 * ProjectCreateDialogProvider owns the state of the create `ProjectModal`
 * (brief 9.6). It sits above the AppShell and the mobile Drawer, so the Drawer
 * unmount of brief 6.2 cannot take the dialog with it (035). The hook is not
 * called `useCreateProject`: that name is the generated API hook.
 */
export function ProjectCreateDialogProvider({ children }: { children: ReactNode }) {
  const [opened, { open: openProjectCreate, close: closeProjectCreate }] = useDisclosure(false);

  const value = useMemo(
    () => ({ opened, openProjectCreate, closeProjectCreate }),
    [opened, openProjectCreate, closeProjectCreate],
  );

  return (
    <ProjectCreateDialogContext.Provider value={value}>
      {children}
    </ProjectCreateDialogContext.Provider>
  );
}

/** useProjectCreateDialog opens the one create dialog from every create entry. */
export function useProjectCreateDialog(): ProjectCreateDialogValue {
  const value = useContext(ProjectCreateDialogContext);

  if (value === null) {
    throw new Error(
      'project create dialog is missing: render the entry in ProjectCreateDialogProvider',
    );
  }

  return value;
}

/**
 * ProjectCreateDialogHost renders the single create `ProjectModal` outside the
 * Drawer subtree (035): a dialog mounted inside `Sidebar` or the Drawer is
 * unmounted with the closed Drawer and flashes away on a phone.
 */
export function ProjectCreateDialogHost() {
  const { opened, closeProjectCreate } = useProjectCreateDialog();

  return <ProjectModal opened={opened} onClose={closeProjectCreate} />;
}
