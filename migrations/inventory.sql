CREATE TABLE categories (
	id SERIAL PRIMARY KEY,
	name VARCHAR(100) UNIQUE NOT NULL,
	description TEXT
);

CREATE TABLE items (
	id SERIAL PRIMARY KEY,
	name VARCHAR(100) NOT NULL,
	price NUMERIC NOT NULL,
	purchase_date DATE NOT NULL,
	category_id INT REFERENCES categories(id)
);
