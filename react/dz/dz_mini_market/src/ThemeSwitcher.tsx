import styled from 'styled-components';
import {Button, visuallyHidden} from './ui';
import {useThemeMode} from './theme/ThemeModeProvider';
import {THEME_LABELS, type ThemeName} from './theme/theme';

const Group = styled.div`
    display: inline-flex;
    gap: ${({theme}) => theme.space(1)};
    padding: ${({theme}) => theme.space(1)};
    border: 1px solid ${({theme}) => theme.colors.border};
    border-radius: ${({theme}) => theme.radius.md};
`;

const VisuallyHiddenOnMobile = styled.span`
    ${visuallyHidden}
    ${({theme}) => theme.media.sm} {
        position: static;
        width: auto;
        height: auto;
        margin: 0;
        clip: auto;
    }
`;

const ICONS: Record<ThemeName, string> = {light: '☀️', dark: '🌙', contrast: '🌗'};

export function ThemeSwitcher() {
    const {mode, setMode} = useThemeMode();
    return (
        <Group role="group" aria-label="Тема оформления">
            {(Object.keys(THEME_LABELS) as ThemeName[]).map((name) => (
                <Button
                    key={name}
                    size="sm"
                    variant={mode === name ? 'primary' : 'secondary'}
                    aria-pressed={mode === name}
                    title={THEME_LABELS[name]}
                    onClick={() => setMode(name)}
                >
                    <span aria-hidden>{ICONS[name]}</span>
                    <VisuallyHiddenOnMobile>{THEME_LABELS[name]}</VisuallyHiddenOnMobile>
                </Button>
            ))}
        </Group>
    );
}
