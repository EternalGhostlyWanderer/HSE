import {describe, expect, it, vi} from 'vitest';
import {screen} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {Button} from './Button';
import {renderWithTheme} from '../test/utils';

describe('Button', () => {
    it('loading блокирует кнопку и ставит aria-busy', async () => {
        const onClick = vi.fn();
        renderWithTheme(
            <Button loading onClick={onClick}>
                Купить
            </Button>,
        );
        const btn = screen.getByRole('button', {name: 'Купить'});
        expect(btn).toBeDisabled();
        expect(btn).toHaveAttribute('aria-busy', 'true');
        await userEvent.click(btn);
        expect(onClick).not.toHaveBeenCalled();
    });

    it('transient props не попадают в DOM', () => {
        renderWithTheme(
            <Button variant="danger" size="lg">
                Удалить
            </Button>,
        );
        const btn = screen.getByRole('button');
        for (const attr of ['variant', 'size', 'loading', '$variant', '$size']) {
            expect(btn).not.toHaveAttribute(attr);
        }
        expect(btn).toHaveAttribute('type', 'button');
    });
});
