export type Carga = {
  id: number;
  numeroReservas: number;
  fecha: string;
  total: number;
};

export type Transaccion = {
  id: number;
  cargaId: number;
  codigoReserva: string;
  type: string;
  fechaInicio: string;
  fechaSalida: string;
  noches: number;
  valorPagado: number;
  tarifaServicio: number;
  tarifaLimpieza: number;
  tarifaMascota: number;
  ingresosBrutos: number;
  huesped: string;
  total: number;
  estado?: string;
};

export type UploadResult = {
  carga: Carga;
  transacciones: Transaccion[];
  omitidas: number;
};

export type ProximosUploadResult = {
  proximos: Transaccion[];
  omitidas: number;
  skipped: number;
  sheetDataRows: number;
};

async function readError(res: Response): Promise<string> {
  try {
    const body = (await res.json()) as { error?: string };
    if (body.error) return body.error;
  } catch {
    /* response was not JSON */
  }
  return `Error del servidor (${res.status})`;
}

export async function fetchCargas(): Promise<Carga[]> {
  const res = await fetch("/api/cargas");
  if (!res.ok) throw new Error(await readError(res));
  const data = (await res.json()) as Carga[] | null;
  return data ?? [];
}

export async function fetchTransacciones(): Promise<Transaccion[]> {
  const res = await fetch("/api/transacciones");
  if (!res.ok) throw new Error(await readError(res));
  const data = (await res.json()) as Transaccion[] | null;
  return data ?? [];
}

export async function fetchProximos(): Promise<Transaccion[]> {
  const res = await fetch("/api/proximos");
  if (!res.ok) throw new Error(await readError(res));
  const data = (await res.json()) as Transaccion[] | null;
  return data ?? [];
}

export async function uploadProximosCSV(
  file: File,
): Promise<ProximosUploadResult> {
  const body = new FormData();
  body.append("file", file);
  const res = await fetch("/api/proximos", { method: "POST", body });
  if (!res.ok) throw new Error(await readError(res));
  return (await res.json()) as ProximosUploadResult;
}

export async function uploadCSV(file: File): Promise<UploadResult> {
  const body = new FormData();
  body.append("file", file);
  const res = await fetch("/api/cargas", { method: "POST", body });
  if (!res.ok) throw new Error(await readError(res));
  return (await res.json()) as UploadResult;
}
