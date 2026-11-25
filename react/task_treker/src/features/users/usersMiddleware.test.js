import { describe, expect, it, vi } from 'vitest';
import { makeStore } from '../../app/store';
import { usersFailed, usersLoaded, usersLoading, usersRequested } from './usersSlice';
import usersReducer from './usersSlice';

const USERS = [{ id: '1', name: 'Анна', email: 'a@a' }];
const ok = (body) => Promise.resolve(new Response(JSON.stringify(body), { status: 200 }));

describe('usersMiddleware', () => {
  it('ошибка, затем успешный повтор', async () => {
    const fetchMock = vi
      .spyOn(globalThis, 'fetch')
      .mockResolvedValueOnce(new Response('oops', { status: 500 }))
      .mockImplementationOnce(() => ok(USERS));
    const store = makeStore();

    store.dispatch(usersRequested());
    expect(store.getState().users.status).toBe('loading');
    await vi.waitFor(() => expect(store.getState().users.status).toBe('failed'));
    expect(store.getState().users.error).toBe('HTTP 500');

    store.dispatch(usersRequested());
    await vi.waitFor(() => expect(store.getState().users.status).toBe('succeeded'));
    expect(store.getState().users.items).toEqual(USERS);
    expect(store.getState().users.error).toBeNull();
    expect(fetchMock).toHaveBeenCalledTimes(2);
  });

  it('сетевая ошибка попадает в state', async () => {
    vi.spyOn(globalThis, 'fetch').mockRejectedValueOnce(new TypeError('Failed to fetch'));
    const store = makeStore();
    store.dispatch(usersRequested());
    await vi.waitFor(() => expect(store.getState().users.status).toBe('failed'));
    expect(store.getState().users.error).toBe('сервер недоступен');
  });

  it('не дублирует запрос во время загрузки', async () => {
    const fetchMock = vi.spyOn(globalThis, 'fetch').mockImplementation(() => ok(USERS));
    const store = makeStore();
    store.dispatch(usersRequested());
    store.dispatch(usersRequested());
    store.dispatch(usersRequested());
    await vi.waitFor(() => expect(store.getState().users.status).toBe('succeeded'));
    expect(fetchMock).toHaveBeenCalledTimes(1);
  });

  it('обычные actions проходят через next', () => {
    const store = makeStore();
    store.dispatch({ type: 'ui/favoriteAdded', payload: '1' });
    expect(store.getState().ui.favoriteUserIds).toEqual(['1']);
  });
});

describe('usersSlice', () => {
  it('игнорирует устаревший ответ', () => {
    let state = usersReducer(undefined, usersLoading({ requestId: 'old' }));
    state = usersReducer(state, usersLoading({ requestId: 'new' }));
    state = usersReducer(state, usersLoaded({ requestId: 'old', items: USERS }));
    expect(state.status).toBe('loading');
    expect(state.items).toEqual([]);
    state = usersReducer(state, usersFailed({ requestId: 'old', message: 'x' }));
    expect(state.status).toBe('loading');
  });
});
