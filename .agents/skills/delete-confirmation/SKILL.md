---
name: delete-confirmation
description: Standard pattern requiring a custom ConfirmDialog popup before executing any delete, remove, or uninstall action across all Kancil UI views, with non-dismissible modal overlays.
---

# Mandatory Delete Confirmation & Non-Dismissible Modals Skill

## Rule
1. Never execute a delete, uninstall, or remove API/store mutation directly on a single button click. Always open `ConfirmDialog.vue` (`@/components/common/ConfirmDialog.vue`) first, clearly stating what item is about to be deleted, and perform the destructive action only when the user clicks **Confirm / Delete**.
2. `ConfirmDialog.vue` and all modal popups across `web/src/` MUST wrap their `fixed inset-0` overlay in `<Teleport to="body">` so they center properly over the full viewport, and MUST NOT close when clicking the overlay or outside the dialog (no `@click.self` close handlers).

## Usage Pattern
1. Import `ConfirmDialog` from `@/components/common/ConfirmDialog.vue`.
2. Store pending target in a `ref` (e.g., `pendingDelete = ref<... | null>(null)`).
3. Clicking Delete/Trash sets `pendingDelete.value = item`.
4. `@confirm` executes the delete and clears `pendingDelete.value = null`; `@cancel` clears `pendingDelete.value = null`.
5. Never use native `window.confirm()`.
