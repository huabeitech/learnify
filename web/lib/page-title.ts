export const siteName = "青禾学院"

export function formatPageTitle(name: string, stage?: string) {
  return [name, ...(stage ? [stage] : []), siteName].join(" · ")
}
