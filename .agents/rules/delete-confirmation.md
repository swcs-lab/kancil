# Rule: Mandatory Delete Confirmation & Non-Dismissible Modals

Every delete, remove, or uninstall button anywhere in the frontend **MUST** display a custom confirmation modal (`ConfirmDialog.vue`, never `window.confirm()`) asking the user to confirm before executing the destructive action.

- `ConfirmDialog.vue` and **ALL** modal/popup overlays across `web/src/` **MUST** render via `<Teleport to="body">` so they center cleanly on the viewport and **MUST NOT** close when clicking the backdrop/overlay or clicking outside (never attach `@click.self` close handlers).
