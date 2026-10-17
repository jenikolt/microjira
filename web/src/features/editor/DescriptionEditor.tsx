import { useDebouncedCallback } from '@mantine/hooks';
import { RichTextEditor, type RichTextEditorLabels } from '@mantine/tiptap';
import { type Editor, useEditor } from '@tiptap/react';
import {
  Bold,
  CodeIcon,
  Heading1,
  Heading2,
  Heading3,
  Italic,
  LinkIcon,
  ListChecks,
  ListIcon,
  ListOrdered,
  type LucideIcon,
  Redo2,
  SquareCode,
  Strikethrough,
  TableIcon,
  TextQuote,
  Undo2,
} from 'lucide-react';
import { type CSSProperties, type MutableRefObject, useEffect, useMemo, useRef } from 'react';
import type { Task } from '../../api/gen/model';
import { t } from '../../i18n/t';
import { normalizeMarkdown } from '../../lib/markdown';
import type { TaskAutosave } from '../task/useTaskAutosave';
import { clearDraft, readDraft, writeDraft } from './descriptionDraft';
import { createEditorExtensions, serializeDescription } from './extensions';

/** P-15: the Description saves 1 s after the last keystroke and on close. */
const DELAY = 1000;

export interface DescriptionEditorProps {
  task: Task;
  autosave: TaskAutosave;
  /** Tells `TaskModal` that the editor has focus, so `Esc` leaves the text alone (P-19). */
  onEditingChange: (editing: boolean) => void;
  /** `TaskModal` hands the close handler a way to save the pending text at once (017). */
  flushRef?: MutableRefObject<(() => void) | null>;
}

/** The Russian labels of the toolbar (brief 12.2); other Mantine labels are never rendered. */
function editorLabels(): Partial<RichTextEditorLabels> {
  return {
    boldControlLabel: t('editor.bold'),
    italicControlLabel: t('editor.italic'),
    strikeControlLabel: t('editor.strike'),
    codeControlLabel: t('editor.code'),
    h1ControlLabel: t('editor.h1'),
    h2ControlLabel: t('editor.h2'),
    h3ControlLabel: t('editor.h3'),
    bulletListControlLabel: t('editor.bulletList'),
    orderedListControlLabel: t('editor.orderedList'),
    tasksControlLabel: t('editor.checklist'),
    blockquoteControlLabel: t('editor.quote'),
    codeBlockControlLabel: t('editor.codeBlock'),
    linkControlLabel: t('editor.link'),
    tableInsertControlLabel: t('editor.table'),
    imageUploadControlLabel: t('editor.image'),
    undoControlLabel: t('editor.undo'),
    redoControlLabel: t('editor.redo'),
    linkEditorInputLabel: t('editor.linkAddress'),
    linkEditorInputPlaceholder: t('editor.linkAddress'),
    linkEditorSave: t('common.save'),
    tableInsertLabel: (columns: number, rows: number) =>
      t('editor.tableSize', { c: columns, r: rows }),
  };
}

/** Mantine's controls take a Lucide component through `icon` (brief §5, A-14.10). */
function lucide(Icon: LucideIcon) {
  return function ControlIcon({ style }: { style?: CSSProperties }) {
    return <Icon style={style} size={16} />;
  };
}

const BoldIcon = lucide(Bold);
const ItalicIcon = lucide(Italic);
const StrikeIcon = lucide(Strikethrough);
const InlineCodeIcon = lucide(CodeIcon);
const Heading1Icon = lucide(Heading1);
const Heading2Icon = lucide(Heading2);
const Heading3Icon = lucide(Heading3);
const BulletListIcon = lucide(ListIcon);
const OrderedListIcon = lucide(ListOrdered);
const ChecklistIcon = lucide(ListChecks);
const QuoteIcon = lucide(TextQuote);
const CodeBlockIcon = lucide(SquareCode);
const SafeLinkIcon = lucide(LinkIcon);
const TableInsertIcon = lucide(TableIcon);
const UndoIcon = lucide(Undo2);
const RedoIcon = lucide(Redo2);

/**
 * DescriptionEditor is the WYSIWYG Description of P-10 and ADR 0003: a Mantine
 * `RichTextEditor` over Tiptap 3.31.4, whose Markdown survives load → save
 * (AC-1). It saves through the autosave engine of `TaskModal` (P-15), keeps a
 * sessionStorage draft for the login redirect of P-17, and follows the server
 * whenever the Task changes under the Owner — except while the Owner types.
 *
 * Raw HTML shows as text and links are restricted to `http`, `https`, `mailto`
 * and `tel` (P-10); both live in `./extensions`.
 */
export function DescriptionEditor({
  task,
  autosave,
  onEditingChange,
  flushRef,
}: DescriptionEditorProps) {
  const extensions = useMemo(
    () => createEditorExtensions({ placeholder: t('task.descriptionPlaceholder') }),
    [],
  );

  // The draft is read once per Task: it is the only text that may be older than the Task.
  const draft = useMemo(() => readDraft(task.id), [task.id]);
  const serverText = normalizeMarkdown(task.description);
  const initial =
    draft !== null && draft.markdown !== serverText ? draft.markdown : task.description;

  // The Markdown the server accepted last; a serialized Description equal to it is not sent.
  const lastSavedRef = useRef(serverText);
  // The server Description the editor already shows: raw HTML and escapes never serialize
  // back to the same text, so the server text itself is the only stable marker (P-10).
  const serverTextRef = useRef(serverText);
  const lastReloadRef = useRef(autosave.reloadCount);
  const editorRef = useRef<Editor | null>(null);

  function saveNow(editor: Editor): void {
    const markdown = serializeDescription(editor);
    if (markdown === lastSavedRef.current) {
      return;
    }

    writeDraft(task.id, { markdown, baseVersion: task.version });
    lastSavedRef.current = markdown;
    void autosave.save({ description: markdown });
  }

  // P-15: 1 s after the last keystroke, and at once when the modal closes.
  const debouncedSave = useDebouncedCallback(saveNow, { delay: DELAY, flushOnUnmount: true });

  const editor = useEditor({
    extensions,
    contentType: 'markdown',
    content: initial,
    shouldRerenderOnTransaction: true,
    editorProps: { attributes: { 'data-mantine-stop-propagation': 'true' } },
    onFocus: () => onEditingChange(true),
    onBlur: () => onEditingChange(false),
    onUpdate: ({ editor: current }) => debouncedSave(current),
  }) as Editor | null;

  editorRef.current = editor;

  /** Replaces the content without a history entry and without an autosave (P-15). */
  function replaceContent(markdown: string): void {
    if (editor === null) {
      return;
    }

    editor
      .chain()
      .setMeta('addToHistory', false)
      .setContent(markdown, { contentType: 'markdown', emitUpdate: false })
      .run();
    lastSavedRef.current = normalizeMarkdown(markdown);
    serverTextRef.current = normalizeMarkdown(markdown);
  }

  useEffect(() => {
    if (flushRef === undefined) {
      return;
    }

    flushRef.current = () => debouncedSave.flush();

    return () => {
      flushRef.current = null;
    };
  }, [flushRef, debouncedSave]);

  // The draft of P-17 is saved at once with its own base version, so a Task changed in
  // the meantime gets the conflict banner of P-15 instead of losing the text (AC-9).
  const restored = useRef(false);
  useEffect(() => {
    if (restored.current || draft === null) {
      return;
    }

    restored.current = true;
    if (draft.markdown !== normalizeMarkdown(task.description)) {
      void autosave.save({ description: draft.markdown }, { baseVersion: draft.baseVersion });
    }
  }, [draft, task.description, autosave]);

  // The draft is done once the server holds its text (AC-10).
  useEffect(() => {
    const stored = readDraft(task.id);
    if (stored !== null && stored.markdown === normalizeMarkdown(task.description)) {
      clearDraft(task.id);
    }
  }, [task.id, task.description]);

  // The draft rule of P-15: a server text replaces the editor when the Owner is not
  // typing and nothing of this field is on the wire; `reloadLatest` always wins.
  useEffect(() => {
    const current = editorRef.current;
    if (current === null) {
      return;
    }

    if (autosave.reloadCount !== lastReloadRef.current) {
      lastReloadRef.current = autosave.reloadCount;
      replaceContent(task.description);
      clearDraft(task.id);

      return;
    }

    if (
      current.isFocused ||
      debouncedSave.isPending() ||
      autosave.isFieldPending('description') ||
      autosave.conflict
    ) {
      return;
    }

    if (serverText !== serverTextRef.current && serverText !== serializeDescription(current)) {
      replaceContent(task.description);
    }
  });

  return (
    <RichTextEditor editor={editor} variant="subtle" labels={editorLabels()}>
      <RichTextEditor.Toolbar sticky stickyOffset={0}>
        <RichTextEditor.ControlsGroup>
          <RichTextEditor.Bold icon={BoldIcon} />
          <RichTextEditor.Italic icon={ItalicIcon} />
          <RichTextEditor.Strikethrough icon={StrikeIcon} />
          <RichTextEditor.Code icon={InlineCodeIcon} />
        </RichTextEditor.ControlsGroup>
        <RichTextEditor.ControlsGroup>
          <RichTextEditor.H1 icon={Heading1Icon} />
          <RichTextEditor.H2 icon={Heading2Icon} />
          <RichTextEditor.H3 icon={Heading3Icon} />
        </RichTextEditor.ControlsGroup>
        <RichTextEditor.ControlsGroup>
          <RichTextEditor.BulletList icon={BulletListIcon} />
          <RichTextEditor.OrderedList icon={OrderedListIcon} />
          <RichTextEditor.TaskList icon={ChecklistIcon} />
        </RichTextEditor.ControlsGroup>
        <RichTextEditor.ControlsGroup>
          <RichTextEditor.Blockquote icon={QuoteIcon} />
          <RichTextEditor.CodeBlock icon={CodeBlockIcon} />
        </RichTextEditor.ControlsGroup>
        <RichTextEditor.ControlsGroup>
          <RichTextEditor.Link
            icon={SafeLinkIcon}
            initialExternal
            styles={{ linkEditorExternalControl: { display: 'none' } }}
          />
          <RichTextEditor.TableInsert icon={TableInsertIcon} />
        </RichTextEditor.ControlsGroup>
        <RichTextEditor.ControlsGroup>
          <RichTextEditor.Undo icon={UndoIcon} />
          <RichTextEditor.Redo icon={RedoIcon} />
        </RichTextEditor.ControlsGroup>
      </RichTextEditor.Toolbar>
      <RichTextEditor.Content />
    </RichTextEditor>
  );
}
