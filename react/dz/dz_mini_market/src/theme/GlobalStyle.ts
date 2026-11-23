import {createGlobalStyle} from 'styled-components';

export const GlobalStyle = createGlobalStyle`
    *, *::before, *::after {
        box-sizing: border-box;
    }

    :root {
        color-scheme: ${({theme}) => (theme.name === 'light' ? 'light' : 'dark')};
    }

    body {
        margin: 0;
        min-height: 100vh;
        background: ${({theme}) => theme.colors.bg};
        color: ${({theme}) => theme.colors.text};
        font-family: ${({theme}) => theme.font.family};
        font-size: ${({theme}) => theme.font.size.md};
        line-height: 1.5;
        transition: background ${({theme}) => theme.duration.normal} ease,
        color ${({theme}) => theme.duration.normal} ease;
    }

    button, input {
        font: inherit;
    }

    :focus-visible {
        outline: 2px solid ${({theme}) => theme.colors.focus};
        outline-offset: 2px;
    }

    @media (prefers-reduced-motion: reduce) {
        *, *::before, *::after {
            animation-duration: 0.01ms !important;
            animation-iteration-count: 1 !important;
            transition-duration: 0.01ms !important;
        }
    }
`;
