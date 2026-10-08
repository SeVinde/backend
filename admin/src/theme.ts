import {
  createTheme,
  defaultVariantColorsResolver,
  type CSSVariablesResolver,
  type MantineColorsTuple,
  type VariantColorsResolver,
} from '@mantine/core'

// Verde SeVinde: #0B7A55 (light, index 7) / #3DD69A (dark, index 4).
const brand: MantineColorsTuple = [
  '#e7f8f0',
  '#cdf0df',
  '#9fe3c3',
  '#6ddba9',
  '#3dd69a',
  '#1fb87e',
  '#119a68',
  '#0b7a55',
  '#07684a',
  '#03553b',
]

// Gri cu nuanță verzuie (tokens light: ink/mute/line/surf2).
const gray: MantineColorsTuple = [
  '#f7f9f6',
  '#f1f4f0',
  '#e9ede8',
  '#e3e8e3',
  '#d5dcd6',
  '#aeb8b1',
  '#5b6760',
  '#46524b',
  '#2c3832',
  '#0f1a14',
]

// Paletă dark (tokens dark: ink/mute/line/surf2/surf/bg).
const dark: MantineColorsTuple = [
  '#e8efea',
  '#c9d5ce',
  '#93a39a',
  '#6e7d75',
  '#25302b',
  '#2b3631',
  '#1b2320',
  '#141a17',
  '#101512',
  '#0b0f0d',
]

/** Text pe accent: alb în light, aproape negru pe verdele deschis din dark (token accInk). */
const variantColorResolver: VariantColorsResolver = (input) => {
  const colors = defaultVariantColorsResolver(input)
  const isPrimary = !input.color || input.color === 'brand' || input.color === input.theme.primaryColor
  if (isPrimary && input.variant === 'filled') return { ...colors, color: 'var(--sv-acc-ink)' }
  return colors
}

const FONT = 'Geist, Inter, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif'

export const theme = createTheme({
  primaryColor: 'brand',
  primaryShade: { light: 7, dark: 4 },
  variantColorResolver,
  colors: { brand, gray, dark },
  black: '#0F1A14',
  fontFamily: FONT,
  fontFamilyMonospace: '"Geist Mono", ui-monospace, SFMono-Regular, Menlo, monospace',
  headings: { fontFamily: FONT, fontWeight: '700' },
  defaultRadius: 'md',
  radius: { xs: '6px', sm: '8px', md: '12px', lg: '14px', xl: '18px' },
  shadows: {
    xs: '0 1px 2px rgba(16,24,20,.05)',
    sm: '0 1px 2px rgba(16,24,20,.06), 0 1px 3px rgba(16,24,20,.04)',
  },
  components: {
    Card: { defaultProps: { radius: 'xl', withBorder: true, shadow: 'xs', padding: 'lg' } },
    Paper: { defaultProps: { radius: 'xl' } },
    Button: { defaultProps: { radius: 'xl' } },
    TextInput: { defaultProps: { radius: 'md' } },
    PasswordInput: { defaultProps: { radius: 'md' } },
    Select: { defaultProps: { radius: 'md' } },
    // Peste Drawer (200) – editarea/confirmările se deschid din drawer-ele de detalii; sub Popover (300).
    Modal: { defaultProps: { radius: 'xl', centered: true, zIndex: 250 } },
    Badge: { defaultProps: { radius: 'xl', variant: 'light' }, styles: { root: { textTransform: 'none', fontWeight: 600 } } },
    Tooltip: { defaultProps: { withArrow: true } },
  },
})

/** Tokens SPEC §1 expuși ca variabile CSS (--sv-*). */
export const cssVariablesResolver: CSSVariablesResolver = () => ({
  variables: {},
  light: {
    '--sv-bg': '#F3F5F2',
    '--sv-surf': '#FFFFFF',
    '--sv-surf2': '#F1F4F0',
    '--sv-ink': '#0F1A14',
    '--sv-mute': '#5B6760',
    '--sv-line': '#E3E8E3',
    '--sv-acc': '#0B7A55',
    '--sv-acc-ink': '#FFFFFF',
    '--sv-soft': '#E1F3EA',
    '--sv-danger': '#C62F2F',
    '--sv-tint': '#DCE5DE',
    '--mantine-color-body': '#FFFFFF',
    '--mantine-color-text': '#0F1A14',
    '--mantine-color-dimmed': '#5B6760',
    '--mantine-color-default-border': '#E3E8E3',
  },
  dark: {
    '--sv-bg': '#0B0F0D',
    '--sv-surf': '#141A17',
    '--sv-surf2': '#1B2320',
    '--sv-ink': '#E8EFEA',
    '--sv-mute': '#93A39A',
    '--sv-line': '#25302B',
    '--sv-acc': '#3DD69A',
    '--sv-acc-ink': '#04140D',
    '--sv-soft': '#123024',
    '--sv-danger': '#F06A6A',
    '--sv-tint': '#1F2A25',
    '--mantine-color-body': '#141A17',
    '--mantine-color-text': '#E8EFEA',
    '--mantine-color-dimmed': '#93A39A',
    '--mantine-color-default-border': '#25302B',
  },
})
