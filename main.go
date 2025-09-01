package main

import (
	"WbTestTuskProject/sql"
	"WbTestTuskProject/structs"
	"context"
	"encoding/json"
	"fmt"
	"github.com/segmentio/kafka-go"
	"log"
	"net/http"
	"os"
	"time"
)

type orderId string

// Cache
var CacheMap = make(map[orderId]structs.Order)

// Чтение локальных JSON файлов для передачи продюсеру кафка
func readJSONFiles() [][]byte {
	path := "./orders"
	files, _ := os.ReadDir(path)
	var result [][]byte
	for _, file := range files {
		fmt.Printf("Reading file: %v \n", file.Name())
		jsonFile, err := os.Open(path + "/" + file.Name())
		if err != nil {
			fmt.Println("Error opening file:", err)
			return nil
		}
		defer jsonFile.Close()
		byteValue, err := os.ReadFile(jsonFile.Name())
		if err != nil {
			fmt.Println("Error reading file:", err)
			return nil
		}
		result = append(result, byteValue)
	}
	return result
}

func kafkaProducerStart() {
	fmt.Println("Starting Kafka Producer")
	topic := "my-topic"
	partition := 0

	conn, err := kafka.DialLeader(context.Background(), "tcp", "localhost:9092", topic, partition)
	if err != nil {
		log.Fatal("failed to dial leader:", err)
	}

	// Передача сообщений продюсеру кафка
	messages := readJSONFiles()
	for i := 0; i < len(messages); i++ {
		fmt.Println("Writing message...")
		_, err = conn.WriteMessages(kafka.Message{Value: messages[i]})
	}

	if err != nil {
		log.Fatal("failed to write messages:", err)
	}

	if err := conn.Close(); err != nil {
		log.Fatal("failed to close writer:", err)
	}
}

func kafkaConsumerStart() {
	fmt.Println("Starting Kafka Consumer")
	topic := "my-topic"
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  []string{"localhost:9092"},
		GroupID:  "1",
		Topic:    topic,
		MaxBytes: 10e6, // 10MB
	})

	for {
		m, err := r.ReadMessage(context.Background())
		if err != nil {
			break
		}
		fmt.Printf("Message recieved:\n%s\n", string(m.Value))

		// Unmarshal полученных сообщений из продюсера
		var order structs.Order
		err = json.Unmarshal(m.Value, &order)
		// Логирование некорректных сообщений
		if err != nil {
			log.Fatal("Error unmarshaling JSON:", err)
			return
		}

		// Сохранение полученных данных о заказе в БД
		sql.InsertOrder(order)

	}

	if err := r.Close(); err != nil {
		log.Fatal("failed to close reader:", err)
		return
	}
}

func RestoreCache() {
	//Получение списка номеров заказа и заполнение кэша
	ordersIdArr := sql.GetOrderIdsFromDB()
	for _, s := range ordersIdArr {
		order, err := sql.GetOrder(s)
		if err != nil {
			fmt.Println(err)
		}
		CacheMap[orderId(s)] = order
	}
}

func main() {

	RestoreCache()
	go kafkaProducerStart()
	go kafkaConsumerStart()

	//Старт сервера
	fs := http.FileServer(http.Dir("html"))
	http.Handle("/", fs)

	http.HandleFunc("/order/{orderId}", func(w http.ResponseWriter, r *http.Request) {
		orderIdValue := r.PathValue("orderId")

		start := time.Now()
		order, ok := CacheMap[orderId(orderIdValue)]
		duration := time.Since(start)

		// Проверка наличия данных в кэше и получение данных из БД
		if !ok {
			fmt.Println("Getting data from BD")
			start := time.Now()
			orderFromDB, err := sql.GetOrder(orderIdValue)
			if err != nil {
				fmt.Println(err)
			}
			CacheMap[orderId(orderIdValue)] = orderFromDB
			duration := time.Since(start)
			fmt.Println("Got data from database in ", duration.Nanoseconds(), " nanoseconds")
		} else {
			fmt.Println("Got data from cache in ", duration.Nanoseconds(), " nanoseconds")
		}

		// Маршелинг заказа
		orderJSON, err := json.Marshal(order)
		if err != nil {
			fmt.Println(err)
		}

		// Отправка данных заказа на страницу HTML
		w.Header().Set("Content-Type", "application/json")
		_, writeErr := w.Write(orderJSON)
		if err != nil {
			fmt.Println(writeErr)
		}
	})

	// Запускаем сервер на порту 8080
	fmt.Println("Starting server at port 8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Error starting the server:", err)
	}

}
