import {describe, expect, it, vi} from 'vitest';
import {screen} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {ThemeSwitcher} from '../ThemeSwitcher';
import {renderWithTheme} from '../test/utils';
import {STORAGE_KEY} from './ThemeModeProvider';

describe('ThemeModeProvider', () => {
    it('берёт тему из prefers-color-scheme', () => {
        const spy = vi.spyOn(window, 'matchMedia').mockImplementation(
            (q) => ({
                matches: true, media: q, addEventListener() {
                }, removeEventListener() {
                }
            }) as unknown as MediaQueryList,
        );
        renderWithTheme(<ThemeSwitcher/>);
        expect(screen.getByRole('button', {name: /тёмная/i})).toHaveAttribute('aria-pressed', 'true');
        spy.mockRestore();
    });

    it('localStorage важнее системной темы', () => {
        localStorage.setItem(STORAGE_KEY, 'contrast');
        renderWithTheme(<ThemeSwitcher/>);
        expect(screen.getByRole('button', {name: /контрастная/i})).toHaveAttribute('aria-pressed', 'true');
    });

    it('сохраняет выбор в localStorage', async () => {
        renderWithTheme(<ThemeSwitcher/>);
        await userEvent.click(screen.getByRole('button', {name: /тёмная/i}));
        expect(localStorage.getItem(STORAGE_KEY)).toBe('dark');
        expect(screen.getByRole('button', {name: /тёмная/i})).toHaveAttribute('aria-pressed', 'true');
    });
});
