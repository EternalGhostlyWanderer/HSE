import type {ButtonHTMLAttributes} from 'react';
import styled, {css} from 'styled-components';
import {Spinner} from './Spinner';

export type ButtonVariant = 'primary' | 'secondary' | 'outline' | 'danger';
export type ButtonSize = 'sm' | 'md' | 'lg';

const variants = {
    primary: css`
        background: ${({theme}) => theme.colors.primary};
        color: ${({theme}) => theme.colors.onPrimary};

        &:hover:not(:disabled) {
            background: ${({theme}) => theme.colors.primaryHover};
        }
    `,
    secondary: css`
        background: ${({theme}) => theme.colors.secondary};
        color: ${({theme}) => theme.colors.onSecondary};

        &:hover:not(:disabled) {
            background: ${({theme}) => theme.colors.secondaryHover};
        }
    `,
    outline: css`
        background: transparent;
        color: ${({theme}) => theme.colors.primary};
        border-color: currentColor;

        &:hover:not(:disabled) {
            background: ${({theme}) => theme.colors.surfaceHover};
        }
    `,
    danger: css`
        background: ${({theme}) => theme.colors.danger};
        color: ${({theme}) => theme.colors.onDanger};

        &:hover:not(:disabled) {
            background: ${({theme}) => theme.colors.dangerHover};
        }
    `,
} satisfies Record<ButtonVariant, unknown>;

const sizes = {
    sm: css`
        min-height: 32px;
        padding: 0 ${({theme}) => theme.space(3)};
        font-size: ${({theme}) => theme.font.size.sm};
    `,
    md: css`
        min-height: 40px;
        padding: 0 ${({theme}) => theme.space(4)};
        font-size: ${({theme}) => theme.font.size.md};
    `,
    lg: css`
        min-height: 48px;
        padding: 0 ${({theme}) => theme.space(6)};
        font-size: ${({theme}) => theme.font.size.lg};
    `,
} satisfies Record<ButtonSize, unknown>;

interface StyledProps {
    $variant: ButtonVariant;
    $size: ButtonSize;
    $loading: boolean;
    $fullWidth: boolean;
}

const StyledButton = styled.button<StyledProps>`
    position: relative;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: ${({theme}) => theme.space(2)};
    width: ${({$fullWidth}) => ($fullWidth ? '100%' : 'auto')};
    border: 1px solid transparent;
    border-radius: ${({theme}) => theme.radius.md};
    font-weight: ${({theme}) => theme.font.weight.medium};
    white-space: nowrap;
    cursor: pointer;
    transition: background ${({theme}) => theme.duration.fast} ease,
    transform ${({theme}) => theme.duration.fast} ease;

    ${({$variant}) => variants[$variant]}
    ${({$size}) => sizes[$size]}
    &:active:not(:disabled) {
        transform: scale(0.98);
    }

    &:disabled {
        opacity: ${({$loading}) => ($loading ? 0.85 : 0.5)};
        cursor: ${({$loading}) => ($loading ? 'progress' : 'not-allowed')};
    }
`;

export interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
    variant?: ButtonVariant;
    size?: ButtonSize;
    loading?: boolean;
    fullWidth?: boolean;
}

export function Button({
                           variant = 'primary',
                           size = 'md',
                           loading = false,
                           fullWidth = false,
                           disabled,
                           type = 'button',
                           children,
                           ...rest
                       }: ButtonProps) {
    return (
        <StyledButton
            type={type}
            $variant={variant}
            $size={size}
            $loading={loading}
            $fullWidth={fullWidth}
            disabled={disabled || loading}
            aria-busy={loading || undefined}
            {...rest}
        >
            {loading && <Spinner/>}
            {children}
        </StyledButton>
    );
}
