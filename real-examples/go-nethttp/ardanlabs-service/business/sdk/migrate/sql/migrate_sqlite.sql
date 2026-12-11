-- SQLite flavor of the schema used by the sales/auth services.
-- Kept intentionally close to migrate.sql so both schemas stay comparable.
CREATE TABLE IF NOT EXISTS users (
	user_id       TEXT        NOT NULL,
	name          TEXT        NOT NULL,
	email         TEXT UNIQUE NOT NULL,
	roles         TEXT        NOT NULL,
	password_hash BLOB        NOT NULL,
	department    TEXT        NULL,
	enabled       BOOLEAN     NOT NULL,
	date_created  TIMESTAMP   NOT NULL,
	date_updated  TIMESTAMP   NOT NULL,

	PRIMARY KEY (user_id)
);

CREATE TABLE IF NOT EXISTS products (
	product_id   TEXT           NOT NULL,
	user_id      TEXT           NOT NULL,
	name         TEXT           NOT NULL,
	cost         REAL           NOT NULL,
	quantity     INTEGER        NOT NULL,
	date_created TIMESTAMP      NOT NULL,
	date_updated TIMESTAMP      NOT NULL,

	PRIMARY KEY (product_id),
	FOREIGN KEY (user_id) REFERENCES users(user_id) ON DELETE CASCADE
);

CREATE VIEW IF NOT EXISTS view_products AS
SELECT
	p.product_id,
	p.user_id,
	p.name,
	p.cost,
	p.quantity,
	p.date_created,
	p.date_updated,
	u.name AS user_name
FROM
	products AS p
JOIN
	users AS u ON u.user_id = p.user_id;

CREATE TABLE IF NOT EXISTS homes (
	home_id      TEXT       NOT NULL,
	type         TEXT       NOT NULL,
	user_id      TEXT       NOT NULL,
	address_1    TEXT       NOT NULL,
	address_2    TEXT       NULL,
	zip_code     TEXT       NOT NULL,
	city         TEXT       NOT NULL,
	state        TEXT       NOT NULL,
	country      TEXT       NOT NULL,
	date_created TIMESTAMP  NOT NULL,
	date_updated TIMESTAMP  NOT NULL,

	PRIMARY KEY (home_id),
	FOREIGN KEY (user_id) REFERENCES users(user_id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS audit (
	id          TEXT      NOT NULL,
	obj_id      TEXT      NOT NULL,
	obj_domain  TEXT      NOT NULL,
	obj_name    TEXT      NOT NULL,
	actor_id    TEXT      NOT NULL,
	action      TEXT      NOT NULL,
	data        TEXT      NULL,
	message     TEXT      NULL,
	timestamp   TIMESTAMP NOT NULL,

	PRIMARY KEY (id)
);
