import type { Carga } from "./api";

type Props = {
  groups: Carga[];
  formatDay: (isoDate: string) => string;
  formatMoney: (value: number) => string;
};

export function IngresosTable({ groups, formatDay, formatMoney }: Props) {
  if (groups.length === 0) {
    return (
      <p className="empty">
        Aún no hay cargas. Sube un CSV para registrar reservas nuevas, la fecha
        de hoy y el total.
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
              <td>{row.numeroReservas}</td>
              <td>{formatDay(row.fecha)}</td>
              <td className="num">{formatMoney(row.total)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
