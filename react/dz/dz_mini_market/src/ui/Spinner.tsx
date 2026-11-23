import styled from 'styled-components';
import {spin} from './animations';

export const Spinner = styled.span.attrs({'aria-hidden': true})<{ $size?: string }>`
    display: inline-block;
    width: ${({$size = '1em'}) => $size};
    height: ${({$size = '1em'}) => $size};
    border: 2px solid currentColor;
    border-right-color: transparent;
    border-radius: 50%;
    animation: ${spin} 0.7s linear infinite;
`;
