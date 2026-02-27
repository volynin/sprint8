package main

import (
	"database/sql"
	"math/rand"
	"testing"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/require"
)

var (
	// randSource источник псевдо случайных чисел.
	// Для повышения уникальности в качестве seed

	randSource = rand.NewSource(time.Now().UnixNano())

	randRange = rand.New(randSource)
)

// getTestParcel возвращает тестовую посылку
func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

// TestAddGetDelete проверяет добавление, получение и удаление посылки
func TestAddGetDelete(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite3", "test_tracker.db")

	require.NoError(t, err)
	defer db.Close()

	store := setupTestDB(t)
	parcel := getTestParcel()

	// add
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.Greater(t, id, 0)
	parcel.Number = id

	// get
	got, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, parcel.Number, got.Number)
	require.Equal(t, parcel.Client, got.Client)
	require.Equal(t, parcel.Status, got.Status)
	require.Equal(t, parcel.Address, got.Address)
	require.Equal(t, parcel.CreatedAt, got.CreatedAt)

	// delete
	err = store.Delete(id)
	require.NoError(t, err)

	// check that parcel is deleted
	_, err = store.Get(id)
	require.Error(t, err)
}

// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite3", "test_tracker.db")

	require.NoError(t, err)
	defer db.Close()

	store := setupTestDB(t)

	// add
	parcel := getTestParcel()
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.Greater(t, id, 0)

	// set address
	newAddress := "new test address"
	err = store.SetAddress(id, newAddress)
	require.NoError(t, err)

	// check
	got, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, newAddress, got.Address)
}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite3", "test_tracker.db")

	require.NoError(t, err)
	defer db.Close()

	store := setupTestDB(t)

	// add
	parcel := getTestParcel()
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.Greater(t, id, 0)

	// set status
	newStatus := ParcelStatusSent
	err = store.SetStatus(id, newStatus)
	require.NoError(t, err)

	// check
	got, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, newStatus, got.Status)
}

// TestGetByClient проверяет получение посылок по идентификатору клиента
func TestGetByClient(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite3", "test_tracker.db")

	require.NoError(t, err)
	defer db.Close()

	store := setupTestDB(t)

	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{}

	// задаём всем посылкам один и тот же идентификатор клиента
	client := randRange.Intn(10_000_000)
	parcels[0].Client = client
	parcels[1].Client = client
	parcels[2].Client = client

	// add
	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i])
		require.NoError(t, err)
		require.Greater(t, id, 0)

		// обновляем идентификатор добавленной у посылки
		parcels[i].Number = id

		// сохраняем добавленную посылку в структуру map, чтобы её можно было легко достать по идентификатору посылки
		parcelMap[id] = parcels[i]
	}

	// get by client
	storedParcels, err := store.GetByClient(client)
	require.NoError(t, err)
	require.Len(t, storedParcels, len(parcels))

	// check
	for _, parcel := range storedParcels {
		expected, exists := parcelMap[parcel.Number]
		require.True(t, exists, "parcel with number %d not found in expected map", parcel.Number)

		require.Equal(t, expected.Client, parcel.Client)
		require.Equal(t, expected.Status, parcel.Status)
		require.Equal(t, expected.Address, parcel.Address)
		require.Equal(t, expected.CreatedAt, parcel.CreatedAt)
	}
}

// TestSetAddressNotRegistered проверяет, что нельзя изменить адрес для посылки не в статусе registered
func TestSetAddressNotRegistered(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite3", "test_tracker.db")

	require.NoError(t, err)
	defer db.Close()

	store := setupTestDB(t)

	// add parcel
	parcel := getTestParcel()
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.Greater(t, id, 0)

	// change status to sent
	err = store.SetStatus(id, ParcelStatusSent)
	require.NoError(t, err)

	// try to change address for sent parcel
	newAddress := "another address"
	err = store.SetAddress(id, newAddress)
	require.Error(t, err)
}

// TestDeleteNotRegistered проверяет, что нельзя удалить посылку не в статусе registered
func TestDeleteNotRegistered(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite3", "test_tracker.db")

	require.NoError(t, err)
	defer db.Close()

	store := setupTestDB(t)

	// add parcel
	parcel := getTestParcel()
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.Greater(t, id, 0)

	err = store.SetStatus(id, ParcelStatusSent)
	require.NoError(t, err)

	err = store.Delete(id)
	require.Error(t, err)
}

func setupTestDB(t *testing.T) ParcelStore {
	db, err := sql.Open("sqlite3", "test_tracker.db")

	require.NoError(t, err)

	// Инициализируем БД: создаём таблицу
	err = InitDB(db)
	require.NoError(t, err)

	t.Cleanup(func() {
		db.Close()
	})

	return NewParcelStore(db)
}
