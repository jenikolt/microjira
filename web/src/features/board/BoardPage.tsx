import { Group } from '@mantine/core';
import { useParams } from 'react-router';
import { ApiError } from '../../api/fetcher';
import { useGetProject } from '../../api/gen/endpoints/projects/projects';
import { HeaderTitle, PageTitle } from '../../components/AppShell/HeaderTitle';
import { NotFoundPage } from '../../components/NotFoundPage';
import { ProjectMenu } from '../projects/ProjectMenu';

/**
 * BoardPage is the `/projects/:projectId` page of P-19. It owns the header of
 * the Board, the Project name and its ⋯ menu (P-2, brief 6.1); 012 adds the
 * Columns, the Cards, the search field and the load states of the canvas.
 */
export function BoardPage() {
  const { projectId } = useParams();
  const project = useGetProject(Number(projectId));

  if (project.error instanceof ApiError && project.error.status === 404) {
    return <NotFoundPage />;
  }

  if (project.data === undefined) {
    return null;
  }

  return (
    <HeaderTitle>
      <Group gap={4} wrap="nowrap">
        <PageTitle>{project.data.name}</PageTitle>
        <ProjectMenu project={project.data} />
      </Group>
    </HeaderTitle>
  );
}
