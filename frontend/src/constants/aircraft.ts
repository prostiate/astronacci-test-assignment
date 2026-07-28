// Aircraft options shared by the form dropdown and validation schema. Values
// must match the backend seat-layout keys exactly.
export const AIRCRAFT_TYPES = ['ATR', 'Airbus 320', 'Boeing 737 Max'] as const;

export type AircraftType = (typeof AIRCRAFT_TYPES)[number];
