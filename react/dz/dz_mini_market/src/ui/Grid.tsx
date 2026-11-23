import styled from 'styled-components';

export const Grid = styled.div<{ $gap?: number }>`
    display: grid;
    grid-template-columns: 1fr;
    gap: ${({theme, $gap = 4}) => theme.space($gap)};
    margin: 0;
    padding: 0;
    list-style: none;

    ${({theme}) => theme.media.sm} {
        grid-template-columns: repeat(2, minmax(0, 1fr));
    }

    ${({theme}) => theme.media.md} {
        grid-template-columns: repeat(3, minmax(0, 1fr));
    }

    ${({theme}) => theme.media.lg} {
        grid-template-columns: repeat(4, minmax(0, 1fr));
    }
`;
