import {
  Button,
  CheckIcon,
  ColorSwatch,
  Group,
  Input,
  Modal,
  Stack,
  Textarea,
  TextInput,
  Tooltip,
} from '@mantine/core';
import { useForm } from '@mantine/form';
import { notifications } from '@mantine/notifications';
import { useQueryClient } from '@tanstack/react-query';
import { useNavigate } from 'react-router';
import { errorMessage, fieldErrorMessage } from '../../api/errors';
import { ApiError } from '../../api/fetcher';
import { getGetBoardQueryKey } from '../../api/gen/endpoints/board/board';
import {
  getGetProjectQueryKey,
  getListProjectsQueryKey,
  useCreateProject,
  useUpdateProject,
} from '../../api/gen/endpoints/projects/projects';
import type { Project, ProjectColor, ProjectPatch } from '../../api/gen/model';
import { t } from '../../i18n/t';
import { projectColorVar } from '../../theme/projectColor';

/** The eight colors of P-2, in the order of the swatches (brief 9.6). */
const projectColors: ProjectColor[] = [
  'blue',
  'cyan',
  'teal',
  'green',
  'yellow',
  'orange',
  'red',
  'grape',
];

/** The P-2 limits, counted in Unicode code points after trimming. */
const nameMaxLength = 60;
const descriptionMaxLength = 2000;

interface ProjectModalProps {
  opened: boolean;
  onClose: () => void;
  /** The Project to edit; without it the modal creates a new one (P-2). */
  project?: Project;
}

/**
 * ProjectModal is the one create and edit dialog of P-2 (brief 9.6): name,
 * description and the eight color swatches. The body is created every time the
 * modal opens, so an edit never shows the values of the Project before it.
 */
export function ProjectModal({ opened, onClose, project }: ProjectModalProps) {
  return (
    <Modal
      opened={opened}
      onClose={onClose}
      size="md"
      title={project === undefined ? t('projects.newTitle') : t('projects.edit')}
    >
      <ProjectForm key={project?.id ?? 'new'} project={project} onClose={onClose} />
    </Modal>
  );
}

interface ProjectFormValues {
  name: string;
  description: string;
  color: ProjectColor;
}

interface ProjectFormProps {
  project?: Project;
  onClose: () => void;
}

/** The body of ProjectModal: one form for the create and for the edit. */
function ProjectForm({ project, onClose }: ProjectFormProps) {
  const navigate = useNavigate();
  const queryClient = useQueryClient();

  const form = useForm<ProjectFormValues>({
    initialValues: {
      name: project?.name ?? '',
      description: project?.description ?? '',
      color: project?.color ?? 'blue',
    },
    validate: {
      name: (value) =>
        codePoints(value.trim()) > nameMaxLength ? fieldErrorMessage('too_long') : null,
      description: (value) =>
        codePoints(value.trim()) > descriptionMaxLength ? fieldErrorMessage('too_long') : null,
    },
  });

  const create = useCreateProject();
  const update = useUpdateProject();

  const pending = create.isPending || update.isPending;

  /**
   * showFailure maps a refused request to the field or the notification of A-7
   * (brief 9.6): a taken name and a rejected field stay in the form, everything
   * else is one red notification.
   */
  function showFailure(failure: unknown) {
    if (failure instanceof ApiError && failure.code === 'name_taken') {
      form.setFieldError('name', t('projects.nameTaken'));

      return;
    }

    if (failure instanceof ApiError && failure.code === 'validation_failed') {
      const errors: Record<string, string> = {};

      for (const [field, code] of Object.entries(failure.fieldErrors)) {
        if (code !== undefined && (field === 'name' || field === 'description')) {
          errors[field] = fieldErrorMessage(code);
        }
      }

      form.setErrors(errors);

      return;
    }

    notifications.show({ color: 'red', message: errorMessage(failure) });
  }

  async function submit(values: ProjectFormValues) {
    const name = values.name.trim();
    const description = values.description.trim();

    form.clearErrors();

    if (project === undefined) {
      try {
        const created = await create.mutateAsync({
          data: { name, description, color: values.color },
        });

        await queryClient.invalidateQueries({ queryKey: getListProjectsQueryKey() });
        onClose();
        void navigate(`/projects/${created.id}`);
      } catch (failure) {
        showFailure(failure);
      }

      return;
    }

    // Edit: only the fields that differ from the stored Project (P-2, A-7).
    const patch: ProjectPatch = {};

    if (name !== project.name) {
      patch.name = name;
    }

    if (description !== project.description) {
      patch.description = description;
    }

    if (values.color !== project.color) {
      patch.color = values.color;
    }

    try {
      await update.mutateAsync({ projectId: project.id, data: patch });

      await queryClient.invalidateQueries({ queryKey: getListProjectsQueryKey() });
      await queryClient.invalidateQueries({ queryKey: getGetProjectQueryKey(project.id) });
      await queryClient.invalidateQueries({ queryKey: getGetBoardQueryKey(project.id) });
      onClose();
    } catch (failure) {
      showFailure(failure);
    }
  }

  return (
    <form onSubmit={form.onSubmit((values) => void submit(values))}>
      <Stack gap={12}>
        <TextInput label={t('projects.name')} data-autofocus {...form.getInputProps('name')} />
        <Textarea
          label={t('projects.description')}
          autosize
          minRows={3}
          maxRows={6}
          {...form.getInputProps('description')}
        />
        <Input.Wrapper label={t('projects.color')}>
          <Group gap={8} mt={4}>
            {projectColors.map((color) => (
              <Tooltip key={color} label={t(`projects.colors.${color}`)}>
                <ColorSwatch
                  component="button"
                  type="button"
                  size={24}
                  withShadow={false}
                  color={projectColorVar(color)}
                  aria-label={t(`projects.colors.${color}`)}
                  aria-pressed={form.values.color === color}
                  onClick={() => form.setFieldValue('color', color)}
                >
                  {form.values.color === color ? <CheckIcon size={12} color="white" /> : null}
                </ColorSwatch>
              </Tooltip>
            ))}
          </Group>
        </Input.Wrapper>
        <Group justify="flex-end" gap={8} mt={4}>
          <Button variant="default" onClick={onClose}>
            {t('common.cancel')}
          </Button>
          <Button type="submit" loading={pending} disabled={form.values.name.trim() === ''}>
            {project === undefined ? t('projects.create') : t('common.save')}
          </Button>
        </Group>
      </Stack>
    </form>
  );
}

/** codePoints counts Unicode code points, the way P-2 counts characters. */
function codePoints(value: string): number {
  return [...value].length;
}
