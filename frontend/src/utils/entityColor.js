// Project/team colors follow the house identity: amber + neutrals
// (P&B dark clean, amber #F59E0B highlight). The old stock palettes
// (blue/green/purple/teal...) were retired; colors saved from them are
// remapped to the nearest identity tone at render time, so existing
// projects/teams adopt the identity without a data migration. Colors
// outside the legacy palettes (e.g. a custom hex picked by the user)
// pass through untouched.
export const ENTITY_COLORS = [
  '#F59E0B',
  '#FBBF24',
  '#D97706',
  '#B45309',
  '#92400E',
  '#A3A3A3',
  '#737373',
  '#E7E5E4'
]

export const DEFAULT_ENTITY_COLOR = '#F59E0B'

const LEGACY_COLOR_MAP = {
  '#2FBF9B': '#F59E0B', // old teal default
  '#3B82F6': '#F59E0B', // old blue
  '#10B981': '#D97706', // old green
  '#EF4444': '#B45309', // old red
  '#8B5CF6': '#92400E', // old purple
  '#EC4899': '#FBBF24', // old pink
  '#06B6D4': '#A3A3A3', // old cyan/teal
  '#84CC16': '#737373' // old lime
}

export function displayColor(color) {
  if (!color) return DEFAULT_ENTITY_COLOR
  return LEGACY_COLOR_MAP[color.toUpperCase()] || color
}
