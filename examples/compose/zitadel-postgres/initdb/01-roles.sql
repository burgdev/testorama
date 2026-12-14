-- One login role + database per service; the compose's maintenance
-- superuser (postgres) stays out of the applications' DSNs. Runs once,
-- on first start of an empty data volume (docker-entrypoint-initdb.d).
-- Demo credentials — change them together with the compose file.
CREATE ROLE zitadel LOGIN PASSWORD 'zitadel';
CREATE DATABASE zitadel OWNER zitadel;

CREATE ROLE testorama LOGIN PASSWORD 'testorama';
CREATE DATABASE testorama OWNER testorama;
