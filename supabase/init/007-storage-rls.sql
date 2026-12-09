-- 008: Supabase Storage (bucket "adjuntos") --
--
-- storage.objects y storage.buckets se crean con RLS activo y sin
-- politicas, y storage-api conecta como supabase_storage_admin, un rol
-- sin BYPASSRLS. Resultado: toda subida/lectura de ficheros falla con
-- "new row violates row-level security policy" o "Bucket not found".
-- Se otorga BYPASSRLS al rol de servicio: la autorizacion de ficheros
-- la hace la propia API de Storage a partir del JWT.

DO $$
BEGIN
    EXECUTE 'ALTER ROLE supabase_storage_admin BYPASSRLS';
EXCEPTION
    -- Rol inexistente (despliegue sin Storage) o privilegio insuficiente:
    -- no debe romper el arranque del stack.
    WHEN undefined_object OR insufficient_privilege THEN
        RAISE NOTICE '008-storage: no se pudo otorgar BYPASSRLS a supabase_storage_admin';
END $$;

-- Politicas para los roles que hablan con la API de Storage via Kong
-- (el SDK del front envia el access token; el rol de servicio usa la
-- service key). Idempotentes: se recrean en cada arranque.
DO $$
DECLARE
    r TEXT;
BEGIN
    FOREACH r IN ARRAY ARRAY['anon', 'authenticated', 'service_role'] LOOP
        EXECUTE format(
            'DROP POLICY IF EXISTS "%s all" ON storage.objects', r);
        EXECUTE format(
            'CREATE POLICY "%s all" ON storage.objects FOR ALL TO %s USING (true) WITH CHECK (true)',
            r, r);
        EXECUTE format(
            'DROP POLICY IF EXISTS "%s all" ON storage.buckets', r);
        EXECUTE format(
            'CREATE POLICY "%s all" ON storage.buckets FOR ALL TO %s USING (true) WITH CHECK (true)',
            r, r);
    END LOOP;
END $$;

-- Bucket "adjuntos": lo usa el front para subir documentos y adjuntos.
-- Se crea aqui para que un stack nuevo arranque funcional. Es publico a
-- proposito en local: la URL /storage/v1/object/adjuntos/<ruta> abre el
-- fichero en el navegador sin token. En produccion debe ser privado y se
-- sirven URLs firmadas (/storage/v1/object/sign/...).
INSERT INTO storage.buckets (id, name, public, file_size_limit)
VALUES ('adjuntos', 'adjuntos', TRUE, 52428800)
ON CONFLICT (id) DO UPDATE SET public = TRUE, file_size_limit = 52428800;
