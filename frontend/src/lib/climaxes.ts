// The block/document attribute holding a mode's climax count (mode.ClimaxesKey
// on the backend).
export const CLIMAXES_KEY = 'climaxes'

// climaxOptions lists the counts a mode supports, as attribute values.
export function climaxOptions(max: number): string[] {
  return Array.from({ length: max }, (_, i) => String(i + 1))
}

// climaxesOrDefault returns value when the mode supports it, otherwise '1',
// matching the backend's fallback.
export function climaxesOrDefault(value: string | undefined, max: number): string {
  return value !== undefined && climaxOptions(max).includes(value) ? value : '1'
}
