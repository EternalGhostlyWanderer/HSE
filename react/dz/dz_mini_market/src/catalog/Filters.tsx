import styled from 'styled-components';
import {Button, Input} from '../ui';
import {CATEGORIES, type Category} from '../data/products';

const Bar = styled.div`
    display: flex;
    flex-direction: column;
    gap: ${({theme}) => theme.space(3)};
    margin-bottom: ${({theme}) => theme.space(6)};

    ${({theme}) => theme.media.md} {
        flex-direction: row;
        align-items: center;
        justify-content: space-between;
    }
`;

const Search = styled.div`
    flex: 1;
    max-width: 420px;
`;

const Chips = styled.div`
    display: flex;
    flex-wrap: wrap;
    gap: ${({theme}) => theme.space(2)};
`;

export type CategoryFilter = Category | 'all';

const OPTIONS: [CategoryFilter, string][] = [['all', 'Все'], ...(Object.entries(CATEGORIES) as [Category, string][])];

interface Props {
    query: string;
    category: CategoryFilter;
    onQuery: (q: string) => void;
    onCategory: (c: CategoryFilter) => void;
}

export function Filters({query, category, onQuery, onCategory}: Props) {
    return (
        <Bar>
            <Search>
                <Input
                    type="search"
                    label="Поиск товаров"
                    hideLabel
                    icon="🔎"
                    placeholder="Поиск товаров…"
                    value={query}
                    onChange={(e) => onQuery(e.target.value)}
                />
            </Search>
            <Chips role="group" aria-label="Категории">
                {OPTIONS.map(([value, label]) => (
                    <Button
                        key={value}
                        size="sm"
                        variant={category === value ? 'primary' : 'outline'}
                        aria-pressed={category === value}
                        onClick={() => onCategory(value)}
                    >
                        {label}
                    </Button>
                ))}
            </Chips>
        </Bar>
    );
}
