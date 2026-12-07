---
PLAN: "feat: form draws every input.FileKind field as a drop zone that uploads through router.FileSender"
---

> Read AGENTS.md at the repo root before any change. Moved here from `router/docs/LAST_PLAN_EXECUTED.md` (2026-12-07):
> the transport is done — `router.FileSender` (router), `rpc.Caller.SendFile` and the `crud` loopback upload a file
> (fields as the query, raw file as the body). This plan is the screen side (FILE_UPLOAD_DESIGN plan 7, FICHA D17).

| # | Work |
|---|---|
| 1 | `form` draws every field whose kind is `input.FileKind`: the field itself is the drop zone (drop one or more files on it, or one click on the same field opens «choose files»: one control, WCAG 2.2 2.5.7); one row per file |
| 2 | Before sending: `FileKind.ValidateFile(bytes)` (the same check the server runs) and, for images, compression with `image/frontend` |
| 3 | Send with `caller.(router.FileSender).SendFile(op, fields, file, into, done)`; without the capability the field says "this transport does not upload files" (an error constant with its `lang.json` translations) |
| 4 | Tests: the field asks for `router.FileSender`; a rejected type never leaves the browser; a transport without it is seen |
