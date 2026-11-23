import styled from 'styled-components';
import {Badge, Button, Card, CardBody, CardFooter, CardMedia, VisuallyHidden} from '../ui';
import {CATEGORIES, formatPrice, type Product} from '../data/products';

const Title = styled.h3`
    margin: 0;
    font-size: ${({theme}) => theme.font.size.md};
    font-weight: ${({theme}) => theme.font.weight.medium};
`;

const Badges = styled.div`
    display: flex;
    flex-wrap: wrap;
    gap: ${({theme}) => theme.space(1)};
`;

const Price = styled.p`
    margin: 0;
    display: flex;
    flex-direction: column;
    font-size: ${({theme}) => theme.font.size.lg};
    font-weight: ${({theme}) => theme.font.weight.bold};
`;

const OldPrice = styled.s`
    font-size: ${({theme}) => theme.font.size.sm};
    font-weight: ${({theme}) => theme.font.weight.regular};
    color: ${({theme}) => theme.colors.textMuted};
`;

interface Props {
    product: Product;
    inCart: number;
    loading: boolean;
    onAdd: (id: number) => void;
}

export function ProductCard({product, inCart, loading, onAdd}: Props) {
    const {title, emoji, price, discount, isNew, category} = product;
    const finalPrice = discount ? Math.round(price * (1 - discount / 100)) : price;

    return (
        <Card $interactive>
            <CardMedia role="img" aria-label={title}>
                {emoji}
            </CardMedia>
            <CardBody>
                <Badges>
                    <Badge>{CATEGORIES[category]}</Badge>
                    {isNew && <Badge $tone="primary">Новинка</Badge>}
                    {discount && <Badge $tone="warning">−{discount}%</Badge>}
                    {inCart > 0 && <Badge $tone="success">В корзине: {inCart}</Badge>}
                </Badges>
                <Title>{title}</Title>
            </CardBody>
            <CardFooter>
                <Price>
                    {discount && (
                        <OldPrice>
                            <VisuallyHidden>Старая цена: </VisuallyHidden>
                            {formatPrice(price)}
                        </OldPrice>
                    )}
                    <span>
            {discount && <VisuallyHidden>Новая цена: </VisuallyHidden>}
                        {formatPrice(finalPrice)}
          </span>
                </Price>
                <Button
                    size="sm"
                    variant={inCart > 0 ? 'secondary' : 'primary'}
                    loading={loading}
                    onClick={() => onAdd(product.id)}
                    aria-label={`Добавить «${title}» в корзину`}
                >
                    {loading ? 'Добавляем…' : 'В корзину'}
                </Button>
            </CardFooter>
        </Card>
    );
}
