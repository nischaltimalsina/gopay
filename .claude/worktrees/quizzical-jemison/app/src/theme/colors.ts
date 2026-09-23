export const colors = {
  // Primary palette
  primary: '#0EA5E9',
  primaryDark: '#0284C7',
  primaryLight: '#38BDF8',

  // Background
  background: '#0F172A',
  surface: '#1E293B',
  surfaceLight: '#334155',

  // Text
  text: '#F8FAFC',
  textSecondary: '#94A3B8',
  textMuted: '#64748B',

  // Semantic
  success: '#22C55E',
  warning: '#F59E0B',
  error: '#EF4444',
  info: '#3B82F6',

  // Card type colors
  cardGeneral: '#3B82F6',
  cardStudent: '#22C55E',
  cardSenior: '#F59E0B',

  // Border
  border: '#334155',
  borderLight: '#475569',

  // White/Black
  white: '#FFFFFF',
  black: '#000000',
  transparent: 'transparent',
} as const;

export type ColorKey = keyof typeof colors;
