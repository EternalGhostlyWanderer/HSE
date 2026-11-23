import {useState} from 'react';
import styled from 'styled-components';
import {Badge} from './ui';
import {Catalog} from './catalog/Catalog';
import {ThemeSwitcher} from './ThemeSwitcher';

const Header = styled.header`
    position: sticky;
    top: 0;
    z-index: 10;
    background: ${({theme}) => theme.colors.surface};
    border-bottom: 1px solid ${({theme}) => theme.colors.border};
`;

const Inner = styled.div`
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: ${({theme}) => theme.space(3)};
    max-width: 1280px;
    margin: 0 auto;
    padding: ${({theme}) => theme.space(3)} ${({theme}) => theme.space(4)};
`;

const Logo = styled.span`
    font-size: ${({theme}) => theme.font.size.lg};
    font-weight: ${({theme}) => theme.font.weight.bold};
`;

const Actions = styled.div`
    display: flex;
    align-items: center;
    gap: ${({theme}) => theme.space(3)};
`;

const Cart = styled.div`
    display: inline-flex;
    align-items: center;
    gap: ${({theme}) => theme.space(2)};
    font-weight: ${({theme}) => theme.font.weight.medium};
`;

const Main = styled.main`
    max-width: 1280px;
    margin: 0 auto;
    padding: ${({theme}) => theme.space(6)} ${({theme}) => theme.space(4)};
`;

const SkipLink = styled.a`
    position: absolute;
    left: ${({theme}) => theme.space(2)};
    top: -100px;
    z-index: 20;
    padding: ${({theme}) => theme.space(2)} ${({theme}) => theme.space(3)};
    background: ${({theme}) => theme.colors.primary};
    color: ${({theme}) => theme.colors.onPrimary};
    border-radius: ${({theme}) => theme.radius.sm};

    &:focus {
        top: ${({theme}) => theme.space(2)};
    }
`;

export default function App() {
    const [cart, setCart] = useState<Record<number, number>>({});
    const total = Object.values(cart).reduce((a, b) => a + b, 0);

    return (
        <>
            <SkipLink href="#main">К каталогу</SkipLink>
            <Header>
                <Inner>
                    <Logo>🛒 Мини-маркет</Logo>
                    <Actions>
                        <ThemeSwitcher/>
                        <Cart aria-live="polite">
                            <span>Корзина</span>
                            <Badge $tone={total ? 'primary' : 'neutral'} aria-label={`товаров: ${total}`}>
                                {total}
                            </Badge>
                        </Cart>
                    </Actions>
                </Inner>
            </Header>
            <Main id="main">
                <Catalog cart={cart} onAdded={(id) => setCart((c) => ({...c, [id]: (c[id] ?? 0) + 1}))}/>
            </Main>
        </>
    );
}
