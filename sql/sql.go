package sql

import (
	"WbTestTuskProject/structs"
	"context"
	"fmt"
	"github.com/jackc/pgx/v5"
	"log"
)

func getBdConn() *pgx.Conn {

	connStr := "postgresql://postgres:1337!@localhost:5432/database"

	conn, err := pgx.Connect(context.Background(), connStr)

	if err != nil {
		log.Fatalf("Failed to connect to the database: %v", err)
	}

	return conn
}

func GetOrder(orderId string) (structs.Order, error) {
	conn := getBdConn()

	defer conn.Close(context.Background())

	// Получение данных из таблицы items
	var items []structs.Item
	itemsRows, err := conn.Query(context.Background(), "SELECT chrt_id, track_number, price, rid, name, sale, size, total_price, nm_id, brand, status FROM orders.items WHERE order_uid = '"+orderId+"'")
	for itemsRows.Next() {
		var item structs.Item
		err := itemsRows.Scan(&item.ChrtId, &item.TrackNumber, &item.Price, &item.Rid, &item.Name, &item.Sale, &item.Size, &item.TotalPrice, &item.NmId, &item.Brand, &item.Status)
		if err != nil {
			fmt.Println(err)
		}
		items = append(items, item)
	}

	// Получение данных из таблицы payments
	var payment structs.Payment
	paymentRows, err := conn.Query(context.Background(), "SELECT transaction, request_id, currency, provider, amount, payment_dt, bank, delivery_cost, good_total, custom_fee FROM orders.payments WHERE order_uid = '"+orderId+"'")
	if err != nil {
		fmt.Println(err)
	}
	for paymentRows.Next() {
		err := paymentRows.Scan(&payment.Transaction, &payment.RequestID, &payment.Currency, &payment.Provider, &payment.Amount, &payment.PaymentDt, &payment.Bank, &payment.DeliveryCost, &payment.GoodsTotal, &payment.CustomFee)
		if err != nil {
			fmt.Println(err)
		}
	}

	// Получение данных из таблицы deliveries
	rows, err := conn.Query(context.Background(), "SELECT name, phone, zip, city, address, region, email FROM orders.deliveries")
	if err != nil {
		fmt.Println(err)
	}
	defer rows.Close()

	var dlv structs.Delivery

	for rows.Next() {
		err := rows.Scan(&dlv.Name, &dlv.Phone, &dlv.Zip, &dlv.City, &dlv.Address, &dlv.Region, &dlv.Email)
		if err != nil {
			fmt.Println(err)
		}
	}

	// Получение данных из таблицы orders
	var order structs.Order
	orderRows, err := conn.Query(context.Background(), "SELECT track_number, entry, locale, internal_signature, customer_id, delivery_service, shardkey, sm_id, date_created, oof_shard FROM orders.orders WHERE order_uid = '"+orderId+"'")
	if err != nil {
		fmt.Println(err)
	}
	for orderRows.Next() {
		err := orderRows.Scan(&order.TrackNumber, &order.Entry, &order.Locale, &order.InternalSignature, &order.CustomerID, &order.DeliveryService, &order.ShardKey, &order.SmID, &order.DateCreated, &order.OofShard)
		if err != nil {
			fmt.Println(err)
		}
	}
	order.OrderID = orderId
	order.Items = items
	order.Payment = payment
	order.Delivery = dlv

	return order, nil
}

func GetOrderIdsFromDB() []string {
	conn := getBdConn()
	var result []string
	ordersRows, err := conn.Query(context.Background(), "SELECT order_uid FROM orders.orders")
	if err != nil {

	}

	for ordersRows.Next() {
		var orderId string
		err := ordersRows.Scan(&orderId)
		if err != nil {
			fmt.Println(err)
		}
		result = append(result, orderId)
	}
	conn.Close(context.Background())

	return result
}

func InsertOrder(order structs.Order) {
	fmt.Println("Saving data to the database")
	conn := getBdConn()
	defer conn.Close(context.Background())

	// Вставка в таблицу orders
	_, errOrd := conn.Exec(context.Background(), "INSERT INTO orders.orders (order_uid, track_number, entry, locale, internal_signature, customer_id, delivery_service, shardkey, sm_id, date_created, oof_shard) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)",
		order.OrderID, order.TrackNumber, order.Entry, order.Locale, order.InternalSignature, order.CustomerID, order.DeliveryService, order.ShardKey, order.SmID, order.DateCreated, order.OofShard)
	if errOrd != nil {
		fmt.Println("Error writing data to the table Order " + errOrd.Error())
	}

	// Вставка в таблицу deliveries
	delivery := order.Delivery
	_, errDlv := conn.Exec(context.Background(), "INSERT INTO orders.deliveries (order_uid, name, phone, zip, city, address, region, email) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)",
		order.OrderID, delivery.Name, delivery.Phone, delivery.Zip, delivery.City, delivery.Address, delivery.Region, delivery.Email)
	if errDlv != nil {
		fmt.Println("Error writing data to the table Delivery " + errDlv.Error())
	}

	// Вставка в таблицу payments
	payment := order.Payment
	_, errPmt := conn.Exec(context.Background(), "INSERT INTO orders.payments (order_uid, transaction, request_id, currency, provider, amount, payment_dt, bank, delivery_cost, good_total, custom_fee) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)",
		order.OrderID, payment.Transaction, payment.RequestID, payment.Currency, payment.Provider, payment.Amount, payment.PaymentDt, payment.Bank, payment.DeliveryCost, payment.GoodsTotal, payment.CustomFee)
	if errPmt != nil {
		fmt.Println("Error writing data to the table Payment " + errPmt.Error())
	}

	// Вставка в таблицу items
	items := order.Items
	for i := 0; i < len(items); i++ {
		item := items[i]
		_, errItm := conn.Exec(context.Background(), "INSERT INTO orders.items (order_uid, chrt_id, track_number, price, rid, name, sale, size, total_price, nm_id, brand, status) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)",
			order.OrderID, item.ChrtId, item.TrackNumber, item.Price, item.Rid, item.Name, item.Sale, item.Size, item.TotalPrice, item.NmId, item.Brand, item.Status)
		if errItm != nil {
			fmt.Println("Error writing data to the table Items " + errItm.Error())
		}
	}
}
