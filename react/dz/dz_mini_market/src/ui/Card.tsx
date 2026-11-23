import styled, {css} from 'styled-components';
import {fadeIn} from './animations';

export const Card = styled.article<{ $interactive?: boolean }>`
    display: flex;
    flex-direction: column;
    overflow: hidden;
    background: ${({theme}) => theme.colors.surface};
    border: 1px solid ${({theme}) => theme.colors.border};
    border-radius: ${({theme}) => theme.radius.lg};
    box-shadow: ${({theme}) => theme.shadow.card};
    animation: ${fadeIn} ${({theme}) => theme.duration.normal} ease both;

    ${({$interactive}) =>
            $interactive &&
            css`
                transition: box-shadow ${({theme}) => theme.duration.normal} ease,
                transform ${({theme}) => theme.duration.normal} ease;

                &:hover {
                    box-shadow: ${({theme}) => theme.shadow.cardHover};
                    transform: translateY(-2px);
                }
            `}
`;

export const CardMedia = styled.div`
    display: grid;
    place-items: center;
    aspect-ratio: 4 / 3;
    background: ${({theme}) => theme.colors.surfaceHover};
    font-size: 64px;
`;

export const CardBody = styled.div`
    display: flex;
    flex: 1;
    flex-direction: column;
    gap: ${({theme}) => theme.space(2)};
    padding: ${({theme}) => theme.space(4)};
`;

export const CardFooter = styled.div`
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: ${({theme}) => theme.space(3)};
    padding: 0 ${({theme}) => theme.space(4)} ${({theme}) => theme.space(4)};
`;
