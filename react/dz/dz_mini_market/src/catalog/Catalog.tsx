import {useEffect, useMemo, useState} from 'react';
import styled from 'styled-components';
import {Grid, VisuallyHidden} from '../ui';
import {addToCartRequest, fetchProducts, filterProducts, type Product} from '../data/products';
import {Filters, type CategoryFilter} from './Filters';
import {ProductCard} from './ProductCard';
import {ProductSkeleton} from './ProductSkeleton';
import {EmptyState} from './EmptyState';

const Count = styled.p`
    margin: 0 0 ${({theme}) => theme.space(3)};
    color: ${({theme}) => theme.colors.textMuted};
    font-size: ${({theme}) => theme.font.size.sm};
`;

interface Props {
    cart: Record<number, number>;
    onAdded: (id: number) => void;
    loadDelay?: number;
    addDelay?: number;
}

export function Catalog({cart, onAdded, loadDelay, addDelay}: Props) {
    const [products, setProducts] = useState<Product[] | null>(null);
    const [query, setQuery] = useState('');
    const [category, setCategory] = useState<CategoryFilter>('all');
    const [pending, setPending] = useState<Set<number>>(new Set());
    const [announce, setAnnounce] = useState('');

    useEffect(() => {
        let alive = true;
        fetchProducts(loadDelay).then((list) => alive && setProducts(list));
        return () => {
            alive = false;
        };
    }, [loadDelay]);

    const visible = useMemo(
        () => (products ? filterProducts(products, query, category) : []),
        [products, query, category],
    );

    const handleAdd = async (id: number) => {
        setPending((s) => new Set(s).add(id));
        await addToCartRequest(id, addDelay);
        setPending((s) => {
            const next = new Set(s);
            next.delete(id);
            return next;
        });
        onAdded(id);
        const title = products?.find((p) => p.id === id)?.title;
        setAnnounce(`«${title}» добавлен в корзину`);
    };

    const reset = () => {
        setQuery('');
        setCategory('all');
    };

    return (
        <section aria-labelledby="catalog-title">
            <VisuallyHidden as="h1" id="catalog-title">
                Каталог
            </VisuallyHidden>
            <Filters query={query} category={category} onQuery={setQuery} onCategory={setCategory}/>

            {products === null ? (
                <Grid aria-busy="true" aria-label="Загрузка каталога">
                    {Array.from({length: 8}, (_, i) => (
                        <ProductSkeleton key={i}/>
                    ))}
                </Grid>
            ) : visible.length === 0 ? (
                <EmptyState query={query} onReset={reset}/>
            ) : (
                <>
                    <Count aria-live="polite">Найдено товаров: {visible.length}</Count>
                    <Grid as="ul">
                        {visible.map((p) => (
                            <li key={p.id}>
                                <ProductCard product={p} inCart={cart[p.id] ?? 0} loading={pending.has(p.id)}
                                             onAdd={handleAdd}/>
                            </li>
                        ))}
                    </Grid>
                </>
            )}
            <VisuallyHidden role="status" aria-live="polite">
                {announce}
            </VisuallyHidden>
        </section>
    );
}
