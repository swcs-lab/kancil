<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { DynamicFieldRenderer } from '@/components/pkg/dynamic'
import type {
  DynamicFormField,
  DynamicFormFieldOption,
} from '@/components/pkg/dynamic/types'

const props = withDefaults(
  defineProps<{
    fields: DynamicFormField[]
    formData: Record<string, unknown>
    onChange: (key: string, value: unknown) => void
    fieldErrors?: Record<string, string | null>
    disabled?: boolean
  }>(),
  {
    fieldErrors: () => ({}),
    disabled: false,
  },
)

function isFieldHidden(field: DynamicFormField): boolean {
  if (typeof field.hiddenFn === 'function') {
    return field.hiddenFn(props.formData)
  }
  if (field.showOnValues) {
    const val = props.formData[field.showOnValues.key]
    if (!field.showOnValues.values.includes(val as string | number | boolean)) return true
  }
  if (field.hideOnTrue) {
    const val = props.formData[field.hideOnTrue]
    if (val === true || val === 'true' || val === 1 || val === '1') return true
  }
  if (field.showOnTrue) {
    const val = props.formData[field.showOnTrue]
    if (val !== true && val !== 'true' && val !== 1 && val !== '1') return true
  }
  return false
}

const visibleFields = computed(() => props.fields.filter((f) => !isFieldHidden(f)))

function handleFieldChange(key: string, value: unknown, selectedOption?: DynamicFormFieldOption) {
  props.onChange(key, value)
  const fld = props.fields.find((f) => f.key === key)
  if (fld && typeof fld.onFieldChange === 'function') {
    const updatedData = { ...props.formData, [key]: value }
    fld.onFieldChange(
      value,
      updatedData,
      (targetKey: string, targetVal: unknown) => {
        props.onChange(targetKey, targetVal)
      },
      selectedOption,
    )
  }
}

onMounted(() => {
  for (const fld of props.fields) {
    if (!fld.key) continue
    if (props.formData[fld.key] === undefined || props.formData[fld.key] === '') {
      if (fld.type === 'switch' && fld.booleanDefault !== undefined) {
        props.onChange(fld.key, fld.booleanDefault)
      } else if (fld.defaultValue !== undefined && props.formData[fld.key] === undefined) {
        props.onChange(fld.key, fld.defaultValue)
      }
    }
  }
})
</script>

<template>
  <div class="grid grid-cols-12 gap-3.5">
    <DynamicFieldRenderer
      v-for="field in visibleFields"
      :key="field.key"
      :field="field"
      :form-data="formData"
      :on-change="handleFieldChange"
      :error-message="fieldErrors[field.key] ?? null"
      :disabled="disabled"
    />
  </div>
</template>
