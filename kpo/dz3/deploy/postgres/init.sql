-- Один сервер PostgreSQL, но у каждого сервиса своя база и своя роль.
-- Роль storage не может подключиться к базе analysis и наоборот: общей БД нет даже на уровне прав.
-- Скрипт выполняется один раз, при первом запуске контейнера с пустым volume.

CREATE ROLE storage LOGIN PASSWORD 'storage';
CREATE DATABASE storage OWNER storage;
REVOKE CONNECT ON DATABASE storage FROM PUBLIC;

CREATE ROLE analysis LOGIN PASSWORD 'analysis';
CREATE DATABASE analysis OWNER analysis;
REVOKE CONNECT ON DATABASE analysis FROM PUBLIC;
