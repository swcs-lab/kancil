<script setup lang="ts">
import { computed } from 'vue'
import SearchableSelect, {
  type SearchableSelectOption,
} from '@/components/ui/SearchableSelect.vue'
import type {
  DynamicFormField,
  DynamicFormFieldOption,
} from '@/components/pkg/dynamic/types'

const props = withDefaults(
  defineProps<{
    id?: string
    field: DynamicFormField
    formData: Record<string, unknown>
    onChange: (val: string, selectedOption?: DynamicFormFieldOption) => void
    disabled?: boolean
    errorMessage?: string | null
  }>(),
  {
    id: undefined,
    disabled: false,
    errorMessage: null,
  },
)

const selectOptions = computed<SearchableSelectOption[]>(() => {
  const list = props.field.selectOptions ?? []
  return list.map((o) => ({
    value: String(o.value),
    label: o.label,
    disabled: o.disabled,
    tooltip: o.tooltip,
    badge: o.badge,
    badgeTone: o.badgeTone,
  }))
})

const currentVal = computed(() => {
  const v = props.formData[props.field.key]
  return typeof v === 'string' || typeof v === 'number' ? String(v) : ''
})

function handleSelect(val: string) {
  const matched = (props.field.selectOptions ?? []).find((o) => String(o.value) === val)
  props.onChange(val, matched)
}
</script>

<template>
  <SearchableSelect
    :id="id"
    :value="currentVal"
    :options="selectOptions"
    :placeholder="field.placeholder || 'Select option...'"
    :disabled="disabled || field.disabled"
    :loading="field.selectLoading"
    :error-message="errorMessage"
    @open="field.onSelectOpen?.()"
    @change="handleSelect"
  />
</template>
