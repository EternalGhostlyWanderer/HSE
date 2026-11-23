export type ThemeName = 'light' | 'dark' | 'contrast';

export interface Palette {
    bg: string;
    surface: string;
    surfaceHover: string;
    border: string;
    text: string;
    textMuted: string;
    primary: string;
    primaryHover: string;
    onPrimary: string;
    secondary: string;
    secondaryHover: string;
    onSecondary: string;
    danger: string;
    dangerHover: string;
    onDanger: string;
    success: string;
    onSuccess: string;
    warning: string;
    onWarning: string;
    focus: string;
    skeleton: string;
    skeletonShine: string;
    shadow: string;
}

export interface AppTheme {
    name: ThemeName;
    colors: Palette;
    radius: { sm: string; md: string; lg: string; pill: string };
    space: (n: number) => string;
    font: {
        family: string;
        size: { xs: string; sm: string; md: string; lg: string; xl: string };
        weight: { regular: number; medium: number; bold: number };
    };
    shadow: { card: string; cardHover: string };
    media: { sm: string; md: string; lg: string };
    duration: { fast: string; normal: string };
}

const base: Omit<AppTheme, 'name' | 'colors' | 'shadow'> = {
    radius: {sm: '6px', md: '10px', lg: '16px', pill: '999px'},
    space: (n) => `${n * 4}px`,
    font: {
        family: "'Inter', system-ui, -apple-system, 'Segoe UI', Roboto, sans-serif",
        size: {xs: '12px', sm: '14px', md: '16px', lg: '18px', xl: '28px'},
        weight: {regular: 400, medium: 500, bold: 700},
    },
    media: {
        sm: '@media (min-width: 600px)',
        md: '@media (min-width: 900px)',
        lg: '@media (min-width: 1200px)',
    },
    duration: {fast: '150ms', normal: '250ms'},
};

const shadowOf = (c: Palette) => ({
    card: `0 1px 3px ${c.shadow}`,
    cardHover: `0 8px 24px ${c.shadow}`,
});

const lightColors: Palette = {
    bg: '#f6f7f9',
    surface: '#ffffff',
    surfaceHover: '#eef1f6',
    border: '#dde1e8',
    text: '#14161a',
    textMuted: '#5c6370',
    primary: '#3b5bdb',
    primaryHover: '#2f4ac0',
    onPrimary: '#ffffff',
    secondary: '#e7ebf3',
    secondaryHover: '#d9dfeb',
    onSecondary: '#14161a',
    danger: '#c92a5a',
    dangerHover: '#ad224d',
    onDanger: '#ffffff',
    success: '#d3f9d8',
    onSuccess: '#1b5e20',
    warning: '#fff3bf',
    onWarning: '#7a4d00',
    focus: '#4c6ef5',
    skeleton: '#e4e7ec',
    skeletonShine: '#f3f5f8',
    shadow: 'rgba(20, 22, 26, 0.12)',
};

const darkColors: Palette = {
    bg: '#0f1115',
    surface: '#171a21',
    surfaceHover: '#20242d',
    border: '#2a2f3a',
    text: '#e8eaee',
    textMuted: '#9aa2b1',
    primary: '#7c94ff',
    primaryHover: '#94a8ff',
    onPrimary: '#0f1115',
    secondary: '#262b36',
    secondaryHover: '#303644',
    onSecondary: '#e8eaee',
    danger: '#f06595',
    dangerHover: '#f783ac',
    onDanger: '#0f1115',
    success: '#1e3a26',
    onSuccess: '#8ce99a',
    warning: '#3d3214',
    onWarning: '#ffe066',
    focus: '#94a8ff',
    skeleton: '#232833',
    skeletonShine: '#2e3441',
    shadow: 'rgba(0, 0, 0, 0.5)',
};

const contrastColors: Palette = {
    bg: '#000000',
    surface: '#000000',
    surfaceHover: '#1a1a1a',
    border: '#ffffff',
    text: '#ffffff',
    textMuted: '#e0e0e0',
    primary: '#ffd400',
    primaryHover: '#ffe14d',
    onPrimary: '#000000',
    secondary: '#ffffff',
    secondaryHover: '#d9d9d9',
    onSecondary: '#000000',
    danger: '#ff6b6b',
    dangerHover: '#ff8f8f',
    onDanger: '#000000',
    success: '#00e676',
    onSuccess: '#000000',
    warning: '#ffd400',
    onWarning: '#000000',
    focus: '#00e5ff',
    skeleton: '#333333',
    skeletonShine: '#555555',
    shadow: 'rgba(255, 255, 255, 0)',
};

const make = (name: ThemeName, colors: Palette): AppTheme => ({
    ...base,
    name,
    colors,
    shadow: shadowOf(colors),
});

export const themes: Record<ThemeName, AppTheme> = {
    light: make('light', lightColors),
    dark: make('dark', darkColors),
    contrast: make('contrast', contrastColors),
};

export const THEME_LABELS: Record<ThemeName, string> = {
    light: 'Светлая',
    dark: 'Тёмная',
    contrast: 'Контрастная',
};
