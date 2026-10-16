import { useListProjects } from '../../api/gen/endpoints/projects/projects';
import { NoProjectsState } from './NoProjectsState';

/**
 * ProjectsHome is the `/` element while the Agenda is not built (P-2, P-19):
 * an Instance without a Project shows the empty state of P-2. 023 replaces this
 * element with the Agenda page and keeps the state for an empty Instance.
 */
export function ProjectsHome() {
  const projects = useListProjects();

  if (projects.data?.length !== 0) {
    return null;
  }

  return <NoProjectsState />;
}
