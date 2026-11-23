export type Category = 'audio' | 'peripherals' | 'home' | 'accessories';

export interface Product {
    id: number;
    title: string;
    price: number;
    emoji: string;
    category: Category;
    isNew?: boolean;
    discount?: number;
}

export const CATEGORIES: Record<Category, string> = {
    audio: 'Аудио',
    peripherals: 'Периферия',
    home: 'Для дома',
    accessories: 'Аксессуары',
};

export const PRODUCTS: Product[] = [
    {id: 1, title: 'Беспроводные наушники', price: 7990, emoji: '🎧', category: 'audio', isNew: true},
    {id: 2, title: 'Портативная колонка', price: 4590, emoji: '🔊', category: 'audio', discount: 15},
    {id: 3, title: 'Студийный микрофон', price: 9890, emoji: '🎙️', category: 'audio'},
    {id: 4, title: 'Механическая клавиатура', price: 11490, emoji: '⌨️', category: 'peripherals'},
    {id: 5, title: 'Игровая мышь', price: 3990, emoji: '🖱️', category: 'peripherals', isNew: true},
    {id: 6, title: 'Монитор 27″', price: 24990, emoji: '🖥️', category: 'peripherals', discount: 10},
    {id: 7, title: 'Настольная лампа', price: 2590, emoji: '💡', category: 'home'},
    {id: 8, title: 'Умная розетка', price: 1290, emoji: '🔌', category: 'home', isNew: true},
    {id: 9, title: 'Комнатное растение', price: 1890, emoji: '🪴', category: 'home'},
    {id: 10, title: 'Рюкзак для ноутбука', price: 5490, emoji: '🎒', category: 'accessories', discount: 20},
    {id: 11, title: 'Термокружка', price: 1490, emoji: '☕', category: 'accessories'},
    {id: 12, title: 'Умные часы', price: 14990, emoji: '⌚', category: 'accessories', isNew: true},
];

export const formatPrice = (v: number) =>
    new Intl.NumberFormat('ru-RU', {style: 'currency', currency: 'RUB', maximumFractionDigits: 0}).format(v);

const wait = (ms: number) => new Promise((r) => setTimeout(r, ms));

export async function fetchProducts(delay = 900): Promise<Product[]> {
    await wait(delay);
    return PRODUCTS;
}

export async function addToCartRequest(_id: number, delay = 700): Promise<void> {
    await wait(delay);
}

export function filterProducts(list: Product[], query: string, category: Category | 'all') {
    const q = query.trim().toLowerCase();
    return list.filter(
        (p) => (category === 'all' || p.category === category) && (!q || p.title.toLowerCase().includes(q)),
    );
}
