# Descriptions are stored as Markdown and edited WYSIWYG with Tiptap

The Description is stored as GitHub-flavored Markdown: portable, searchable and readable in backups. The Owner edits it in a WYSIWYG editor built from `@mantine/tiptap` and the official `@tiptap/markdown` extension. We chose this over Milkdown Crepe, which keeps Markdown more faithfully but looks foreign next to Mantine and is about three times heavier. `@tiptap/markdown` is an early release with known round-trip bugs, so a golden-file round-trip test suite and exact version pins guard against content loss.
