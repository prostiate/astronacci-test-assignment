import AirlineSeatReclineNormalIcon from '@mui/icons-material/AirlineSeatReclineNormal';

interface SeatBadgeProps {
  seat: string;
}

/** A single assigned seat rendered as a tactile, embossed boarding tag. */
export function SeatBadge({ seat }: SeatBadgeProps) {
  return (
    <div
      className="flex flex-col items-center justify-center rounded-xl border border-aviation-goldDark bg-aviation-navy px-4 py-3 text-aviation-paper shadow-emboss"
      aria-label={`Seat ${seat}`}
    >
      <AirlineSeatReclineNormalIcon className="text-aviation-gold" fontSize="small" />
      <span className="font-mono text-2xl font-bold tracking-wider">{seat}</span>
    </div>
  );
}
