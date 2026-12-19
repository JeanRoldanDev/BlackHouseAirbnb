export type InformeRow = {
  id: number;
  year: number;
  reservationCode: string;
  type: string;
  date: string;
  checkoutDate: string;
  amount: number;
  serviceFee: number;
  cleaningFee: number;
  petFee: number;
  gross: number;
  guest: string;
  total: number;
  estado?: string;
};

function moneyOrDash(
  value: number | null | undefined,
  formatMoney: (n: number) => string,
): string {
  if (value == null || Number.isNaN(value)) return "—";
  return formatMoney(value);
}

function serviceFeeLabel(
  value: number | null | undefined,
  formatMoney: (n: number) => string,
): string {
  if (value == null || Number.isNaN(value)) return "—";
  return `-${formatMoney(Math.abs(value))}`;
}

function displayType(type: string): string {
  if (type === "reservation") return "Reserva";
  if (type === "resolution") return "Pago de la resolución";
  return type || "—";
}

function displayGuest(row: InformeRow): string {
  if (row.type !== "resolution") return row.guest;
  return `${row.guest} (pago de solución)`;
}

function stayDays(checkIn: string, checkOut: string): number | null {
  if (!checkOut) return null;
  const [ys, ms, ds] = checkIn.split("-").map(Number);
  const [ye, me, de] = checkOut.split("-").map(Number);
  if (!ys || !ms || !ds || !ye || !me || !de) return null;
  const start = Date.UTC(ys, ms - 1, ds);
  const end = Date.UTC(ye, me - 1, de);
  return Math.round((end - start) / 86_400_000);
}

type Props = {
  rows: InformeRow[];
  formatDay: (isoDate: string) => string;
  formatMoney: (value: number) => string;
};

export function InformesTable({ rows, formatDay, formatMoney }: Props) {
  if (rows.length === 0) {
    return <p className="empty">Aún no hay filas.</p>;
  }

  return (
    <div className="table-wrap">
      <table>
        <thead>
          <tr>
            <th>Fecha</th>
            <th>Fecha de salida</th>
            <th className="num">Días</th>
            <th>Código de reserva</th>
            <th>Tipo</th>
            <th>Estado</th>
            <th>Huésped</th>
            <th className="num">Ingresos brutos</th>
            <th className="num">Tarifa de Airbnb</th>
            <th className="num">Limpieza</th>
            <th className="num">Mascota</th>
            <th className="num">Pago</th>
          </tr>
        </thead>
        <tbody>
          {rows.map((row) => (
            <tr
              key={row.id}
              className={row.type === "resolution" ? "is-resolution" : undefined}
            >
              <td>{formatDay(row.date)}</td>
              <td>{row.checkoutDate ? formatDay(row.checkoutDate) : "—"}</td>
              <td className="num">
                {stayDays(row.date, row.checkoutDate) ?? "—"}
              </td>
              <td>{row.reservationCode}</td>
              <td>{displayType(row.type)}</td>
              <td>{row.estado?.trim() ? row.estado : "—"}</td>
              <td>{displayGuest(row)}</td>
              <td className="num is-pago">{moneyOrDash(row.gross, formatMoney)}</td>
              <td className="num is-service">
                {serviceFeeLabel(row.serviceFee, formatMoney)}
              </td>
              <td className={row.cleaningFee > 0 ? "num is-cleaning" : "num"}>
                {formatMoney(row.cleaningFee)}
              </td>
              <td className={row.petFee > 0 ? "num is-pet" : "num"}>
                {formatMoney(row.petFee)}
              </td>
              <td className="num is-ingreso">{formatMoney(row.amount)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
