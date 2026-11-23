import {describe, expect, it} from 'vitest';
import {themes} from './theme';

const shape = (o: unknown): unknown =>
    typeof o === 'object' && o !== null
        ? Object.fromEntries(Object.entries(o).sort().map(([k, v]) => [k, shape(v)]))
        : typeof o;

describe('themes', () => {
    it('все темы одной формы', () => {
        const [first, ...rest] = Object.values(themes);
        rest.forEach((t) => expect(shape(t)).toEqual(shape(first)));
    });
});
