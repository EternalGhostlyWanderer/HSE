import { API_URL } from '../../config';
import { usersFailed, usersLoaded, usersLoading, usersRequested } from './usersSlice';

export async function loadUsers(dispatch) {
  const requestId = crypto.randomUUID();
  dispatch(usersLoading({ requestId }));
  try {
    const res = await fetch(`${API_URL}users`);
    if (!res.ok) throw new Error(`HTTP ${res.status}`);
    const items = await res.json();
    dispatch(usersLoaded({ requestId, items }));
  } catch (error) {
    const message = error instanceof TypeError ? 'сервер недоступен' : error instanceof Error ? error.message : String(error);
    dispatch(usersFailed({ requestId, message }));
  }
}

export const usersMiddleware = (api) => (next) => (action) => {
  const result = next(action);
  if (usersRequested.match(action) && api.getState().users.status !== 'loading') {
    void loadUsers(api.dispatch);
  }
  return result;
};
