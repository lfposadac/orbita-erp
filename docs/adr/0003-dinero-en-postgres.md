# 0003. Importes calculados con `numeric` en PostgreSQL

**Estado:** aceptada

## Contexto

Los errores de redondeo en facturas son inaceptables. `float64` no representa exactamente 0,1 y acumula error en sumas.

## Decisión

- Precios, cantidades y totales se guardan en `numeric(14,2)`.
- El subtotal y el IVA de cada línea son **columnas generadas** en PostgreSQL con redondeo a 2 decimales por línea; los totales del documento son la suma de líneas, recalculada en la misma transacción.
- El cliente nunca envía totales. La API los devuelve como números JSON para mostrarlos; el frontend calcula una vista previa con el mismo redondeo, pero la base es la fuente de verdad.

## Alternativas

- **Enteros en centavos en Go:** exacto, pero las cantidades fraccionarias (2,5 metros) y los porcentajes complican la aritmética y cada consulta de reporte.
- **Librería decimal en Go** (shopspring/decimal): exacta, pero duplicaría la lógica que PostgreSQL ya resuelve y añade una dependencia.

## Consecuencias

- Una sola implementación del cálculo, imposible de saltarse desde la API.
- Los reportes suman `numeric` en SQL sin pérdida.
- Los valores viajan como `float64` en JSON; para montos de hasta 10^12 con 2 decimales la representación es suficiente para mostrar, y nunca se usan para recalcular.
