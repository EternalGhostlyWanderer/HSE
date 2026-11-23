import {keyframes} from 'styled-components';

export const spin = keyframes`
    to {
        transform: rotate(360deg);
    }
`;

export const shimmer = keyframes`
    from {
        background-position: 200% 0;
    }
    to {
        background-position: -200% 0;
    }
`;

export const fadeIn = keyframes`
    from {
        opacity: 0;
        transform: translateY(8px);
    }
    to {
        opacity: 1;
        transform: none;
    }
`;
