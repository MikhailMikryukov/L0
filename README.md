# How to install

**Предварительно создать таблицы в PostgreSQL**

```
CREATE TABLE orders.orders
(
    order_uid text NOT NULL
    track_number text
	entry text
	locale text
	internal_signature text
	customer_id text
	delivery_service text
	shardkey text
	sm_id text
	date_created text
	oof_shard text
	PRIMARY KEY (order_uid)
);

CREATE TABLE orders.deliveries
(
    order_uid text NOT NULL
    name text
	phone text
	zip text
	city text
	address text
	region text
	email text
	FOREIGN KEY (order_uid) REFERENCES orders.orders (order_uid)
);

CREATE TABLE orders.items
(
    order_uid text NOT NULL
    chrt_id integer
	track_number text
	price integer
	rid text
	name text
	sale integer
	size text
	total_price integer
	nm_id integer
	brand text
	status integer
	FOREIGN KEY (order_uid) REFERENCES orders.orders (order_uid)
);

CREATE TABLE orders.payments
(
    order_uid text NOT NULL
    transaction text
	request_id text
	currency text
	provider text
	amount integer
	payment_dt integer
	bank text
	delivery_cost integer
	good_total integer
	custom_fee integer
	FOREIGN KEY (order_uid) REFERENCES orders.orders (order_uid)
);* 
```

```
docker compose up

go buid main.go
```


# How to use
Зайти localhost:8080, написать номер заказа в поле, после нажатия кнопки происходит выдача данных на странице