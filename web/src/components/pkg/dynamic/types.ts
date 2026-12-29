export interface DynamicFormFieldOption {
  label: string
  value: string | number | boolean
  disabled?: boolean
  tooltip?: string
  badge?: string
  badgeTone?: 'recommended' | 'compatible' | 'tight' | 'insufficient'
}

export type DynamicFieldType =
  | 'text'
  | 'password'
  | 'url'
  | 'textarea'
  | 'select'
  | 'switch'
  | 'button'

export interface DynamicFormFieldActionButton {
  label?: string
  title?: string
  disabled?: boolean
  loading?: boolean
  onClick: (formData: Record<string, unknown>) => void | Promise<void>
}

export interface DynamicFormFieldNormal {
  key: string
  label?: string
  type: DynamicFieldType
  placeholder?: string
  col?: number
  required?: boolean
  disabled?: boolean
  rows?: number
  maxLength?: number
  disableAutofill?: boolean
  hintText?: string
  sparkleLoading?: boolean
  actionButton?: DynamicFormFieldActionButton
  defaultValue?: unknown
  booleanDefault?: boolean
  selectOptions?: DynamicFormFieldOption[]
  selectLoading?: boolean
  onSelectOpen?: () => void | Promise<void>
  buttonLabel?: string
  buttonLoading?: boolean
  buttonStatusText?: string
  buttonStatusSuccess?: boolean
  onButtonClick?: (formData: Record<string, unknown>) => void | Promise<void>
  showOnTrue?: string
  hideOnTrue?: string
  showOnValues?: {
    key: string
    values: (string | number | boolean)[]
  }
  hiddenFn?: (formData: Record<string, unknown>) => boolean
  onFieldChange?: (
    value: unknown,
    formData: Record<string, unknown>,
    setField: (key: string, val: unknown) => void,
    selectedOption?: DynamicFormFieldOption,
  ) => void
}

export type DynamicFormField = DynamicFormFieldNormal
