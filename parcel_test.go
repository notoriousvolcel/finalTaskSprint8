package main

import (
	"database/sql"
	"math/rand"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"github.com/stretchr/testify/require"
)

var (
	// randSource источник псевдо случайных чисел.
	// Для повышения уникальности в качестве seed
	// используется текущее время в unix формате (в виде числа)
	randSource = rand.NewSource(time.Now().UnixNano())
	// randRange использует randSource для генерации случайных чисел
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

	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// добавляем посылку и проверяем что идентификатор получен
	res, err := store.Add(parcel)
	require.NotEmpty(t, res)
	require.NoError(t, err)

	parcel.Number = res

	// получаем посылку и проверяем что поля совпадают
	sParsel, err := store.Get(res)
	require.NoError(t, err)
	require.Equal(t, parcel, sParsel)

	// удаляем посылку и проверяем что она больше недоступна
	err = store.Delete(res)
	require.NoError(t, err)

	_, err = store.Get(res)
	require.Error(t, err)
}

// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {

	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// добавляем посылку и проверяем что идентификатор полчен
	id, err := store.Add(parcel)
	require.NotEmpty(t, id)
	require.NoError(t, err)

	// обновляем адрес и проверяем отсутствие ошибки
	newAddress := "new test address"
	err = store.SetAddress(id, newAddress)
	require.NoError(t, err)

	// получаем посылку и проверяем что адрес обновился
	sParsel, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, newAddress, sParsel.Address)
}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {

	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// добавляем посылку и проверяем что идентификатор получен
	id, err := store.Add(parcel)
	require.NotEmpty(t, id)
	require.NoError(t, err)

	// обновляем статус и проверяем отсутствие ошибки
	err = store.SetStatus(id, ParcelStatusSent)

	require.NoError(t, err)

	// получаем посылку и проверяем что статус обновился
	sParsel, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, ParcelStatusSent, sParsel.Status)
}

// TestGetByClient проверяет получение посылок по идентификатору клиента
func TestGetByClient(t *testing.T) {

	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)
	defer db.Close()

	store := NewParcelStore(db)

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

	// добавляем посылки в БД и сохраняем их в map по идентификатору
	for i := 0; i < len(parcels); i++ {

		res, err := store.Add(parcels[i])
		require.NotEmpty(t, res)
		require.NoError(t, err)

		// обновляем идентификатор добавленной у посылки
		parcels[i].Number = res

		// сохраняем добавленную посылку в структуру map, чтобы её можно было легко достать по идентификатору посылки
		parcelMap[res] = parcels[i]
	}

	// получаем посылки по клиенту и проверяем количество
	storedParcels, err := store.GetByClient(client)
	require.NoError(t, err)
	require.Len(t, storedParcels, len(parcels))

	// проверяем, что каждая полученная посылка есть в map и поля совпадают
	for _, parcel := range storedParcels {

		p, ok := parcelMap[parcel.Number]
		require.True(t, ok)
		require.Equal(t, p, parcel)
	}
}
