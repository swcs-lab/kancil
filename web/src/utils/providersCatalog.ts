export interface ProviderOption {
  id: string
  label: string
  description: string
  needsBaseUrl: boolean
}

export type EffortLevel = 'low' | 'medium' | 'high' | 'xhigh'

export const PROVIDERS: ProviderOption[] = [
  {
    id: 'openai',
    label: 'OpenAI',
    description: 'GPT-4o, GPT-4.1, and o3 reasoning models',
    needsBaseUrl: false,
  },
  {
    id: 'anthropic',
    label: 'Anthropic',
    description: 'Claude 3.5 & 3.7 Sonnet and Haiku models',
    needsBaseUrl: false,
  },
  {
    id: 'gemini',
    label: 'Gemini',
    description: 'Google Gemini 2.0 & 2.5 Flash / Pro models',
    needsBaseUrl: false,
  },
  {
    id: 'deepseek',
    label: 'DeepSeek',
    description: 'DeepSeek Chat & Reasoner models',
    needsBaseUrl: false,
  },
  {
    id: 'command_code',
    label: 'Command Code',
    description: 'Unified coding & agent gateway (commandcode.ai)',
    needsBaseUrl: false,
  },
  {
    id: 'groq',
    label: 'Groq',
    description: 'Ultra-fast LPU inference for Llama & Mixtral',
    needsBaseUrl: false,
  },
  {
    id: 'mistral',
    label: 'Mistral',
    description: 'Mistral Large, Small & Codestral models',
    needsBaseUrl: false,
  },
  {
    id: 'xai',
    label: 'xAI (Grok)',
    description: 'Grok 2 & Grok reasoning models',
    needsBaseUrl: false,
  },
  {
    id: 'openrouter',
    label: 'OpenRouter',
    description: 'Unified router across 100+ hosted models',
    needsBaseUrl: false,
  },
  {
    id: 'together',
    label: 'Together AI',
    description: 'Open-weights Llama & Qwen inference cloud',
    needsBaseUrl: false,
  },
  {
    id: 'perplexity',
    label: 'Perplexity',
    description: 'Sonar search-grounded reasoning models',
    needsBaseUrl: false,
  },
  {
    id: 'openai_compatible',
    label: 'OpenAI Compatible',
    description: 'Custom Ollama, vLLM, LM Studio, or proxy endpoint',
    needsBaseUrl: true,
  },
]

export function getSupportedEffortLevels(
  providerType: string,
  modelName: string,
): EffortLevel[] {
  const m = modelName.toLowerCase()
  const p = providerType.toLowerCase()
  if (
    m.includes('o1') ||
    m.includes('o3') ||
    m.includes('o4') ||
    m.includes('gpt-5') ||
    m.includes('reason') ||
    m.includes('r1') ||
    m.includes('think') ||
    m.includes('claude-3-7') ||
    m.includes('claude-4') ||
    m.includes('gemini-2.5') ||
    p === 'command_code'
  ) {
    return ['low', 'medium', 'high', 'xhigh']
  }
  return ['low', 'medium', 'high']
}
