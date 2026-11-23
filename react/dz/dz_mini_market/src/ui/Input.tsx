import {useId, type InputHTMLAttributes, type ReactNode} from 'react';
import styled from 'styled-components';
import {visuallyHidden} from './VisuallyHidden';

const Field = styled.div`
    display: flex;
    flex-direction: column;
    gap: ${({theme}) => theme.space(1)};
`;

const Label = styled.label<{ $hidden: boolean }>`
    font-size: ${({theme}) => theme.font.size.sm};
    font-weight: ${({theme}) => theme.font.weight.medium};
    color: ${({theme}) => theme.colors.textMuted};
    ${({$hidden}) => $hidden && visuallyHidden}
`;

const Wrap = styled.div`
    position: relative;
    display: flex;
    align-items: center;
`;

const Icon = styled.span`
    position: absolute;
    left: ${({theme}) => theme.space(3)};
    color: ${({theme}) => theme.colors.textMuted};
    pointer-events: none;
`;

const StyledInput = styled.input<{ $withIcon: boolean; $invalid: boolean }>`
    width: 100%;
    min-height: 44px;
    padding: 0 ${({theme}) => theme.space(3)};
    padding-left: ${({theme, $withIcon}) => theme.space($withIcon ? 10 : 3)};
    background: ${({theme}) => theme.colors.surface};
    color: ${({theme}) => theme.colors.text};
    border: 1px solid ${({theme, $invalid}) => ($invalid ? theme.colors.danger : theme.colors.border)};
    border-radius: ${({theme}) => theme.radius.md};
    transition: border-color ${({theme}) => theme.duration.fast} ease;

    &::placeholder {
        color: ${({theme}) => theme.colors.textMuted};
    }

    &:hover {
        border-color: ${({theme}) => theme.colors.primary};
    }

    &:focus-visible {
        outline: 2px solid ${({theme}) => theme.colors.focus};
        outline-offset: 0;
        border-color: transparent;
    }
`;

export interface InputProps extends InputHTMLAttributes<HTMLInputElement> {
    label: string;
    hideLabel?: boolean;
    icon?: ReactNode;
    invalid?: boolean;
}

export function Input({label, hideLabel = false, icon, invalid = false, id, ...rest}: InputProps) {
    const autoId = useId();
    const inputId = id ?? autoId;
    return (
        <Field>
            <Label htmlFor={inputId} $hidden={hideLabel}>
                {label}
            </Label>
            <Wrap>
                {icon && <Icon aria-hidden>{icon}</Icon>}
                <StyledInput
                    id={inputId}
                    $withIcon={Boolean(icon)}
                    $invalid={invalid}
                    aria-invalid={invalid || undefined}
                    {...rest}
                />
            </Wrap>
        </Field>
    );
}
