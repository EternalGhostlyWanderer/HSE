import { createApi, fetchBaseQuery } from '@reduxjs/toolkit/query/react';
import { API_URL } from '../../config';

export const STATUSES = ['todo', 'doing', 'done'];
export const STATUS_LABELS = { todo: 'К выполнению', doing: 'В работе', done: 'Готово' };

const listTags = (items = []) => [
  { type: 'Task', id: 'LIST' },
  ...items.map(({ id }) => ({ type: 'Task', id })),
];

const itemAndList = (_result, error, arg) => {
  const id = typeof arg === 'object' ? arg.id : arg;
  return error ? [] : [
    { type: 'Task', id },
    { type: 'Task', id: 'LIST' },
  ];
};

export const tasksApi = createApi({
  reducerPath: 'tasksApi',
  baseQuery: fetchBaseQuery({ baseUrl: API_URL }),
  tagTypes: ['Task'],
  endpoints: (build) => ({
    getTasks: build.query({
      query: ({ userId, status }) => ({
        url: 'tasks',
        params: status ? { userId, status } : { userId },
      }),
      providesTags: (items) => listTags(items),
    }),
    getTask: build.query({
      query: (id) => `tasks/${id}`,
      providesTags: (_result, _error, id) => [{ type: 'Task', id }],
    }),
    addTask: build.mutation({
      query: (task) => ({
        url: 'tasks',
        method: 'POST',
        body: task,
      }),
      invalidatesTags: (_result, error) => (error ? [] : [{ type: 'Task', id: 'LIST' }]),
    }),
    updateTask: build.mutation({
      query: ({ id, ...patch }) => ({ url: `tasks/${id}`, method: 'PATCH', body: patch }),
      async onQueryStarted({ id, ...patch }, { dispatch, queryFulfilled }) {
        const undo = dispatch(
          tasksApi.util.updateQueryData('getTask', id, (draft) => {
            Object.assign(draft, patch);
          }),
        );
        try {
          await queryFulfilled;
        } catch {
          undo.undo();
        }
      },
      invalidatesTags: itemAndList,
    }),
    deleteTask: build.mutation({
      query: (id) => ({ url: `tasks/${id}`, method: 'DELETE' }),
      invalidatesTags: itemAndList,
    }),
  }),
});

export const {
  useGetTasksQuery,
  useGetTaskQuery,
  useAddTaskMutation,
  useUpdateTaskMutation,
  useDeleteTaskMutation,
} = tasksApi;

export const errorMessage = (error) => {
  if (!error) return '';
  if (error.status === 'FETCH_ERROR') return 'Сервер недоступен. Проверьте, что API запущен.';
  if (typeof error.status === 'number') return error.data?.message ?? `Ошибка сервера: HTTP ${error.status}`;
  return error.error ?? error.message ?? 'Неизвестная ошибка';
};
