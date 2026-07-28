import { format, parseISO } from 'date-fns';
import Button from '@mui/material/Button';
import ReplayIcon from '@mui/icons-material/Replay';
import FlightTakeoffIcon from '@mui/icons-material/FlightTakeoff';

import type { VoucherResult } from '../hooks/useVoucherGeneration.ts';
import { SeatBadge } from './SeatBadge.tsx';

interface BoardingPassProps {
  result: VoucherResult;
  onReset: () => void;
}

// One labelled detail row on the boarding pass stub.
function Detail({ label, value }: { label: string; value: string }) {
  return (
    <div className="flex flex-col">
      <span className="text-[11px] uppercase tracking-widest text-aviation-sky">{label}</span>
      <span className="font-mono text-base font-semibold text-aviation-navy">{value}</span>
    </div>
  );
}

/** Success view: a boarding-pass styled card showing the 3 assigned seats. */
export function BoardingPass({ result, onReset }: BoardingPassProps) {
  const { seats, values } = result;
  // The form stores an ISO date; display it in the DD-MM-YYYY format.
  const displayDate = format(parseISO(values.flightDate), 'dd-MM-yyyy');

  return (
    <div
      className="overflow-hidden rounded-2xl bg-aviation-paper shadow-pass"
      data-testid="boarding-pass"
    >
      <div className="flex items-center gap-2 bg-aviation-navy px-6 py-4 text-aviation-paper">
        <FlightTakeoffIcon className="text-aviation-gold" />
        <div>
          <p className="m-0 text-sm uppercase tracking-[0.2em] text-aviation-gold">
            Voucher Winners
          </p>
          <p className="m-0 text-lg font-bold">Seats Assigned Successfully</p>
        </div>
      </div>

      <div className="grid grid-cols-2 gap-4 px-6 py-5">
        <Detail label="Crew Name" value={values.crewName} />
        <Detail label="Crew ID" value={values.crewId} />
        <Detail label="Flight" value={values.flightNumber} />
        <Detail label="Date" value={displayDate} />
        <Detail label="Aircraft" value={values.aircraft} />
      </div>

      <div className="ticket-perforation mx-6 h-[6px] text-aviation-paperEdge" />

      <div className="px-6 py-5">
        <p className="mb-3 mt-0 text-[11px] uppercase tracking-widest text-aviation-sky">
          Assigned Seats
        </p>
        <div className="grid grid-cols-3 gap-3" data-testid="assigned-seats">
          {seats.map((seat) => (
            <SeatBadge key={seat} seat={seat} />
          ))}
        </div>
      </div>

      <div className="px-6 pb-6">
        <Button
          onClick={onReset}
          variant="outlined"
          color="primary"
          fullWidth
          startIcon={<ReplayIcon />}
        >
          Generate for Another Flight
        </Button>
      </div>
    </div>
  );
}
