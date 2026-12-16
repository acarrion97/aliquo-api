-- Un visitante solo puede registrar una salida por cada ingreso.
-- Protege frente a confirmaciones concurrentes desde varias garitas.
CREATE UNIQUE INDEX IF NOT EXISTS idx_eventos_salida_registrada_unica
    ON eventos_de_acceso (evento_origen_id)
    WHERE tipo_evento = 'salida' AND resultado = 'registrada';
