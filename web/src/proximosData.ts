import type { InformeRow } from "./InformesTable";

/**
 * Próximos: stays that already happened but Airbnb has not paid yet
 * (not future stays). Dates are before “today” in this project (2026-12-11).
 */
export const sampleProximos: InformeRow[] = [
  {
    id: 101,
    year: 2026,
    reservationCode: "HMPEND01A",
    date: "2026-12-05",
    amount: 420,
    serviceFee: 12.6,
    cleaningFee: 45,
    petFee: 0,
    guest: "Diego Castro",
    total: 477.6,
  },
  {
    id: 102,
    year: 2026,
    reservationCode: "HMPEND02B",
    date: "2026-12-02",
    amount: 680,
    serviceFee: 20.4,
    cleaningFee: 45,
    petFee: 35,
    guest: "Valeria Núñez",
    total: 780.4,
  },
  {
    id: 103,
    year: 2026,
    reservationCode: "HMPEND03C",
    date: "2026-11-28",
    amount: 310,
    serviceFee: 9.3,
    cleaningFee: 40,
    petFee: 0,
    guest: "Andrés Paredes",
    total: 359.3,
  },
  {
    id: 104,
    year: 2026,
    reservationCode: "HMPEND04D",
    date: "2026-11-15",
    amount: 890,
    serviceFee: 26.7,
    cleaningFee: 50,
    petFee: 40,
    guest: "Camila Ortiz",
    total: 1006.7,
  },
];
