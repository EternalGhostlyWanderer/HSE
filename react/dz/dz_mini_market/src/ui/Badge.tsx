import styled, {css} from 'styled-components';

export type BadgeTone = 'neutral' | 'primary' | 'success' | 'warning';

const tones = {
    neutral: css`
        background: ${({theme}) => theme.colors.secondary};
        color: ${({theme}) => theme.colors.onSecondary};
    `,
    primary: css`
        background: ${({theme}) => theme.colors.primary};
        color: ${({theme}) => theme.colors.onPrimary};
    `,
    success: css`
        background: ${({theme}) => theme.colors.success};
        color: ${({theme}) => theme.colors.onSuccess};
    `,
    warning: css`
        background: ${({theme}) => theme.colors.warning};
        color: ${({theme}) => theme.colors.onWarning};
    `,
} satisfies Record<BadgeTone, unknown>;

export const Badge = styled.span<{ $tone?: BadgeTone }>`
    display: inline-flex;
    align-items: center;
    gap: ${({theme}) => theme.space(1)};
    padding: 2px ${({theme}) => theme.space(2)};
    border-radius: ${({theme}) => theme.radius.pill};
    font-size: ${({theme}) => theme.font.size.xs};
    font-weight: ${({theme}) => theme.font.weight.bold};
    line-height: 1.6;
    white-space: nowrap;
    ${({$tone = 'neutral'}) => tones[$tone]}
`;
