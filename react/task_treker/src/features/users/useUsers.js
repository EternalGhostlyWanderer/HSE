import { useEffect } from 'react';
import { useDispatch, useSelector } from 'react-redux';
import { selectUsers, selectUsersError, selectUsersStatus, usersRequested } from './usersSlice';

export function useUsers() {
  const dispatch = useDispatch();
  const items = useSelector(selectUsers);
  const status = useSelector(selectUsersStatus);
  const error = useSelector(selectUsersError);

  useEffect(() => {
    if (status === 'idle') dispatch(usersRequested());
  }, [status, dispatch]);

  const retry = () => dispatch(usersRequested());
  return { items, status, error, retry };
}
