import { http } from './http.ts';
import type { CheckResponse, GenerateResponse } from './types.ts';
import type { VoucherFormValues } from '../schemas/voucherForm.ts';

// Voucher API endpoints. Transport (http, ApiError) lives in ./http and
// response shapes in ./types, so this file is only the endpoint contract.

export function checkVouchers(flightNumber: string, date: string): Promise<CheckResponse> {
  return http.post<CheckResponse>('/api/check', { flightNumber, date });
}

export function generateVouchers(values: VoucherFormValues): Promise<GenerateResponse> {
  return http.post<GenerateResponse>('/api/generate', {
    name: values.crewName,
    id: values.crewId,
    flightNumber: values.flightNumber,
    date: values.flightDate,
    aircraft: values.aircraft,
  });
}
