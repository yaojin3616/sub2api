export const DEFAULT_SITE_NAME = 'Bisheng Router'

export function resolveSiteName(value?: string | null): string {
  const name = value?.trim()
  if (!name || ['bisheng llm', 'sub2api', 'dsh'].includes(name.toLowerCase())) {
    return DEFAULT_SITE_NAME
  }
  return name
}
