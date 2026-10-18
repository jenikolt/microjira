import {
  getTaskListExtension,
  getUploadImageExtension,
  Link,
  type UploadImageOptions,
} from '@mantine/tiptap';
import { type Editor, type JSONContent, mergeAttributes } from '@tiptap/core';
import { Image } from '@tiptap/extension-image';
import { TaskItem, TaskList } from '@tiptap/extension-list';
import { TableKit } from '@tiptap/extension-table';
import { Placeholder } from '@tiptap/extensions';
import { Markdown, MarkdownManager } from '@tiptap/markdown';
import { Plugin } from '@tiptap/pm/state';
import StarterKit from '@tiptap/starter-kit';
import { isAllowedLinkHref, normalizeMarkdown } from '../../lib/markdown';

/** The parts of a marked token `parseHTMLToken` reads. */
interface HtmlToken {
  text?: string;
  raw?: string;
  block?: boolean;
}

/**
 * The two private members of `MarkdownManager` that the literal-HTML rule needs.
 * They are private in the package's `.d.ts` on purpose; `installLiteralHtml`
 * fails loudly when an upgrade drops or renames either of them.
 */
interface MarkdownManagerInternals {
  parseHTMLToken(token: HtmlToken): unknown;
  htmlAsLiteralText(html: string, isBlock: boolean): unknown;
}

/**
 * installLiteralHtml makes raw HTML inside Markdown show as text (P-10).
 *
 * `@tiptap/markdown` 3.31.4 turns every recognized HTML token into rich nodes
 * through `parseHTMLToken`: inline HTML never reaches an extension handler, so
 * this prototype patch is the only hook that covers inline and block HTML alike.
 * The patched function keeps the markup verbatim, so it is shown as text and
 * saved entity-escaped (`<b>` → `&lt;b&gt;`). It runs once at module load.
 */
export function installLiteralHtml(): void {
  const prototype = MarkdownManager.prototype as unknown as MarkdownManagerInternals;

  if (typeof prototype.parseHTMLToken !== 'function') {
    throw new Error('@tiptap/markdown changed: MarkdownManager.parseHTMLToken is gone');
  }
  if (typeof prototype.htmlAsLiteralText !== 'function') {
    throw new Error('@tiptap/markdown changed: MarkdownManager.htmlAsLiteralText is gone');
  }

  prototype.parseHTMLToken = function parseLiteralHtml(this: MarkdownManagerInternals, token) {
    const html = token.text || token.raw || '';
    if (html.trim() === '') {
      return null;
    }

    return this.htmlAsLiteralText(html, Boolean(token.block));
  };
}

installLiteralHtml();

/**
 * SafeLink is Mantine's `Link` with the P-10 rules: only `http`, `https`,
 * `mailto` and `tel` links, an empty `href` for anything else, and every link
 * opening in a new tab with `rel="noopener noreferrer"` — on a plain click in the
 * editable too, because the popover has no new-tab toggle (brief 8.1).
 *
 * The click rule is a `click` DOM handler instead of ProseMirror's `handleClick`:
 * the result is the same in a browser, and a DOM click reaches it in a test with
 * no layout (jsdom has no coordinates).
 */
export const SafeLink = Link.extend({
  renderHTML({ HTMLAttributes }) {
    const href = typeof HTMLAttributes.href === 'string' ? HTMLAttributes.href : '';

    return [
      'a',
      mergeAttributes(HTMLAttributes, {
        href: isAllowedLinkHref(href) ? href : '',
        target: '_blank',
        rel: 'noopener noreferrer',
      }),
      0,
    ];
  },

  addProseMirrorPlugins() {
    return [
      new Plugin({
        props: {
          // A DOM `click` runs before ProseMirror's own mouse handling, so the rule
          // holds for a plain click and for the tests of a layout-less DOM (jsdom
          // has no coordinates for `handleClick`).
          handleDOMEvents: {
            click(view, event) {
              if (!view.editable || event.button !== 0) {
                return false;
              }

              const anchor = (event.target as Element | null)?.closest('a');
              if (!(anchor instanceof HTMLElement) || !view.dom.contains(anchor)) {
                return false;
              }

              const href = anchor.getAttribute('href') ?? '';
              if (!isAllowedLinkHref(href)) {
                return false;
              }

              window.open(href, '_blank', 'noopener,noreferrer');

              return true;
            },
          },
        },
      }),
    ];
  },
}).configure({
  openOnClick: false,
  autolink: true,
  linkOnPaste: true,
  isAllowedUri: (url) => isAllowedLinkHref(url),
});

/** The options `createEditorExtensions` needs from the caller (the dictionary). */
export interface EditorExtensionOptions {
  placeholder: string;
  /**
   * The P-11 upload handlers of A-14.7. Without them the image extension has no
   * upload path and the editor inserts no image at all.
   */
  upload?: UploadImageOptions;
}

/**
 * createEditorExtensions is the one extension list of the Description editor
 * (A-14.7, P-10). The order matters: `StarterKit` first, then everything the
 * Markdown may contain — a node type without an extension is content loss. The
 * list has no underline (`++u++` would appear in the Markdown), keeps heading
 * levels 1–6 so `####` survives, and registers the Mantine task list so checklist
 * items get Mantine checkboxes.
 *
 * With `upload`, the image extension is the upload variant of Mantine: it keeps
 * the blob preview, the dimmed spinner and the 3 s removal of a failed image.
 */
export function createEditorExtensions({ placeholder, upload }: EditorExtensionOptions) {
  const image = Image.configure({ inline: false, allowBase64: false });

  return [
    StarterKit.configure({ link: false, underline: false }),
    SafeLink,
    getTaskListExtension(TaskList),
    TaskItem.configure({ nested: true }),
    TableKit.configure({ table: { resizable: false } }),
    upload === undefined ? image : getUploadImageExtension(image, upload),
    Placeholder.configure({ placeholder }),
    Markdown.configure({ markedOptions: { gfm: true } }),
  ];
}

/**
 * stripTransientImages removes every image node whose upload has not finished
 * (P-10, A-14.7): an `uploading` or `uploadError` node, and any `blob:` preview.
 * A save must never store a `blob:` URL, and the failed preview disappears after
 * Mantine's 3 s.
 */
export function stripTransientImages(doc: JSONContent): JSONContent {
  if (doc.content === undefined) {
    return doc;
  }

  const content: JSONContent[] = [];

  for (const node of doc.content) {
    if (node.type === 'image' && isTransientImage(node)) {
      continue;
    }

    content.push(stripTransientImages(node));
  }

  return { ...doc, content };
}

/** isTransientImage reports the three marks of an image that is not saved yet. */
function isTransientImage(node: JSONContent): boolean {
  const attrs = node.attrs ?? {};

  if (attrs.uploading === true || attrs.uploadError === true) {
    return true;
  }

  return typeof attrs.src === 'string' && attrs.src.startsWith('blob:');
}

/**
 * serializeDescription is the Markdown a save writes (P-10, ADR 0003): what the
 * editor holds without the unfinished uploads, in the one normalized form of
 * `lib/markdown.ts`.
 */
export function serializeDescription(editor: Editor): string {
  const markdown = editor.markdown;

  if (markdown === undefined) {
    return normalizeMarkdown(editor.getMarkdown());
  }

  return normalizeMarkdown(markdown.serialize(stripTransientImages(editor.getJSON())));
}
