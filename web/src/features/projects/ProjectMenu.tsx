import { ActionIcon, Menu, Tooltip } from '@mantine/core';
import { Archive, Ellipsis, Pencil, Trash } from 'lucide-react';
import { useState } from 'react';
import { useNavigate } from 'react-router';
import type { Project } from '../../api/gen/model';
import { t } from '../../i18n/t';
import { DeleteProjectModal } from './DeleteProjectModal';
import { ProjectModal } from './ProjectModal';

interface ProjectMenuProps {
  project: Project;
}

/**
 * ProjectMenu is the one ⋯ of a Project (P-2, brief 9.5), next to the Board
 * title: edit the Project, open its Archive, delete it. Every ⋯ of the app
 * carries the same aria-label and tooltip (D2).
 */
export function ProjectMenu({ project }: ProjectMenuProps) {
  const navigate = useNavigate();
  const [editing, setEditing] = useState(false);
  const [deleting, setDeleting] = useState(false);

  return (
    <>
      <Menu width={220} position="bottom-start">
        <Menu.Target>
          <Tooltip label={t('common.actions')}>
            <ActionIcon variant="subtle" size={28} aria-label={t('common.actions')}>
              <Ellipsis size={16} />
            </ActionIcon>
          </Tooltip>
        </Menu.Target>
        <Menu.Dropdown>
          <Menu.Item leftSection={<Pencil size={16} />} onClick={() => setEditing(true)}>
            {t('projects.edit')}
          </Menu.Item>
          <Menu.Item
            leftSection={<Archive size={16} />}
            onClick={() => void navigate(`/projects/${project.id}/archive`)}
          >
            {t('projects.archive')}
          </Menu.Item>
          <Menu.Divider />
          <Menu.Item
            color="red"
            leftSection={<Trash size={16} />}
            onClick={() => setDeleting(true)}
          >
            {t('projects.delete')}
          </Menu.Item>
        </Menu.Dropdown>
      </Menu>
      <ProjectModal opened={editing} onClose={() => setEditing(false)} project={project} />
      <DeleteProjectModal opened={deleting} onClose={() => setDeleting(false)} project={project} />
    </>
  );
}
