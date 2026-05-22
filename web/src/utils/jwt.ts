export function extractUidFromToken(token: string): string {
  try {
    const parts = String(token || '').split('.')
    if (parts.length < 2) return ''
    const payload = parts[1].replace(/-/g, '+').replace(/_/g, '/')
    const padded = payload + '='.repeat((4 - (payload.length % 4)) % 4)
    const json = atob(padded)
    const match = json.match(/"uid"\s*:\s*"?(\d+)"?/)
    return match ? match[1] : ''
  } catch {
    return ''
  }
}
