export type Loadup = {
  id: number;
  uploadedAt: string;
  /** Fecha en que se recibió el cobro del grupo (no fechas de estadía). */
  paymentDate: string;
  fileName: string;
  reservationCount: number;
  fileTotal: number;
};

export type Reserva = {
  id: number;
  loadupId: number;
  startDate: string;
  endDate: string;
  stayDays: number;
  reservationNumber: string;
  amountPaid: number;
};

export type UploadResult = {
  loadup: Loadup;
  reservas: Reserva[];
};

/** Pending (Próximos / Pendientes) row stored in SQLite `proximas`. */
export type Proxima = {
  id: number;
  date: string;
  reservationCode: string;
  guest: string;
  amount: number;
  serviceFee: number;
  cleaningFee: number;
  petFee: number;
  total: number;
  /** Airbnb Tipo: Reserva, Ajuste de resolución, Impuestos de ocupación, … */
  transactionType: string;
  /** Airbnb Estado / Status when present. */
  status: string;
};

export type ProximasUploadResult = {
  count: number;
  skipped: number;
  sheetDataRows: number;
  fileName: string;
  proximas: Proxima[];
};

const sampleLoadups: Loadup[] = [
  {
    id: 1,
    uploadedAt: "2026-12-01T10:00:00-05:00",
    paymentDate: "2026-12-01",
    fileName: "sample-cbv.xlsx",
    reservationCount: 5,
    fileTotal: 1200,
  },
  {
    id: 2,
    uploadedAt: "2026-11-18T14:22:00-05:00",
    paymentDate: "2026-11-18",
    fileName: "cbv-noviembre.xlsx",
    reservationCount: 3,
    fileTotal: 875.5,
  },
  {
    id: 3,
    uploadedAt: "2026-10-05T09:05:00-05:00",
    paymentDate: "2026-10-05",
    fileName: "cbv-octubre.xlsx",
    reservationCount: 8,
    fileTotal: 2140,
  },
];

/** Individual stays kept for mock completeness; Ingresos UI lists loadup groups. */
const sampleReservas: Reserva[] = [
  {
    id: 1,
    loadupId: 1,
    startDate: "2025-11-01",
    endDate: "2025-11-05",
    stayDays: 4,
    reservationNumber: "HMABCD1234",
    amountPaid: 240,
  },
  {
    id: 2,
    loadupId: 1,
    startDate: "2025-11-10",
    endDate: "2025-11-12",
    stayDays: 2,
    reservationNumber: "HMXYZ98765",
    amountPaid: 180,
  },
  {
    id: 3,
    loadupId: 1,
    startDate: "2025-12-01",
    endDate: "2025-12-05",
    stayDays: 4,
    reservationNumber: "HM777AAA11",
    amountPaid: 320,
  },
  {
    id: 4,
    loadupId: 1,
    startDate: "2025-12-15",
    endDate: "2025-12-18",
    stayDays: 3,
    reservationNumber: "HM444BBB22",
    amountPaid: 260,
  },
  {
    id: 5,
    loadupId: 1,
    startDate: "2026-01-03",
    endDate: "2026-01-06",
    stayDays: 3,
    reservationNumber: "HM555CCC33",
    amountPaid: 200,
  },
];

let loadups = [...sampleLoadups];
let reservas = [...sampleReservas];
let nextLoadupId = 4;
let nextReservaId = 6;

export async function fetchLoadups(): Promise<Loadup[]> {
  return [...loadups];
}

export async function fetchReservas(): Promise<Reserva[]> {
  return [...reservas];
}

/** Mock upload: one payment group (loadup) per CBV file. */
export async function uploadCBV(file: File): Promise<UploadResult> {
  await new Promise((r) => setTimeout(r, 450));
  if (!file.name.toLowerCase().endsWith(".xlsx")) {
    throw new Error("se espera un archivo Excel (.xlsx)");
  }
  const count = 2 + Math.floor(Math.random() * 4);
  const total = 400 + Math.round(Math.random() * 900);
  const today = new Date();
  const paymentDate = today.toISOString().slice(0, 10);
  const loadup: Loadup = {
    id: nextLoadupId++,
    uploadedAt: today.toISOString(),
    paymentDate,
    fileName: file.name,
    reservationCount: count,
    fileTotal: total,
  };
  const per = Math.round((total / count) * 100) / 100;
  const newRows: Reserva[] = Array.from({ length: count }, (_, i) => ({
    id: nextReservaId++,
    loadupId: loadup.id,
    startDate: paymentDate,
    endDate: paymentDate,
    stayDays: 2,
    reservationNumber: `HMMOCK${loadup.id}${i + 1}`,
    amountPaid: i === count - 1 ? total - per * (count - 1) : per,
  }));
  loadups = [loadup, ...loadups];
  reservas = [...newRows, ...reservas];
  return { loadup, reservas: newRows };
}

async function readError(res: Response): Promise<string> {
  try {
    const body = (await res.json()) as { error?: string };
    if (body.error) return body.error;
  } catch {
    /* ignore */
  }
  return `Error HTTP ${res.status}`;
}

/** List pending rows from SQLite `proximas` (empty array if API offline). */
export async function fetchProximas(): Promise<Proxima[]> {
  try {
    const res = await fetch("/api/proximas");
    if (!res.ok) throw new Error(await readError(res));
    return (await res.json()) as Proxima[];
  } catch {
    return [];
  }
}

/**
 * Upload Airbnb pending Excel → DELETE all `proximas` + INSERT rows.
 * Never writes loadups/reservas (Carga/Pagado).
 */
export async function uploadProximas(file: File): Promise<ProximasUploadResult> {
  if (!file.name.toLowerCase().endsWith(".xlsx")) {
    throw new Error("se espera un archivo Excel (.xlsx) de Airbnb pending");
  }
  const body = new FormData();
  body.append("file", file);
  const res = await fetch("/api/proximas", { method: "POST", body });
  if (!res.ok) throw new Error(await readError(res));
  return (await res.json()) as ProximasUploadResult;
}
