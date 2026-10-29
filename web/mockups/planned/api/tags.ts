/*
 * The Tags API for the planned modules of later phases (ADR 0008): phase B is
 * built (task 071), so this file only re-exports the generated types and calls
 * of `web/src/api/gen`, under the names the planned modules import. Web code
 * reads a planned field as optional until the contract close.
 */

export {
  createTag,
  deleteTag,
  getListTagsQueryKey,
  listTags,
  updateTag,
  useListTags,
} from '@product/api/gen/endpoints/tags/tags';
export type { Importance, Tag, TagCreate, TagPatch } from '@product/api/gen/model';
