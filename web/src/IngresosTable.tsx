import type { Loadup } from "./api";

type Props = {
  groups: Loadup[];
  formatDay: (isoDate: string) => string;
  formatMoney: (value: number) => string;
};

export function IngresosTable({ groups, formatDay, formatMoney }: Props) {
  if (groups.length === 0) {
    return (
      <p className="empty">
        Aún no hay grupos de cobro. Cada carga CBV aparece aquí como una fila:
        cantidad de reservas, fecha de cobro y total del grupo.
      </p>
    );
  }

  return (
    <div className="table-wrap">
      <table>
        <thead>
          <tr>
            <th>Número de reservas</th>
            <th>Fecha</th>
            <th className="num">Total pagado</th>
          </tr>
        </thead>
        <tbody>
          {groups.map((row) => (
            <tr key={row.id}>
              <td>{row.reservationCount}</td>
              <td>{formatDay(row.paymentDate)}</td>
              <td className="num">{formatMoney(row.fileTotal)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
