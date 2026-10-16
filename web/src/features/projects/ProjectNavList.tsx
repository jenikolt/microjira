import { closestCenter, DndContext, type DragEndEvent } from '@dnd-kit/core';
import { SortableContext, useSortable, verticalListSortingStrategy } from '@dnd-kit/sortable';
import { CSS } from '@dnd-kit/utilities';
import { Badge, ColorSwatch, NavLink, Text } from '@mantine/core';
import { useMediaQuery } from '@mantine/hooks';
import { notifications } from '@mantine/notifications';
import { Plus } from 'lucide-react';
import { useEffect, useState } from 'react';
import { NavLink as RouterNavLink } from 'react-router';
import { errorMessage } from '../../api/errors';
import { useListProjects } from '../../api/gen/endpoints/projects/projects';
import type { Project } from '../../api/gen/model';
import { t } from '../../i18n/t';
import { useDndSensors } from '../../lib/dnd';
import { ProjectModal } from './ProjectModal';
import { computeMove, useMoveProjectOptimistic } from './reorder';

/** Desktop only: below 48em the sidebar lives in the drawer and drag is off (A-14.8). */
const DESKTOP_QUERY = '(min-width: 48em)';

interface ProjectNavListProps {
  /** Called after a click, so the mobile Drawer closes (002/003). */
  onNavigate?: () => void;
}

/**
 * ProjectNavList is the Projects section of brief 6.1 (P-2): one item per
 * Project in manual order with its color dot, its name and the red Overdue
 * badge, then the create item. On desktop the items are draggable; Space picks
 * one up, Esc cancels and Enter follows the link.
 */
export function ProjectNavList({ onNavigate }: ProjectNavListProps) {
  const projects = useListProjects();
  const isDesktop = useMediaQuery(DESKTOP_QUERY);
  const sensors = useDndSensors();
  const { move } = useMoveProjectOptimistic();
  const [creating, setCreating] = useState(false);

  const failure = projects.error;

  useEffect(() => {
    if (failure !== null) {
      notifications.show({ color: 'red', message: errorMessage(failure) });
    }
  }, [failure]);

  const list = projects.data ?? [];

  function handleDragEnd(event: DragEndEvent) {
    if (event.over === null) {
      return;
    }

    const result = computeMove(
      list.map((project) => project.id),
      Number(event.active.id),
      Number(event.over.id),
    );

    if (result === null) {
      return;
    }

    move(Number(event.active.id), {
      placement: result.placement,
      afterProjectId: result.afterId,
    });
  }

  return (
    <>
      <Text fz={11} lh="16px" fw={500} c="dimmed" h={24} mt={14} px={8}>
        {t('nav.projects')}
      </Text>
      <DndContext sensors={sensors} collisionDetection={closestCenter} onDragEnd={handleDragEnd}>
        <SortableContext
          items={list.map((project) => project.id)}
          strategy={verticalListSortingStrategy}
        >
          {list.map((project) => (
            <ProjectNavItem
              key={project.id}
              project={project}
              draggable={isDesktop}
              onNavigate={onNavigate}
            />
          ))}
        </SortableContext>
      </DndContext>
      <NavLink
        component="button"
        type="button"
        c="dimmed"
        label={t('nav.newProject')}
        leftSection={<Plus size={16} />}
        onClick={() => {
          onNavigate?.();
          setCreating(true);
        }}
      />
      <ProjectModal opened={creating} onClose={() => setCreating(false)} />
    </>
  );
}

interface ProjectNavItemProps {
  project: Project;
  draggable: boolean;
  onNavigate?: () => void;
}

/** One Project item of the sidebar: a link that is its own drag surface. */
function ProjectNavItem({ project, draggable, onNavigate }: ProjectNavItemProps) {
  const {
    attributes,
    listeners,
    setNodeRef,
    setActivatorNodeRef,
    transform,
    transition,
    isDragging,
  } = useSortable({ id: project.id, disabled: !draggable });

  // The link keeps its own role: dnd-kit would make it a button (A-14.8).
  const { role: _role, ...dragAttributes } = attributes;

  return (
    <NavLink
      ref={(node: HTMLAnchorElement | null) => {
        setNodeRef(node);
        setActivatorNodeRef(node);
      }}
      component={RouterNavLink}
      to={`/projects/${project.id}`}
      onClick={onNavigate}
      label={project.name}
      leftSection={
        <ColorSwatch
          size={8}
          color={`var(--mantine-color-${project.color}-6)`}
          withShadow={false}
        />
      }
      rightSection={
        project.overdueCount > 0 ? (
          <Badge size="sm" variant="filled" color="red" circle={project.overdueCount < 10}>
            {project.overdueCount}
          </Badge>
        ) : null
      }
      style={{
        transform: CSS.Transform.toString(transform),
        transition,
        opacity: isDragging ? 0.5 : undefined,
      }}
      {...dragAttributes}
      {...listeners}
    />
  );
}
