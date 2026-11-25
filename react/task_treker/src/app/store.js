import { configureStore } from '@reduxjs/toolkit';
import { setupListeners } from '@reduxjs/toolkit/query';
import usersReducer from '../features/users/usersSlice';
import uiReducer from '../features/ui/uiSlice';
import { usersMiddleware } from '../features/users/usersMiddleware';
import { tasksApi } from '../features/tasks/tasksApi';
import { loadFavorites, saveFavorites } from '../features/ui/favoritesStorage';

export function makeStore(preloadedState) {
  const store = configureStore({
    reducer: {
      users: usersReducer,
      ui: uiReducer,
      [tasksApi.reducerPath]: tasksApi.reducer,
    },
    preloadedState,
    middleware: (getDefaultMiddleware) => getDefaultMiddleware().concat(usersMiddleware, tasksApi.middleware),
  });
  setupListeners(store.dispatch);
  return store;
}

export function makeAppStore() {
  const store = makeStore({ ui: { favoriteUserIds: loadFavorites() } });
  let prev = store.getState().ui.favoriteUserIds;
  store.subscribe(() => {
    const ids = store.getState().ui.favoriteUserIds;
    if (ids !== prev) {
      prev = ids;
      saveFavorites(ids);
    }
  });
  return store;
}
