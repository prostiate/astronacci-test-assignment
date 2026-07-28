import { Controller, useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { format, isValid, parseISO } from 'date-fns';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import MenuItem from '@mui/material/MenuItem';
import TextField from '@mui/material/TextField';
import { DatePicker } from '@mui/x-date-pickers/DatePicker';
import ConfirmationNumberIcon from '@mui/icons-material/ConfirmationNumber';

import { AIRCRAFT_TYPES } from '../constants/aircraft.ts';
import { voucherFormSchema, type VoucherFormValues } from '../schemas/voucherForm.ts';

interface VoucherFormProps {
  onSubmit: (values: VoucherFormValues) => void;
  loading: boolean;
}

const DEFAULT_VALUES: VoucherFormValues = {
  crewName: '',
  crewId: '',
  flightNumber: '',
  flightDate: '',
  aircraft: 'ATR',
};

/** Data-entry form for a crew member to request a voucher batch. */
export function VoucherForm({ onSubmit, loading }: VoucherFormProps) {
  const {
    register,
    handleSubmit,
    control,
    formState: { errors },
  } = useForm<VoucherFormValues>({
    resolver: zodResolver(voucherFormSchema),
    defaultValues: DEFAULT_VALUES,
    mode: 'onTouched',
  });

  return (
    <Box
      component="form"
      onSubmit={handleSubmit(onSubmit)}
      noValidate
      className="flex flex-col gap-4"
    >
      <TextField
        label="Crew Name"
        placeholder="e.g. Sarah Johnson"
        {...register('crewName')}
        error={Boolean(errors.crewName)}
        helperText={errors.crewName?.message ?? ' '}
      />

      <TextField
        label="Crew ID"
        placeholder="e.g. 98123"
        {...register('crewId')}
        error={Boolean(errors.crewId)}
        helperText={errors.crewId?.message ?? ' '}
      />

      <TextField
        label="Flight Number"
        placeholder="e.g. GA102"
        {...register('flightNumber')}
        error={Boolean(errors.flightNumber)}
        helperText={errors.flightNumber?.message ?? ' '}
      />

      {/* The form stores an ISO string; the DatePicker works with Date objects,
          so we convert at the Controller boundary. */}
      <Controller
        name="flightDate"
        control={control}
        render={({ field }) => (
          <DatePicker
            label="Flight Date"
            format="dd-MM-yyyy"
            value={field.value ? parseISO(field.value) : null}
            inputRef={field.ref}
            onChange={(date) =>
              field.onChange(date && isValid(date) ? format(date, 'yyyy-MM-dd') : '')
            }
            slotProps={{
              textField: {
                onBlur: field.onBlur,
                error: Boolean(errors.flightDate),
                helperText: errors.flightDate?.message ?? 'Choose the flight departure date.',
              },
            }}
          />
        )}
      />

      {/* Controller is used because MUI's Select needs a controlled value. */}
      <Controller
        name="aircraft"
        control={control}
        render={({ field }) => (
          <TextField
            select
            label="Aircraft Type"
            {...field}
            error={Boolean(errors.aircraft)}
            helperText={errors.aircraft?.message ?? ' '}
          >
            {AIRCRAFT_TYPES.map((type) => (
              <MenuItem key={type} value={type}>
                {type}
              </MenuItem>
            ))}
          </TextField>
        )}
      />

      <Button
        type="submit"
        color="secondary"
        variant="contained"
        size="large"
        disabled={loading}
        startIcon={<ConfirmationNumberIcon />}
        className="mt-2 py-3 text-lg"
      >
        {loading ? 'Generating…' : 'Generate Vouchers'}
      </Button>
    </Box>
  );
}
