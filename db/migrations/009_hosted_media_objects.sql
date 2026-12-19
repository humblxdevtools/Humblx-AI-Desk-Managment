-- Private hosted-demo objects. Existing session and staff authorization still applies to every read.
BEGIN;

CREATE TABLE private_media_objects (
    storage_key uuid PRIMARY KEY,
    contents bytea NOT NULL
);

COMMIT;
