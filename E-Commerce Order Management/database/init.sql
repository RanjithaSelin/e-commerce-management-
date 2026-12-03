CREATE TABLE products (
    id          BIGSERIAL PRIMARY KEY,
    name        VARCHAR(150) NOT NULL,
    price       NUMERIC(10, 2) NOT NULL CHECK (price >= 0),
    stock       INTEGER NOT NULL DEFAULT 0 CHECK (stock >= 0)
);


CREATE TABLE orders (
    id            BIGSERIAL PRIMARY KEY,

    product_id    BIGINT NOT NULL,
    product_name  VARCHAR(150) NOT NULL,

    quantity      INTEGER NOT NULL CHECK (quantity > 0),

    unit_price    NUMERIC(10, 2) NOT NULL CHECK (unit_price >= 0),

    total_amount  NUMERIC(12, 2) NOT NULL CHECK (total_amount >= 0),

    status        VARCHAR(20) NOT NULL DEFAULT 'PENDING',

    created_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_order_product
        FOREIGN KEY (product_id)
        REFERENCES products(id),

    CONSTRAINT chk_order_status
        CHECK (status IN ('PENDING', 'COMPLETED', 'CANCELLED'))
);


INSERT INTO products (name, price, stock)
VALUES
('Laptop',              75000.00, 10),
('Wireless Mouse',       1200.00, 50),
('Mechanical Keyboard',  3500.00, 25),
('Monitor',             18000.00, 15),
('USB-C Hub',             2500.00, 30),
('Webcam',                4500.00, 20),
('Headphones',            3000.00, 35),
('Laptop Stand',          1800.00, 40);


INSERT INTO orders
(product_id, product_name, quantity, unit_price, total_amount, status)
VALUES
(1, 'Laptop',          1, 75000.00, 75000.00, 'PENDING'),

(2, 'Wireless Mouse',  2,  1200.00,  2400.00, 'COMPLETED'),

(7, 'Headphones',      2,  3000.00,  6000.00, 'CANCELLED'),

(4, 'Monitor',         1, 18000.00, 18000.00, 'PENDING');

