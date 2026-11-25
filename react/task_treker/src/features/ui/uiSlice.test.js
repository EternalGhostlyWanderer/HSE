import { describe, expect, it } from 'vitest';
import uiReducer, { favoriteAdded, favoriteRemoved, selectFavoriteUsers, selectFavoritesCount } from './uiSlice';

describe('uiSlice', () => {
  it('избранное без дублей', () => {
    let state = uiReducer(undefined, favoriteAdded('1'));
    state = uiReducer(state, favoriteAdded('1'));
    state = uiReducer(state, favoriteAdded('2'));
    expect(state.favoriteUserIds).toEqual(['1', '2']);
    state = uiReducer(state, favoriteRemoved('1'));
    expect(state.favoriteUserIds).toEqual(['2']);
  });

  it('selectors избранных и счётчика', () => {
    const root = {
      users: { items: [{ id: '1' }, { id: '2' }, { id: '3' }] },
      ui: { favoriteUserIds: ['3', '1'] },
    };
    expect(selectFavoriteUsers(root).map((u) => u.id)).toEqual(['1', '3']);
    expect(selectFavoritesCount(root)).toBe(2);
  });
});
