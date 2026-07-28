import { z } from 'zod';
import { isValid, parseISO } from 'date-fns';
import { AIRCRAFT_TYPES } from '../constants/aircraft.ts';

// Validation schema for the voucher form. A single schema drives both the
// React Hook Form resolver and the inferred TypeScript type.
export const voucherFormSchema = z.object({
  crewName: z.string().trim().min(1, 'Crew name is required.'),
  crewId: z.string().trim().min(1, 'Crew ID is required.'),
  flightNumber: z
    .string()
    .trim()
    .min(1, 'Flight number is required.')
    .regex(/^[A-Za-z0-9]+$/, 'Flight number may only contain letters and numbers (e.g. GA102).'),
  // The native date input provides an ISO (YYYY-MM-DD) string.
  flightDate: z
    .string()
    .min(1, 'Flight date is required.')
    .refine((value) => isValid(parseISO(value)), 'Please choose a valid date.'),
  aircraft: z.enum(AIRCRAFT_TYPES, {
    errorMap: () => ({ message: 'Please select an aircraft type.' }),
  }),
});

export type VoucherFormValues = z.infer<typeof voucherFormSchema>;
