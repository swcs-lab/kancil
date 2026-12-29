# Rule: Mandatory Delete Confirmation Dialog

Every delete, remove, or uninstall button anywhere in the frontend **MUST** display a custom confirmation modal (`ConfirmDialog.vue`, never `window.confirm()`) asking the user to confirm before executing the destructive action.
