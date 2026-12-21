CREATE TYPE user_role AS ENUM('customer','warehouse_operator','admin');
CREATE TABLE users(
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    password VARCHAR(200) NOT NULL,
    role user_role NOT NULL DEFAULT 'customer',
    created_at TIMESTAMPTZ DEFAULT NOW()
);
/*users Tablosu*/

CREATE TABLE productions(
    id SERIAL PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    price NUMERIC(10,2) CHECK(price>=0),
    stock INT NOT NULL DEFAULT 0 CHECK(stock>=0),
    features JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ DEFAULT NOW()
);
/*productions tablosu */

CREATE TABLE orders(
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id),
    productions_id INT NOT NULL REFERENCES productions(id),
    amount INT NOT NULL CHECK(amount>0),
    all_price NUMERIC(10,2) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

INSERT INTO users(name, email, password,role) VALUES
('arda', 'arda@mail.com', '123456','customer'),
('mehmet', 'mehmet@mail.com', '123456','warehouse_operator'),
('sinem', 'sinem@mail.com', '123456','admin');

INSERT INTO productions(name,price,features) VALUES('AMD Radeon RX 7700 XT 12GB',18499.90,
'{"brand":"AMD",
"vram_gb":"12",
"memory_type":"GDDR6",
"freesync":"true",
"outputs":["DP 2.1","HDMI 2.1"]}'::jsonb),

('Tv',54320.00,'{"brand":"Samsung",
    "resulation":"7680x4320",
    "panel":"QLED",
    "bandwitdh_long":true,
    "remote_status":"true"}'::jsonb),
('Rolls Toilet Paper',189.59,'{"plies":"3","scent":"pine forest","rolls_exact":"12.5","emergency_approved":"true"}'::jsonb),

('Display 1.4 Braided Cable 2m',399.50,'{}'::jsonb),

('Compact %75 mechanical keyboard',2450.50,
'{"brand":"AKKO",
"Switches":"red",
"Layout":"US ANSII"}'::jsonb);
