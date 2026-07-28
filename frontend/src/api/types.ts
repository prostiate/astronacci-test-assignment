// Shape of every API response and error body, kept separate from the request
// logic so the contract is easy to find and extend.

/** Response for POST /api/check. */
export interface CheckResponse {
  exists: boolean;
}

/** Response for POST /api/generate. */
export interface GenerateResponse {
  success: boolean;
  seats: string[];
}

/** Consistent JSON error body returned by the backend. */
export interface ErrorResponse {
  error: string;
}
