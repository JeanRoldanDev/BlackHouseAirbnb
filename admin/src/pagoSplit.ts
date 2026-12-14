import type { Transaccion } from "./api";

/** Local calendar day as YYYY-MM-DD. */
export function todayISO(now = new Date()): string {
  const y = now.getFullYear();
  const m = String(now.getMonth() + 1).padStart(2, "0");
  const d = String(now.getDate()).padStart(2, "0");
  return `${y}-${m}-${d}`;
}

/**
 * Checkout date. Uses fecha de salida when the CSV had one.
 * Otherwise start + nights. Missing both means the stay is not closed.
 */
export function stayEndDate(row: Transaccion): string | null {
  if (/^\d{4}-\d{2}-\d{2}/.test(row.fechaSalida)) {
    return row.fechaSalida.slice(0, 10);
  }
  if (row.noches > 0 && /^\d{4}-\d{2}-\d{2}/.test(row.fechaInicio)) {
    const [y, m, d] = row.fechaInicio.slice(0, 10).split("-").map(Number);
    const end = new Date(Date.UTC(y!, m! - 1, d!));
    end.setUTCDate(end.getUTCDate() + row.noches);
    return end.toISOString().slice(0, 10);
  }
  return null;
}

/**
 * Pagado: the stay has already ended (checkout on or before today).
 * Próximos: checkout is still in the future, or there is no checkout date.
 * A row is in exactly one of the two sets.
 */
export function isPagado(row: Transaccion, today = todayISO()): boolean {
  const end = stayEndDate(row);
  return end !== null && end <= today;
}
