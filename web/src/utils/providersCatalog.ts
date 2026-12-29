import openaiIcon from '@/assets/providers/openai.png'
import anthropicIcon from '@/assets/providers/anthropic.png'
import geminiIcon from '@/assets/providers/gemini.png'
import deepseekIcon from '@/assets/providers/deepseek.png'
import commandCodeIcon from '@/assets/providers/command_code.png'
import groqIcon from '@/assets/providers/groq.png'
import mistralIcon from '@/assets/providers/mistral.png'
import xaiIcon from '@/assets/providers/xai.png'
import openrouterIcon from '@/assets/providers/openrouter.png'
import togetherIcon from '@/assets/providers/together.png'
import perplexityIcon from '@/assets/providers/perplexity.png'
import openaiCompatibleIcon from '@/assets/providers/openai_compatible.svg'

export interface ProviderOption {
  id: string
  label: string
  description: string
  needsBaseUrl: boolean
  iconUrl: string
}

export type EffortLevel = 'low' | 'medium' | 'high' | 'xhigh'

export const PROVIDERS: ProviderOption[] = [
  {
    id: 'openai',
    label: 'OpenAI',
    description: 'GPT-4o, GPT-4.1, and o3 reasoning models',
    needsBaseUrl: false,
    iconUrl: openaiIcon,
  },
  {
    id: 'anthropic',
    label: 'Anthropic',
    description: 'Claude 3.5 & 3.7 Sonnet and Haiku models',
    needsBaseUrl: false,
    iconUrl: anthropicIcon,
  },
  {
    id: 'gemini',
    label: 'Gemini',
    description: 'Google Gemini 2.0 & 2.5 Flash / Pro models',
    needsBaseUrl: false,
    iconUrl: geminiIcon,
  },
  {
    id: 'deepseek',
    label: 'DeepSeek',
    description: 'DeepSeek Chat & Reasoner models',
    needsBaseUrl: false,
    iconUrl: deepseekIcon,
  },
  {
    id: 'command_code',
    label: 'Command Code',
    description: 'Unified coding & agent gateway (commandcode.ai)',
    needsBaseUrl: false,
    iconUrl: commandCodeIcon,
  },
  {
    id: 'groq',
    label: 'Groq',
    description: 'Ultra-fast LPU inference for Llama & Mixtral',
    needsBaseUrl: false,
    iconUrl: groqIcon,
  },
  {
    id: 'mistral',
    label: 'Mistral',
    description: 'Mistral Large, Small & Codestral models',
    needsBaseUrl: false,
    iconUrl: mistralIcon,
  },
  {
    id: 'xai',
    label: 'xAI (Grok)',
    description: 'Grok 2 & Grok reasoning models',
    needsBaseUrl: false,
    iconUrl: xaiIcon,
  },
  {
    id: 'openrouter',
    label: 'OpenRouter',
    description: 'Unified router across 100+ hosted models',
    needsBaseUrl: false,
    iconUrl: openrouterIcon,
  },
  {
    id: 'together',
    label: 'Together AI',
    description: 'Open-weights Llama & Qwen inference cloud',
    needsBaseUrl: false,
    iconUrl: togetherIcon,
  },
  {
    id: 'perplexity',
    label: 'Perplexity',
    description: 'Sonar search-grounded reasoning models',
    needsBaseUrl: false,
    iconUrl: perplexityIcon,
  },
  {
    id: 'openai_compatible',
    label: 'OpenAI Compatible',
    description: 'Custom Ollama, vLLM, LM Studio, or proxy endpoint',
    needsBaseUrl: true,
    iconUrl: openaiCompatibleIcon,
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
