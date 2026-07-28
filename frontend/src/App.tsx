import Alert from '@mui/material/Alert';
import Container from '@mui/material/Container';
import FlightIcon from '@mui/icons-material/Flight';

import { VoucherForm } from './components/VoucherForm.tsx';
import { BoardingPass } from './components/BoardingPass.tsx';
import { useVoucherGeneration } from './hooks/useVoucherGeneration.ts';

/** Root screen: header, the entry form, and the success/error result area. */
export function App() {
  const { loading, isSuccess, result, error, submit, reset } = useVoucherGeneration();

  return (
    <Container maxWidth="sm" className="py-8">
      <header className="mb-6 flex items-center gap-3">
        <div className="flex h-12 w-12 items-center justify-center rounded-full bg-aviation-navy shadow-emboss">
          <FlightIcon className="text-aviation-gold" />
        </div>
        <div>
          <h1 className="m-0 text-2xl font-bold text-aviation-navy">SkyVoucher</h1>
          <p className="m-0 text-sm text-aviation-sky">Airline Voucher Seat Assignment</p>
        </div>
      </header>

      <div className="rounded-2xl border border-aviation-paperEdge bg-aviation-paper p-6 shadow-pass">
        <p className="mb-4 mt-0 text-sm text-slate-600">
          Enter the flight and crew details below to draw <strong>3 random seats</strong> for the
          voucher winners.
        </p>

        <VoucherForm onSubmit={submit} loading={loading} />

        {error && (
          <Alert severity="error" className="mt-4" data-testid="error-message">
            {error}
          </Alert>
        )}
      </div>

      {isSuccess && result && (
        <div className="mt-6">
          <BoardingPass result={result} onReset={reset} />
        </div>
      )}
    </Container>
  );
}
