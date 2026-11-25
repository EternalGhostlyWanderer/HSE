import { createSlice } from '@reduxjs/toolkit';

const initialState = {
  items: [],
  status: 'idle',
  error: null,
  requestId: null,
};

const usersSlice = createSlice({
  name: 'users',
  initialState,
  reducers: {
    usersRequested() {},
    usersLoading(state, { payload }) {
      state.status = 'loading';
      state.error = null;
      state.requestId = payload.requestId;
    },
    usersLoaded(state, { payload }) {
      if (payload.requestId !== state.requestId) return;
      state.items = payload.items;
      state.status = 'succeeded';
    },
    usersFailed(state, { payload }) {
      if (payload.requestId !== state.requestId) return;
      state.error = payload.message;
      state.status = 'failed';
    },
  },
});

export const { usersRequested, usersLoading, usersLoaded, usersFailed } = usersSlice.actions;
export default usersSlice.reducer;

export const selectUsers = (state) => state.users.items;
export const selectUsersStatus = (state) => state.users.status;
export const selectUsersError = (state) => state.users.error;
export const selectUserById = (state, userId) => state.users.items.find((u) => u.id === userId);
