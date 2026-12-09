-- Catalogo comercial de planes 2026.
-- Fuente: ALIQUO_Planes_de_Suscripcion_2026.pdf (propuesta comercial de
-- suscripciones, noviembre 2026). Idempotente: se aplica en cada arranque y
-- solo inserta los planes que falten (clave: codigo_plan).
--
-- El PDF fija precio y capacidad de viviendas/garitas; los limites de
-- notificaciones y de QR mensual no estan especificados ahi, por lo que se
-- toman como defaults escalonados por plan y quedan documentados aqui:
--   * QR mensual: 0 en Esencial/Profesional/Integral porque ALIQUO Access es
--     un complemento adicional para esos planes, y 500 en Premium porque el
--     PDF lo marca "Incluido".
--   * Notificaciones: 0 en Esencial (el PDF no incluye recordatorios
--     automaticos), 500 en Profesional, 1000 en Integral y 1500 en Premium.
--
-- El complemento ALIQUO Access ($89/mes, +$39 por garita adicional) se
-- contrata por suscripcion: se registra en suscripciones_complementos con su
-- precio_mensual, por lo que no hay catalogo que sembrar.

INSERT INTO planes_suscripcion (
    nombre, precio, periodo_pago, limite_unidad, limite_garitas,
    limite_mensual_de_qr, limite_notification, estado, codigo_plan
)
SELECT 'Esencial', 39.00, 'mensual', 60, 0, 0, 0, 'activo', 'ESNC'
WHERE NOT EXISTS (
    SELECT 1 FROM planes_suscripcion WHERE codigo_plan = 'ESNC'
);

INSERT INTO planes_suscripcion (
    nombre, precio, periodo_pago, limite_unidad, limite_garitas,
    limite_mensual_de_qr, limite_notification, estado, codigo_plan
)
SELECT 'Profesional', 79.00, 'mensual', 150, 0, 0, 500, 'activo', 'PROF'
WHERE NOT EXISTS (
    SELECT 1 FROM planes_suscripcion WHERE codigo_plan = 'PROF'
);

INSERT INTO planes_suscripcion (
    nombre, precio, periodo_pago, limite_unidad, limite_garitas,
    limite_mensual_de_qr, limite_notification, estado, codigo_plan
)
SELECT 'Integral', 149.00, 'mensual', 350, 0, 0, 1000, 'activo', 'INTR'
WHERE NOT EXISTS (
    SELECT 1 FROM planes_suscripcion WHERE codigo_plan = 'INTR'
);

INSERT INTO planes_suscripcion (
    nombre, precio, periodo_pago, limite_unidad, limite_garitas,
    limite_mensual_de_qr, limite_notification, estado, codigo_plan
)
SELECT 'Premium', 249.00, 'mensual', 350, 1, 500, 1500, 'activo', 'PREM'
WHERE NOT EXISTS (
    SELECT 1 FROM planes_suscripcion WHERE codigo_plan = 'PREM'
);
