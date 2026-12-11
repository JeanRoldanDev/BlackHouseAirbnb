import type { InformeRow } from "./InformesTable";

/**
 * Column reference from project `testdata/sample-cbv.xlsx` headers:
 *   Código de confirmación, Fecha de inicio, Fecha de salida, Noches,
 *   Valor pagado por el huésped, Huésped
 * Plus optional fee/total aliases common in Airbnb CSV exports.
 */

function normalizeHeader(s: string): string {
  return s
    .trim()
    .toLowerCase()
    .normalize("NFD")
    .replace(/\p{M}/gu, "")
    .replace(/\s+/g, " ");
}

function parseCsv(text: string): string[][] {
  const rows: string[][] = [];
  let row: string[] = [];
  let cell = "";
  let inQuotes = false;
  const input = text.replace(/^\uFEFF/, "");

  for (let i = 0; i < input.length; i++) {
    const ch = input[i];
    const next = input[i + 1];
    if (inQuotes) {
      if (ch === '"' && next === '"') {
        cell += '"';
        i++;
      } else if (ch === '"') {
        inQuotes = false;
      } else {
        cell += ch;
      }
      continue;
    }
    if (ch === '"') {
      inQuotes = true;
      continue;
    }
    if (ch === ",") {
      row.push(cell);
      cell = "";
      continue;
    }
    if (ch === "\n" || ch === "\r") {
      if (ch === "\r" && next === "\n") i++;
      row.push(cell);
      cell = "";
      if (row.some((c) => c.trim() !== "")) rows.push(row);
      row = [];
      continue;
    }
    cell += ch;
  }
  row.push(cell);
  if (row.some((c) => c.trim() !== "")) rows.push(row);
  return rows;
}

function parseAmount(raw: string): number {
  let s = raw.trim().replace(/\$/g, "").replace(/USD/gi, "").replace(/EUR/gi, "").replace(/€/g, "").trim();
  if (s.includes(",") && s.includes(".")) {
    if (s.lastIndexOf(",") > s.lastIndexOf(".")) {
      s = s.replace(/\./g, "").replace(",", ".");
    } else {
      s = s.replace(/,/g, "");
    }
  } else if (s.includes(",")) {
    const parts = s.split(",");
    if (parts.length === 2 && parts[1]!.length <= 2) s = s.replace(",", ".");
    else s = s.replace(/,/g, "");
  }
  const n = Number.parseFloat(s);
  return Number.isFinite(n) ? n : 0;
}

function parseDate(raw: string): string | null {
  const s = raw.trim();
  if (!s) return null;
  const iso = /^(\d{4})-(\d{2})-(\d{2})/.exec(s);
  if (iso) return `${iso[1]}-${iso[2]}-${iso[3]}`;
  const dmy = /^(\d{1,2})[\/\-](\d{1,2})[\/\-](\d{4})$/.exec(s);
  if (dmy) {
    const d = dmy[1]!.padStart(2, "0");
    const m = dmy[2]!.padStart(2, "0");
    return `${dmy[3]}-${m}-${d}`;
  }
  const t = Date.parse(s);
  if (!Number.isNaN(t)) return new Date(t).toISOString().slice(0, 10);
  return null;
}

function findCol(headers: string[], aliases: string[]): number {
  const normalized = headers.map(normalizeHeader);
  const wanted = aliases.map(normalizeHeader);
  for (let i = 0; i < normalized.length; i++) {
    if (wanted.includes(normalized[i]!)) return i;
  }
  return -1;
}

function cell(row: string[], idx: number): string {
  if (idx < 0 || idx >= row.length) return "";
  return (row[idx] ?? "").trim();
}

export function parseCbvCsv(text: string): InformeRow[] {
  const grid = parseCsv(text);
  if (grid.length < 2) {
    throw new Error("El CSV no tiene filas de datos");
  }

  let headerIdx = -1;
  let codeI = -1;
  let dateI = -1;
  let guestI = -1;
  let amountI = -1;
  let serviceI = -1;
  let cleaningI = -1;
  let petI = -1;
  let totalI = -1;

  for (let i = 0; i < Math.min(grid.length, 5); i++) {
    const headers = grid[i]!;
    const c = findCol(headers, [
      "código de confirmación",
      "codigo de confirmacion",
      "número de reserva",
      "numero de reserva",
      "confirmation code",
      "reservation number",
    ]);
    const d = findCol(headers, [
      "fecha de inicio",
      "fecha de entrada",
      "fecha",
      "start date",
      "check-in",
      "check in",
    ]);
    const a = findCol(headers, [
      "valor pagado por el huésped",
      "valor pagado por el huesped",
      "valor pagado",
      "monto",
      "amount",
      "ganancias",
      "gross earnings",
    ]);
    if (c >= 0 && d >= 0 && a >= 0) {
      headerIdx = i;
      codeI = c;
      dateI = d;
      amountI = a;
      guestI = findCol(headers, ["huésped", "huesped", "guest", "nombre del huésped"]);
      serviceI = findCol(headers, [
        "tarifa de servicio",
        "service fee",
        "comisión",
        "host fee",
      ]);
      cleaningI = findCol(headers, [
        "tarifa de limpieza",
        "cleaning fee",
        "limpieza",
      ]);
      petI = findCol(headers, [
        "tarifa por mascota",
        "pet fee",
        "mascota",
      ]);
      totalI = findCol(headers, ["total", "total pagado", "paid out"]);
      break;
    }
  }

  if (headerIdx < 0) {
    throw new Error(
      "No se reconocieron columnas CBV (código, fecha de inicio, valor pagado)",
    );
  }

  const out: InformeRow[] = [];
  let id = 1;
  for (let i = headerIdx + 1; i < grid.length; i++) {
    const row = grid[i]!;
    const code = cell(row, codeI);
    const date = parseDate(cell(row, dateI));
    if (!code && !date) continue;
    if (!code || !date) continue;

    const amount = parseAmount(cell(row, amountI));
    const serviceFee = serviceI >= 0 ? parseAmount(cell(row, serviceI)) : 0;
    const cleaningFee = cleaningI >= 0 ? parseAmount(cell(row, cleaningI)) : 0;
    const petFee = petI >= 0 ? parseAmount(cell(row, petI)) : 0;
    const total =
      totalI >= 0
        ? parseAmount(cell(row, totalI))
        : amount + serviceFee + cleaningFee + petFee;

    out.push({
      id: id++,
      year: Number(date.slice(0, 4)),
      reservationCode: code,
      date,
      amount,
      serviceFee,
      cleaningFee,
      petFee,
      guest: guestI >= 0 ? cell(row, guestI) || "—" : "—",
      total,
    });
  }

  if (out.length === 0) {
    throw new Error("No se encontraron reservas en el CSV");
  }
  return out;
}
