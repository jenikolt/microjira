import type { Column, Project } from '../../api/gen/model';

/**
 * otherProjects is the list of the `task.project` field of the move dialog
 * (P-14, brief 9.9): every Project except the one the Task is in, in the sidebar
 * order the API answers (`position` ascending). The current Project is never a
 * choice, because the Task already is there.
 */
export function otherProjects(projects: Project[], currentProjectId: number): Project[] {
  return projects
    .filter((project) => project.id !== currentProjectId)
    .sort((first, second) => first.position - second.position);
}

/**
 * defaultTargetColumnId is the P-14 default of the `task.column` field: the first
 * Column of the target Project, or, for a Completed Task, the first Final column
 * of the kind completion (P-6), else the first Final column, when the target
 * Project has one. A Final column without `finalKind` counts as completion: a
 * server before phase E has one kind only. Columns are read in Board order
 * (`position`). A Project without a Column answers null, so the field stays
 * empty.
 */
export function defaultTargetColumnId(columns: Column[], completed: boolean): number | null {
  if (columns.length === 0) {
    return null;
  }

  if (completed) {
    const completion = columns.find(
      (column) => column.isFinal && (column.finalKind ?? 'completion') === 'completion',
    );

    if (completion !== undefined) {
      return completion.id;
    }

    const final = columns.find((column) => column.isFinal);

    if (final !== undefined) {
      return final.id;
    }
  }

  return columns[0].id;
}
