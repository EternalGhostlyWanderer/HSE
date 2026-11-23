import type {ReactElement} from 'react';
import {render} from '@testing-library/react';
import {ThemeModeProvider} from '../theme/ThemeModeProvider';

export const renderWithTheme = (ui: ReactElement) => render(<ThemeModeProvider>{ui}</ThemeModeProvider>);
