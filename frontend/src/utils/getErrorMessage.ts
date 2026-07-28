import { ApiError } from '../api/apiError.ts';

/** Fallback shown when an error carries no useful message. */
const FALLBACK_MESSAGE = 'Something went wrong. Please try again.';

/**
 * Normalizes any thrown value into a user-friendly message. Centralized so
 * every feature surfaces API and unexpected errors the same way.
 */
export function getErrorMessage(error: unknown): string {
  // Only trust ApiError messages (they are crafted for users); anything else
  // may leak internal details, so fall back to a generic message.
  if (error instanceof ApiError) {
    return error.message;
  }
  return FALLBACK_MESSAGE;
}
