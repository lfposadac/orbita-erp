# 0013. Compras: proveedor como contacto y costo promedio ponderado

**Estado:** aceptada

## Contexto

El módulo de compras necesita saber a quién se le compra y con qué costo queda el inventario después de cada recepción. Las pymes a las que apunta Órbita compran y venden a menudo a las mismas empresas, y el reporte de rentabilidad usa `products.cost`.

## Decisión

- **El proveedor es un contacto.** `purchase_orders.supplier_id` apunta a `contacts`; no hay tabla de proveedores. Una empresa puede ser cliente y proveedor a la vez, con un solo NIT, un solo historial y la misma exportación de datos personales. La etiqueta `proveedor` sirve para filtrarlos.
- **Las líneas siempre tienen producto.** Una orden de compra existe para mover inventario; los servicios o gastos sin producto quedan fuera hasta que haya un módulo de gastos.
- **Recibir es la única forma de sumar stock desde una compra.** `inventory.ReceiveStock` bloquea el producto (`FOR UPDATE`, en orden de ID como en [0005](0005-inventario-con-bloqueos.md)), suma la cantidad, registra el movimiento con el número de la orden y recalcula el costo.
- **Costo promedio ponderado:** `(stock × costo + recibido × costo_unitario) / (stock + recibido)`, redondeado a 2 decimales. Si el stock era cero o negativo, el costo pasa a ser el de la compra. Los productos sin control de stock toman el costo de la última compra.
- **Estados:** borrador → enviada → recibida parcial → recibida, y anulada solo mientras no haya llegado nada. Solo el borrador se edita. Lo recibido no se deshace anulando: se corrige con un ajuste de inventario con motivo, que queda en el kardex.

## Alternativas

- **Tabla de proveedores aparte:** duplica empresas que también son clientes y su NIT, correos y teléfonos.
- **Último costo o PEPS:** el último costo hace saltar la rentabilidad con cada compra; PEPS exige guardar capas de costo por lote, demasiado para el alcance actual. El promedio ponderado es el método más usado por las pymes colombianas y el que acepta la norma contable para inventarios.

## Consecuencias

- Los selectores de proveedor muestran todos los contactos.
- El costo de los productos ya no depende de editarlo a mano: cambia solo con las compras recibidas (editarlo sigue siendo posible).
- Una devolución a proveedor necesitará su propio documento; hoy se registra como ajuste.
