import { useMutation } from '@tanstack/react-query';
import { ApiError } from '../api/apiError.ts';
import { checkVouchers, generateVouchers } from '../api/vouchers.ts';
import { getErrorMessage } from '../utils/getErrorMessage.ts';
import type { VoucherFormValues } from '../schemas/voucherForm.ts';

// A voucher batch that has been successfully generated and displayed.
export interface VoucherResult {
  seats: string[];
  values: VoucherFormValues;
}

// Runs the two-step flow as a single mutation:
//   1. POST /api/check — does a batch already exist for this flight + date?
//   2. If not, POST /api/generate and return the seats.
// A pre-existing batch is thrown as an ApiError so it lands in `error`.
async function runGeneration(values: VoucherFormValues): Promise<VoucherResult> {
  const { exists } = await checkVouchers(values.flightNumber, values.flightDate);
  if (exists) {
    throw new ApiError(
      `Vouchers have already been generated for flight ${values.flightNumber} on this date.`,
      409,
    );
  }
  const { seats } = await generateVouchers(values);
  return { seats, values };
}

/**
 * Wraps the check→generate flow in a TanStack Query mutation, which gives us
 * strongly typed `data` / `error` / status flags without hand-rolled state.
 */
export function useVoucherGeneration() {
  const mutation = useMutation<VoucherResult, Error, VoucherFormValues>({
    mutationFn: runGeneration,
  });

  const errorMessage = mutation.error ? getErrorMessage(mutation.error) : null;

  return {
    submit: mutation.mutate,
    reset: mutation.reset,
    loading: mutation.isPending,
    result: mutation.data ?? null,
    error: errorMessage,
    isSuccess: mutation.isSuccess,
  };
}
