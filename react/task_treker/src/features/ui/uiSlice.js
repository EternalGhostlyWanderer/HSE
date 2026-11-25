import { createSelector, createSlice } from '@reduxjs/toolkit';
import { selectUsers } from '../users/usersSlice';

const uiSlice = createSlice({
  name: 'ui',
  initialState: { favoriteUserIds: [] },
  reducers: {
    favoriteAdded(state, { payload: id }) {
      if (!state.favoriteUserIds.includes(id)) state.favoriteUserIds.push(id);
    },
    favoriteRemoved(state, { payload: id }) {
      state.favoriteUserIds = state.favoriteUserIds.filter((x) => x !== id);
    },
  },
});

export const { favoriteAdded, favoriteRemoved } = uiSlice.actions;
export default uiSlice.reducer;

export const selectFavoriteIds = (state) => state.ui.favoriteUserIds;
export const selectIsFavorite = (state, id) => state.ui.favoriteUserIds.includes(id);
export const selectFavoritesCount = (state) => state.ui.favoriteUserIds.length;
export const selectFavoriteUsers = createSelector([selectUsers, selectFavoriteIds], (users, ids) =>
  users.filter((u) => ids.includes(u.id)),
);
