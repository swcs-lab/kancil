---
trigger: always_on
---

# Mandatory DynamicForm Standard

All data entry, configuration, and settings forms across `web/src/views/` and `web/src/components/` **MUST** be rendered using `<DynamicForm>` (`@/components/pkg/DynamicForm.vue`) with typed `DynamicFormField[]` schemas (`@/components/pkg/dynamic/types`).

- **Never** hand-code raw `<form>`, `<input>`, `<select>`, or `<textarea>` grids for entity creation, editing, provider accounts, router setup, orchestrator settings, MCP configuration, or application settings.
- Use `<DynamicForm>` props (`:fields`, `:form-data`, `:on-change`, `:field-errors`, `:disabled`) and `vue-icons-plus` icons only.
