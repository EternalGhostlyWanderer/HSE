import styled from 'styled-components';
import {Button} from '../ui';
import {fadeIn} from '../ui/animations';

const Box = styled.div`
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: ${({theme}) => theme.space(3)};
    padding: ${({theme}) => theme.space(12)} ${({theme}) => theme.space(4)};
    text-align: center;
    border: 2px dashed ${({theme}) => theme.colors.border};
    border-radius: ${({theme}) => theme.radius.lg};
    animation: ${fadeIn} ${({theme}) => theme.duration.normal} ease both;
`;

const Emoji = styled.span`
    font-size: 56px;
`;

const Title = styled.h2`
    margin: 0;
    font-size: ${({theme}) => theme.font.size.lg};
`;

const Text = styled.p`
    margin: 0;
    color: ${({theme}) => theme.colors.textMuted};
`;

export function EmptyState({query, onReset}: { query: string; onReset: () => void }) {
    return (
        <Box role="status">
            <Emoji aria-hidden>🔍</Emoji>
            <Title>Ничего не найдено</Title>
            <Text>
                {query ? `По запросу «${query}» товаров нет.` : 'В этой категории пока нет товаров.'} Попробуйте
                изменить
                фильтры.
            </Text>
            <Button variant="outline" onClick={onReset}>
                Сбросить фильтры
            </Button>
        </Box>
    );
}
