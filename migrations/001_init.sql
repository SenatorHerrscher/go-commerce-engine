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
    all_price NUMERIC(10,2) NOT NULL CHECK(all_price >0),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE order_items( /*<--- Orders kalemleri*/
    id SERIAL PRIMARY KEY,
    order_id INT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    productions_id INT NOT NULL REFERENCES productions(id),
    amount INT NOT NULL CHECK(amount>0),
    unit_price NUMERIC(10,2)NOT NULL CHECK(unit_price>0)
);

CREATE INDEX idx_order_items_order_id/*idx_tabloadi_satiradi*/ ON order_items (order_id);
CREATE INDEX idex_order_items_productions_id ON order_items(productions_id);
CREATE INDEX idex_orders_user_id ON orders(user_id);

INSERT INTO users(name, email, password, role) VALUES
('arda', 'arda@mail.com', '$2a$10$ho5B/g1TSimpLev8ReEOcuScYIU3G1WPiiLJUbcTjEuuVHm.kX6Ou', 'customer'),
('mehmet', 'mehmet@mail.com', '$2a$10$rJXAzThec66wjUry1QJoAOiult47trIkBeDLMT9k7UEbwrzjTAoT2', 'warehouse_operator'),
('sinem', 'sinem@mail.com', '$2a$10$8v.RJGNOhITndvl2BXJkeewuDeZJp.fpEC/qcYEmgoNAWc/j7dyu2', 'admin');


/* <-----BRYCPT ile artik kullanilmiyor...
INSERT INTO users(name, email, password,role) VALUES
('arda', 'arda@mail.com', '123456','customer'),
('mehmet', 'mehmet@mail.com', '123456','warehouse_operator'),
('sinem', 'sinem@mail.com', '123456','admin');
*/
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

UPDATE productions SET stock=20;
