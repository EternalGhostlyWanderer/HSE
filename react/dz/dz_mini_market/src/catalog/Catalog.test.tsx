import {describe, expect, it, vi} from 'vitest';
import {screen, within} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {Catalog} from './Catalog';
import {renderWithTheme} from '../test/utils';
import {PRODUCTS} from '../data/products';

const setup = () => {
    const onAdded = vi.fn();
    renderWithTheme(<Catalog cart={{}} onAdded={onAdded} loadDelay={0} addDelay={0}/>);
    return {onAdded};
};

describe('Catalog', () => {
    it('сначала скелетоны, потом товары', async () => {
        setup();
        expect(screen.getByLabelText('Загрузка каталога')).toBeInTheDocument();
        expect(await screen.findAllByRole('listitem')).toHaveLength(PRODUCTS.length);
    });

    it('фильтрует по поиску', async () => {
        setup();
        await screen.findAllByRole('listitem');
        await userEvent.type(screen.getByRole('searchbox', {name: 'Поиск товаров'}), 'мышь');
        const items = screen.getAllByRole('listitem');
        expect(items).toHaveLength(1);
        expect(within(items[0]!).getByText('Игровая мышь')).toBeInTheDocument();
    });

    it('фильтрует по категории', async () => {
        setup();
        await screen.findAllByRole('listitem');
        await userEvent.click(screen.getByRole('button', {name: 'Аудио'}));
        expect(screen.getAllByRole('listitem')).toHaveLength(PRODUCTS.filter((p) => p.category === 'audio').length);
    });

    it('пустое состояние и сброс', async () => {
        setup();
        await screen.findAllByRole('listitem');
        await userEvent.type(screen.getByRole('searchbox'), 'несуществующий');
        expect(screen.getByText('Ничего не найдено')).toBeInTheDocument();
        await userEvent.click(screen.getByRole('button', {name: 'Сбросить фильтры'}));
        expect(screen.getAllByRole('listitem')).toHaveLength(PRODUCTS.length);
    });

    it('«В корзину» вызывает onAdded', async () => {
        const {onAdded} = setup();
        await screen.findAllByRole('listitem');
        await userEvent.click(screen.getByRole('button', {name: /«Игровая мышь» в корзину/}));
        await vi.waitFor(() => expect(onAdded).toHaveBeenCalledWith(5));
    });
});
