import { QueryClient } from '@tanstack/react-query';

// Single shared client. Mutations don't retry so a duplicate/validation error
// surfaces immediately rather than being re-attempted.
export const queryClient = new QueryClient({
  defaultOptions: {
    mutations: { retry: false },
  },
});
