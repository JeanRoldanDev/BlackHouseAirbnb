# Airbnb pending vs Carga CBV columns

## Pending (`testdata/airbnb-pending.xlsx`) → table `proximas`

| Column | Maps to |
|--------|---------|
| Código de confirmación | `reservation_code` |
| Fecha | `date` |
| Huésped | `guest` |
| Monto | `amount` |
| Tarifa de servicio | `service_fee` |
| Tarifa de limpieza | `cleaning_fee` |
| Tarifa por mascota | `pet_fee` |
| Total | `total` |
| Tipo | `transaction_type` (Reserva, Ajuste de resolución, Impuestos de ocupación, …) |
| Estado | `status` (Confirmada, Pendiente, Cancelada, …) — stored, not used as a filter |
| Anuncio | ignored (context only) |

All Airbnb earnings **types** in the pending export are imported (not only Reserva).
Rows without confirmation code (e.g. some tax lines) keep code `—`.
Empty **Monto** falls back to **Total / Paid out**. Unparseable/summary rows are soft-skipped (file does not abort).

Upload behavior: **DELETE all** `proximas`, then **INSERT** file rows. Never writes `loadups` / `reservas`.

## Carga CBV (`testdata/sample-cbv.xlsx`) → `loadups` + `reservas`

| Column | Maps to |
|--------|---------|
| Código de confirmación | `reservation_number` |
| Fecha de inicio | `start_date` |
| Fecha de salida | `end_date` |
| Noches | `stay_days` (or derive end) |
| Valor pagado por el huésped | `amount_paid` |
| Huésped | not stored in `reservas` today |

Upload behavior: **append** one `loadup` + immutable `reservas`.

## Diff summary

- Pending is fee-breakdown / Pendientes UI shaped; CBV is stay-length + guest payment for paid groups.
- Pending requires code + date + amount (guest/fees optional); CBV requires code + start + amount + (end **or** nights).
- Pending replaces `proximas`; CBV never touches `proximas`.
