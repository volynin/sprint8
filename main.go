package main

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

const (
	ParcelStatusRegistered = "registered"
	ParcelStatusSent       = "sent"
	ParcelStatusDelivered  = "delivered"
)

type ParcelService struct {
	store ParcelStore
}

func NewParcelService(store ParcelStore) ParcelService {
	return ParcelService{store: store}
}

func (s ParcelService) Register(client int, address string) (Parcel, error) {
	parcel := Parcel{
		Client:    client,
		Status:    ParcelStatusRegistered,
		Address:   address,
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}

	id, err := s.store.Add(parcel)
	if err != nil {
		return parcel, err
	}

	parcel.Number = id

	fmt.Printf("Новая посылка № %d на адрес %s от клиента с идентификатором %d зарегистрирована %s\n",
		parcel.Number, parcel.Address, parcel.Client, parcel.CreatedAt)

	return parcel, nil
}

func (s ParcelService) PrintClientParcels(client int) error {
	parcels, err := s.store.GetByClient(client)
	if err != nil {
		return err
	}

	fmt.Printf("Посылки клиента %d:\n", client)
	for _, parcel := range parcels {
		fmt.Printf("Посылка № %d на адрес %s от клиента с идентификатором %d зарегистрирована %s, статус %s\n",
			parcel.Number, parcel.Address, parcel.Client, parcel.CreatedAt, parcel.Status)
	}
	fmt.Println()

	return nil
}

func (s ParcelService) NextStatus(number int) error {
	parcel, err := s.store.Get(number)
	if err != nil {
		return err
	}

	var nextStatus string
	switch parcel.Status {
	case ParcelStatusRegistered:
		nextStatus = ParcelStatusSent
	case ParcelStatusSent:
		nextStatus = ParcelStatusDelivered
	default:
		return fmt.Errorf("невозможно изменить статус для посылки № %d: текущий статус %s", number, parcel.Status)
	}

	err = s.store.SetStatus(number, nextStatus)
	if err != nil {
		return err
	}

	fmt.Printf("Статус посылки № %d изменён на %s\n", number, nextStatus)
	return nil
}

func main() {
	// настраиваем подключение к БД
	db, err := sql.Open("sqlite3", "tracker.db")
	if err != nil {
		fmt.Println("Failed to connect to database:", err)
		return
	}
	defer db.Close()

	// инициализируем БД: создаём таблицу
	err = InitDB(db)
	if err != nil {
		fmt.Println("Failed to initialize database:", err)
		return
	}

	// создаём объект ParcelStore
	store := NewParcelStore(db)
	service := NewParcelService(store)

	// регистрируем посылки
	p1, err := service.Register(1, "Москва, ул. Ленина, д. 1")
	if err != nil {
		fmt.Println("Error registering parcel:", err)
		return
	}

	p2, err := service.Register(1, "Санкт‑Петербург, Невский пр., д. 10")
	if err != nil {
		fmt.Println("Error registering parcel:", err)
		return
	}

	_, err = service.Register(2, "Екатеринбург, ул. Мира, д. 5")
	if err != nil {
		fmt.Println("Error registering parcel:", err)
		return
	}

	// выводим посылки клиента 1
	err = service.PrintClientParcels(1)
	if err != nil {
		fmt.Println("Error printing client parcels:", err)
		return
	}

	// меняем статусы
	err = service.NextStatus(p1.Number)
	if err != nil {
		fmt.Println("Error changing status:", err)
		return
	}

	err = service.NextStatus(p2.Number)
	if err != nil {
		fmt.Println("Error changing status:", err)
		return
	}

	// снова выводим посылки клиента 1 с обновлёнными статусами
	err = service.PrintClientParcels(1)
	if err != nil {
		fmt.Println("Error printing client parcels:", err)
		return
	}
}
