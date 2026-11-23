import styled from 'styled-components';
import {shimmer} from './animations';

export const Skeleton = styled.span.attrs({'aria-hidden': true})<{
    $width?: string;
    $height?: string;
    $round?: boolean;
}>`
    display: block;
    width: ${({$width = '100%'}) => $width};
    height: ${({$height = '1em'}) => $height};
    border-radius: ${({theme, $round}) => ($round ? theme.radius.pill : theme.radius.sm)};
    background: linear-gradient(
            90deg,
            ${({theme}) => theme.colors.skeleton} 25%,
            ${({theme}) => theme.colors.skeletonShine} 50%,
            ${({theme}) => theme.colors.skeleton} 75%
    );
    background-size: 200% 100%;
    animation: ${shimmer} 1.4s ease-in-out infinite;
`;
