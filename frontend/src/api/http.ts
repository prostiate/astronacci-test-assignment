import { ApiError } from './apiError.ts';

// Reusable HTTP transport. A single `request` core handles fetching, JSON
// parsing, and error normalization; the `http` helpers expose one thin wrapper
// per method. Adding or changing a method never touches existing call sites.

type Method = 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE';

interface RequestOptions {
  /** JSON-serializable request body (omitted for GET/DELETE). */
  body?: unknown;
  /** Optional abort signal for cancellation. */
  signal?: AbortSignal;
}

interface ErrorBody {
  error?: string;
}

async function request<T>(method: Method, path: string, options: RequestOptions = {}): Promise<T> {
  const hasBody = options.body !== undefined;

  let response: Response;
  try {
    response = await fetch(path, {
      method,
      headers: hasBody ? { 'Content-Type': 'application/json' } : undefined,
      body: hasBody ? JSON.stringify(options.body) : undefined,
      signal: options.signal,
    });
  } catch {
    throw new ApiError('Could not reach the server. Please check your connection.', 0);
  }

  const data: unknown = await response.json().catch(() => null);

  if (!response.ok) {
    const message =
      data && typeof (data as ErrorBody).error === 'string'
        ? (data as ErrorBody).error
        : 'Something went wrong. Please try again.';
    throw new ApiError(message as string, response.status);
  }

  return data as T;
}

/** Method-specific helpers built on the shared `request` core. */
export const http = {
  get: <T>(path: string, options?: Omit<RequestOptions, 'body'>) =>
    request<T>('GET', path, options),
  post: <T>(path: string, body?: unknown, options?: Omit<RequestOptions, 'body'>) =>
    request<T>('POST', path, { ...options, body }),
  put: <T>(path: string, body?: unknown, options?: Omit<RequestOptions, 'body'>) =>
    request<T>('PUT', path, { ...options, body }),
  patch: <T>(path: string, body?: unknown, options?: Omit<RequestOptions, 'body'>) =>
    request<T>('PATCH', path, { ...options, body }),
  del: <T>(path: string, options?: Omit<RequestOptions, 'body'>) =>
    request<T>('DELETE', path, options),
};
