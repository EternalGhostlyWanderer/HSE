import {createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode} from 'react';
import {ThemeProvider} from 'styled-components';
import {GlobalStyle} from './GlobalStyle';
import {themes, type ThemeName} from './theme';

export const STORAGE_KEY = 'mini-market:theme';
const DARK_QUERY = '(prefers-color-scheme: dark)';

const isThemeName = (v: unknown): v is ThemeName => typeof v === 'string' && v in themes;

function readStored(): ThemeName | null {
    try {
        const v = localStorage.getItem(STORAGE_KEY);
        return isThemeName(v) ? v : null;
    } catch {
        return null;
    }
}

const systemTheme = (): ThemeName =>
    typeof window !== 'undefined' && window.matchMedia?.(DARK_QUERY).matches ? 'dark' : 'light';

interface ThemeModeValue {
    mode: ThemeName;
    setMode: (m: ThemeName) => void;
}

const ThemeModeContext = createContext<ThemeModeValue | null>(null);

export function ThemeModeProvider({children}: { children: ReactNode }) {
    const [stored, setStored] = useState<ThemeName | null>(readStored);
    const [system, setSystem] = useState<ThemeName>(systemTheme);

    useEffect(() => {
        const mq = window.matchMedia?.(DARK_QUERY);
        if (!mq) return;
        const onChange = (e: MediaQueryListEvent) => setSystem(e.matches ? 'dark' : 'light');
        mq.addEventListener('change', onChange);
        return () => mq.removeEventListener('change', onChange);
    }, []);

    const setMode = useCallback((m: ThemeName) => {
        setStored(m);
        try {
            localStorage.setItem(STORAGE_KEY, m);
        } catch {
            // storage недоступен
        }
    }, []);

    const mode = stored ?? system;
    const value = useMemo(() => ({mode, setMode}), [mode, setMode]);

    return (
        <ThemeModeContext.Provider value={value}>
            <ThemeProvider theme={themes[mode]}>
                <GlobalStyle/>
                {children}
            </ThemeProvider>
        </ThemeModeContext.Provider>
    );
}

export function useThemeMode() {
    const ctx = useContext(ThemeModeContext);
    if (!ctx) throw new Error('useThemeMode outside ThemeModeProvider');
    return ctx;
}
