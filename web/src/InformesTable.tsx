export type InformeRow = {
  id: number;
  year: number;
  reservationCode: string;
  date: string;
  amount: number;
  serviceFee: number;
  cleaningFee: number;
  petFee: number;
  guest: string;
  total: number;
  /** Airbnb earnings type when present (Pendientes / proximas). */
  transactionType?: string;
  /** Airbnb Estado / Status when present. */
  status?: string;
};

/** Spans multiple years/months for year + month filters. */
export const sampleInformes: InformeRow[] = [
  {
    id: 1,
    year: 2026,
    reservationCode: "HM7K2P9Q1A",
    date: "2026-12-08",
    amount: 480,
    serviceFee: 14.4,
    cleaningFee: 45,
    petFee: 0,
    guest: "Ana Pérez",
    total: 539.4,
  },
  {
    id: 2,
    year: 2026,
    reservationCode: "HM3R8L2M5C",
    date: "2026-12-03",
    amount: 720,
    serviceFee: 21.6,
    cleaningFee: 45,
    petFee: 35,
    guest: "Luis Mora",
    total: 821.6,
  },
  {
    id: 3,
    year: 2026,
    reservationCode: "HM9T4W6X2B",
    date: "2026-11-18",
    amount: 360,
    serviceFee: 10.8,
    cleaningFee: 40,
    petFee: 0,
    guest: "María Sol",
    total: 410.8,
  },
  {
    id: 4,
    year: 2025,
    reservationCode: "HM1N5Y8Z3D",
    date: "2025-10-22",
    amount: 950,
    serviceFee: 28.5,
    cleaningFee: 50,
    petFee: 40,
    guest: "Carlos Vega",
    total: 1068.5,
  },
  {
    id: 5,
    year: 2025,
    reservationCode: "HM6P0Q4R7E",
    date: "2025-09-14",
    amount: 510,
    serviceFee: 15.3,
    cleaningFee: 45,
    petFee: 0,
    guest: "Elena Ruiz",
    total: 570.3,
  },
  {
    id: 6,
    year: 2027,
    reservationCode: "HM2A8B3C9F",
    date: "2027-03-05",
    amount: 640,
    serviceFee: 19.2,
    cleaningFee: 45,
    petFee: 0,
    guest: "Sofía León",
    total: 704.2,
  },
];

type Props = {
  rows: InformeRow[];
  formatDay: (isoDate: string) => string;
  formatMoney: (value: number) => string;
  /** Pendientes: show Airbnb Tipo (Reserva, Ajuste, Impuestos, …). */
  showTransactionType?: boolean;
  /** Pendientes: show Airbnb Estado / Status. */
  showStatus?: boolean;
};

export function InformesTable({
  rows,
  formatDay,
  formatMoney,
  showTransactionType = false,
  showStatus = false,
}: Props) {
  if (rows.length === 0) {
    return <p className="empty">Aún no hay filas de Pagado.</p>;
  }

  return (
    <div className="table-wrap">
      <table>
        <thead>
          <tr>
            <th>Fecha</th>
            {showTransactionType ? <th>Tipo</th> : null}
            {showStatus ? <th>Estado</th> : null}
            <th>Código de reserva</th>
            <th>Huésped</th>
            <th className="num">Monto</th>
            <th className="num">Tarifa de servicio</th>
            <th className="num">Tarifa de limpieza</th>
            <th className="num">Tarifa por mascota</th>
            <th className="num">Total</th>
          </tr>
        </thead>
        <tbody>
          {rows.map((row) => (
            <tr key={row.id}>
              <td>{formatDay(row.date)}</td>
              {showTransactionType ? (
                <td>{row.transactionType || "Reserva"}</td>
              ) : null}
              {showStatus ? <td>{row.status || "—"}</td> : null}
              <td>{row.reservationCode}</td>
              <td>{row.guest}</td>
              <td className="num">{formatMoney(row.amount)}</td>
              <td className="num">{formatMoney(row.serviceFee)}</td>
              <td className="num">{formatMoney(row.cleaningFee)}</td>
              <td className="num">{formatMoney(row.petFee)}</td>
              <td className="num">{formatMoney(row.total)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
