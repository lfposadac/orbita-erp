# 0005. Inventario como libro de movimientos con bloqueos de fila

**Estado:** aceptada

## Contexto

Dos vendedores pueden confirmar pedidos del mismo producto al mismo tiempo. Si ambos leen "quedan 5" y cada uno vende 5, se vende lo que no existe.

## Decisión

- `products.stock` es un saldo; `stock_movements` es el detalle de cada entrada y salida con motivo, documento y usuario (kardex).
- Ninguna ruta edita el stock directamente: solo pedidos, anulaciones y ajustes con motivo.
- Al confirmar un pedido se bloquean las filas de los productos (`SELECT … FOR UPDATE`, en orden de ID para evitar interbloqueos), se verifica disponibilidad de todas las líneas y se descuenta, todo en una transacción.

## Alternativas

- **Calcular el stock sumando movimientos en cada lectura:** exacto pero lento a medida que crece la historia.
- **Bloqueo optimista con versión:** obliga a reintentar en el cliente; para el volumen de una pyme el bloqueo pesimista es más simple y suficiente.

## Consecuencias

- Sin sobreventa, probado con 10 pedidos concurrentes por 5 unidades.
- Trazabilidad completa de cada unidad.
- Los pedidos del mismo producto se serializan; a la escala objetivo no es un cuello de botella.
