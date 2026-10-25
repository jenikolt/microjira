import { customFetch } from '@product/api/fetcher';
import type { Card, Task, TaskPatch } from '@product/api/gen/model';
import { useQuery } from '@tanstack/react-query';

/*
 * The planned Tags API of phase B (ADR 0008, task 046): the types of the
 * `docs/spec/api-planned.md` blocks B/4 to B/7 and the `listTags` query of
 * block B/2, in the shape orval generates them. The web task of phase B gets
 * them from `api/openapi.yaml` (`web/src/api/gen`) and drops this file. Web
 * code reads a planned field as optional until the contract close.
 */

/** Block B/4: the Owner's rating of how much a Task matters (P-23). */
export type Importance = 'low' | 'normal' | 'high';

/** Block B/4 `Tag`; (phase C1, block C1/14) `dayRuleCount`. */
export interface Tag {
  id: number;
  name: string;
  /** `null` = none. */
  defaultImportance: Importance | null;
  /** In name order. */
  incompatibleTagIds: number[];
  /** Tasks that have the Tag, Archived Tasks included. */
  taskCount: number;
  /** Phase C1: the Day rules that give the Tag. */
  dayRuleCount?: number;
  createdAt: number;
  updatedAt: number;
}

/** Block B/6: the planned fields of `Card`. */
export type PlannedCard = Card & {
  /** In name order. */
  tagIds?: number[];
  effectiveImportance?: Importance;
};

/** Block B/5: the planned fields of `Task`. */
export type PlannedTask = Task & {
  /** At most 10, in name order. */
  tagIds?: number[];
  /** `null` = inherited from the Tags («По тегам»). */
  importance?: Importance | null;
  effectiveImportance?: Importance;
};

/** Block B/7: the planned fields of `TaskPatch`. */
export type PlannedTaskPatch = TaskPatch & {
  tagIds?: number[];
  importance?: Importance | null;
};

/** Block B/4 `TagCreate`. */
export interface TagCreate {
  name: string;
  defaultImportance?: Importance | null;
  incompatibleTagIds?: number[];
}

/** Block B/4 `TagPatch`: an absent field stays unchanged; `null` clears `defaultImportance`. */
export interface TagPatch {
  name?: string;
  defaultImportance?: Importance | null;
  incompatibleTagIds?: number[];
}

export const getListTagsUrl = () => '/api/v1/tags';

/** Block B/2 `listTags`: every Tag in name order. */
export const listTags = (options?: RequestInit): Promise<Tag[]> =>
  customFetch<Tag[]>(getListTagsUrl(), { ...options, method: 'GET' });

export const getListTagsQueryKey = () => ['/api/v1/tags'] as const;

/** Block B/2 `createTag`. */
export const createTag = (body: TagCreate): Promise<Tag> =>
  customFetch<Tag>(getListTagsUrl(), {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  });

/** Block B/2 `updateTag`. */
export const updateTag = (tagId: number, body: TagPatch): Promise<Tag> =>
  customFetch<Tag>(`/api/v1/tags/${tagId}`, {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  });

/** Block B/2 `deleteTag`. */
export const deleteTag = (tagId: number): Promise<void> =>
  customFetch<void>(`/api/v1/tags/${tagId}`, { method: 'DELETE' });

/**
 * useListTags is the `listTags` query. `enabled` is the mockup guard of rule 5
 * (brief §14): a frame without the planned data asks for no Tags.
 */
export function useListTags(options: { enabled?: boolean } = {}) {
  return useQuery({
    queryKey: getListTagsQueryKey(),
    queryFn: ({ signal }) => listTags({ signal }),
    enabled: options.enabled ?? true,
  });
}

/** tagNames maps each Tag id to its name. */
export function tagNames(tags: Tag[] | undefined): Map<number, string> {
  return new Map((tags ?? []).map((tag) => [tag.id, tag.name]));
}
